package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 113 is the first measured network performance and failure report in the
// series. Harslem, Heafner and White timed the UCSB RJE/RJOR facility of
// RFC 105 (this repository's cmd/rje105) from RAND and recorded what broke.
//
// Its figures, used unchanged by the sample scenario:
//
//	250 80-character cards per minute, each card a separate Network message
//	30 kilobit advertised rate, at least one intermediate IMP on the path
//	about five serious failures in two months over more than 100 jobs
//	two lost RFNMs on the UCSB->RAND control link, no type 9 IMP-to-Host
//	three garbled data messages, every one the second card image
//
// The report names the symptom (one card per message is slow) and proposes
// the cure (block card images), but gives no cost model. Bits per character
// and the per-message overhead are therefore inputs, not RFC figures.
//
// Arithmetic is integer throughout. Bit rates are carried in milli-bit/s and
// percentages in milli-per-cent, both rounded half away from zero, so the
// RFC's own measurement lands on 2666667 milli-bit/s (2666.667 bit/s, 2667
// rounded) and 8889 milli-per-cent (8.889 per cent, 8.9 rounded).
const (
	maxBlockingFactors = 50
	maxFactor          = 1000
	maxCardRate        = 1_000_000
	maxCardSize        = 1000
	maxBitsPerChar     = 16
	maxAdvertised      = 100_000_000
	maxOverheadBits    = 100_000
	maxJobs            = 1_000_000
	maxMessagesPerJob  = 1_000_000
	maxFailures        = 200

	kindLostRFNM = "lost_rfnm"
	kindGarbled  = "garbled_data"
	kindOther    = "other"
)

// Failure is one recorded serious failure. CardOrdinal is the 1-based index of
// the card image within the job. A control-link RFNM loss has no card image;
// the register still requires an ordinal, so such a record carries 1 and a
// note. Type9Reported is read only for lost_rfnm records.
type Failure struct {
	Kind          string `json:"kind"`
	CardOrdinal   int64  `json:"card_ordinal"`
	Type9Reported bool   `json:"type9_reported"`
	Note          string `json:"note,omitempty"`
}

type Scenario struct {
	Name           string    `json:"name"`
	CardRate       int64     `json:"card_rate_per_minute"`
	CardSize       int64     `json:"card_characters"`
	BitsPerChar    int64     `json:"bits_per_character"`
	AdvertisedRate int64     `json:"advertised_bit_rate"`
	OverheadBits   int64     `json:"message_overhead_bits"`
	Factors        []int64   `json:"blocking_factors"`
	Jobs           int64     `json:"jobs"`
	MessagesPerJob int64     `json:"messages_per_job"`
	Failures       []Failure `json:"failures"`
}

// Blocking is the modelled result for one blocking factor: how many card
// images ride in one network message.
type Blocking struct {
	Factor      int64 `json:"factor"`
	BitsPerMsg  int64 `json:"message_bits_including_overhead"`
	AchievedMil int64 `json:"achieved_bit_rate_milli"`
	PercentMil  int64 `json:"percent_of_advertised_milli"`
	LineBound   bool  `json:"line_bound"`
}

// Register summarises the failure records. It counts claims; it diagnoses
// nothing.
type Register struct {
	Jobs               int64   `json:"jobs"`
	Messages           int64   `json:"messages"`
	Failures           int64   `json:"failures"`
	LostRFNM           int64   `json:"lost_rfnm"`
	Garbled            int64   `json:"garbled_data"`
	Other              int64   `json:"other"`
	SilentRFNMLoss     int64   `json:"lost_rfnm_without_type9"`
	PerMillionJobs     int64   `json:"failures_per_million_jobs"`
	PerMillionMessages int64   `json:"failures_per_million_messages"`
	GarbledOrdinals    []int64 `json:"garbled_ordinals"`
	Systematic         bool    `json:"systematic_ordinal_concentration"`
	ConcentratedAt     int64   `json:"concentrated_ordinal,omitempty"`
}

type Report struct {
	Name           string     `json:"name"`
	CardRate       int64      `json:"card_rate_per_minute"`
	BitsPerCard    int64      `json:"bits_per_card"`
	AdvertisedRate int64      `json:"advertised_bit_rate"`
	OverheadBits   int64      `json:"message_overhead_bits"`
	MeasuredMil    int64      `json:"measured_bit_rate_milli"`
	MeasuredPctMil int64      `json:"measured_percent_of_advertised_milli"`
	Blocking       []Blocking `json:"blocking"`
	Reached        bool       `json:"advertised_rate_reached"`
	ReachedAt      int64      `json:"advertised_rate_reached_at_factor,omitempty"`
	Register       Register   `json:"register"`
}

// divRound divides positive values, rounding half away from zero.
func divRound(n, d int64) int64 { return (n + d/2) / d }

// MilliText renders a milli-unit value exactly, e.g. 2666667 as "2666.667".
func MilliText(v int64) string {
	if v < 0 {
		return "-" + MilliText(-v)
	}
	return fmt.Sprintf("%d.%03d", v/1000, v%1000)
}

func (b Blocking) RateText() string    { return MilliText(b.AchievedMil) }
func (b Blocking) PercentText() string { return MilliText(b.PercentMil) }
func (b Blocking) BoundText() string {
	if b.LineBound {
		return "line rate"
	}
	return "per-message cost"
}
func (r Report) MeasuredRateText() string    { return MilliText(r.MeasuredMil) }
func (r Report) MeasuredPercentText() string { return MilliText(r.MeasuredPctMil) }

// achieved models one blocking factor. Two costs bind, and the lower wins:
//
//   - per-message cost. RFC 113 measured a card rate with one card per
//     message, so the sustained message rate is treated as fixed; blocking b
//     cards into each message multiplies the card rate by b.
//   - line rate. Each message also carries OverheadBits, so only
//     b*bitsPerCard of every message's bits are card images.
//
// The second term is why a positive overhead keeps the card bit rate strictly
// below the advertised rate however large the blocking factor grows.
func (s Scenario) achieved(factor int64) Blocking {
	bitsPerCard := s.CardSize * s.BitsPerChar
	payload := factor * bitsPerCard
	host := divRound(s.CardRate*factor*bitsPerCard*1000, 60)
	line := divRound(s.AdvertisedRate*1000*payload, s.OverheadBits+payload)
	b := Blocking{Factor: factor, BitsPerMsg: s.OverheadBits + payload, AchievedMil: host}
	if line < host {
		b.AchievedMil, b.LineBound = line, true
	}
	b.PercentMil = divRound(b.AchievedMil*100, s.AdvertisedRate)
	return b
}

func plan(s Scenario) (Report, error) {
	var r Report
	if strings.TrimSpace(s.Name) == "" {
		return r, fmt.Errorf("the scenario has no name")
	}
	if s.CardRate < 1 || s.CardRate > maxCardRate {
		return r, fmt.Errorf("card rate is %d cards per minute; it must be 1..%d", s.CardRate, maxCardRate)
	}
	if s.CardSize < 1 || s.CardSize > maxCardSize {
		return r, fmt.Errorf("card size is %d characters; it must be 1..%d", s.CardSize, maxCardSize)
	}
	if s.BitsPerChar < 1 || s.BitsPerChar > maxBitsPerChar {
		return r, fmt.Errorf("bits per character is %d; it must be 1..%d", s.BitsPerChar, maxBitsPerChar)
	}
	if s.AdvertisedRate < 1 || s.AdvertisedRate > maxAdvertised {
		return r, fmt.Errorf("advertised rate is %d bit/s; it must be 1..%d", s.AdvertisedRate, maxAdvertised)
	}
	if s.OverheadBits < 0 || s.OverheadBits > maxOverheadBits {
		return r, fmt.Errorf("per-message overhead is %d bits; it must be 0..%d", s.OverheadBits, maxOverheadBits)
	}
	if len(s.Factors) == 0 {
		return r, fmt.Errorf("no blocking factors given; supply at least one, 1 meaning one card per message")
	}
	if len(s.Factors) > maxBlockingFactors {
		return r, fmt.Errorf("%d blocking factors given; at most %d are accepted", len(s.Factors), maxBlockingFactors)
	}
	for _, f := range s.Factors {
		if f < 1 || f > maxFactor {
			return r, fmt.Errorf("blocking factor %d is out of range; it must be 1..%d", f, maxFactor)
		}
	}
	if s.Jobs < 1 || s.Jobs > maxJobs {
		return r, fmt.Errorf("job count is %d; it must be 1..%d", s.Jobs, maxJobs)
	}
	if s.MessagesPerJob < 1 || s.MessagesPerJob > maxMessagesPerJob {
		return r, fmt.Errorf("messages per job is %d; it must be 1..%d", s.MessagesPerJob, maxMessagesPerJob)
	}
	if len(s.Failures) > maxFailures {
		return r, fmt.Errorf("%d failure records given; at most %d are accepted", len(s.Failures), maxFailures)
	}

	messages := s.Jobs * s.MessagesPerJob
	if int64(len(s.Failures)) > messages {
		return r, fmt.Errorf("%d failure records exceed the %d messages the run carried", len(s.Failures), messages)
	}
	reg := Register{Jobs: s.Jobs, Messages: messages, Failures: int64(len(s.Failures)), GarbledOrdinals: []int64{}}
	seen := map[int64]bool{}
	for i, f := range s.Failures {
		if f.CardOrdinal < 1 {
			return Report{}, fmt.Errorf("failure %d has card ordinal %d; the first card image is 1", i+1, f.CardOrdinal)
		}
		switch f.Kind {
		case kindLostRFNM:
			reg.LostRFNM++
			if !f.Type9Reported {
				reg.SilentRFNMLoss++
			}
		case kindGarbled:
			reg.Garbled++
			if !seen[f.CardOrdinal] {
				seen[f.CardOrdinal] = true
				reg.GarbledOrdinals = append(reg.GarbledOrdinals, f.CardOrdinal)
			}
		case kindOther:
			reg.Other++
		default:
			return Report{}, fmt.Errorf("failure %d has kind %q; it must be %q, %q or %q", i+1, f.Kind, kindLostRFNM, kindGarbled, kindOther)
		}
	}
	sort.Slice(reg.GarbledOrdinals, func(i, j int) bool { return reg.GarbledOrdinals[i] < reg.GarbledOrdinals[j] })
	// One garbled image is a sample, not a pattern; two or more on the same
	// ordinal are the concentration RFC 113 stresses.
	if reg.Garbled >= 2 && len(reg.GarbledOrdinals) == 1 {
		reg.Systematic, reg.ConcentratedAt = true, reg.GarbledOrdinals[0]
	}
	reg.PerMillionJobs = divRound(reg.Failures*1_000_000, reg.Jobs)
	reg.PerMillionMessages = divRound(reg.Failures*1_000_000, messages)

	r = Report{
		Name:           s.Name,
		CardRate:       s.CardRate,
		BitsPerCard:    s.CardSize * s.BitsPerChar,
		AdvertisedRate: s.AdvertisedRate,
		OverheadBits:   s.OverheadBits,
		Blocking:       []Blocking{},
		Register:       reg,
	}
	// The measurement itself: one card per message, no overhead model.
	r.MeasuredMil = divRound(s.CardRate*r.BitsPerCard*1000, 60)
	r.MeasuredPctMil = divRound(r.MeasuredMil*100, s.AdvertisedRate)
	for _, f := range s.Factors {
		r.Blocking = append(r.Blocking, s.achieved(f))
	}
	// The factor the advertised rate would be reached at is searched over the
	// whole admissible range, not only the factors supplied.
	target := s.AdvertisedRate * 1000
	for f := int64(1); f <= maxFactor; f++ {
		if s.achieved(f).AchievedMil >= target {
			r.Reached, r.ReachedAt = true, f
			break
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 113 &middot; Throughput, blocking gain and failure register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 113 &middot; Throughput, blocking gain and failure register</h1>
<p>On 5 April 1971 Harslem, Heafner and White reported two months of real use of the UCSB remote job entry service from RAND: the first measured performance and failure report in the RFC series. Jobs were card decks of 800 to 2800 80-character card images, coming back as about 30 pages of listing. They timed the 2800-card file over several transmissions and got <strong>250 cards per minute</strong>, with <strong>each card sent as a separate network message</strong>.</p>
<p>That is the costly part. A card is only 640 bits, but a message is not free: it must be assembled, handed to the IMP, forwarded over at least one intermediate IMP, acknowledged by an RFNM, and accounted for at both ends. Pay that price 250 times a minute and the fixed cost per message, not the 30 kilobit line, sets the pace &mdash; both processes here ran at maximum priority under light load, so there was nothing else to blame. The report's own suggestion is the fix: <em>block</em> card images, so one message carries many cards and the per-message price is shared.</p>
<article><h2>{{.Name}}</h2>
<p>Measured: {{.CardRate}} cards per minute &times; {{.BitsPerCard}} bits per card = <strong>{{.MeasuredRateText}} bit/s</strong> against an advertised {{.AdvertisedRate}} bit/s, which is <strong>{{.MeasuredPercentText}} per cent</strong> of it.</p>
<h3>Blocking gain</h3>
<p>Modelled with a per-message overhead of <strong>{{.OverheadBits}} bits</strong>. That overhead and the 8 bits per character are inputs supplied here, not figures RFC 113 gives: the report states the symptom, not the cost model.</p>
<table>
<thead><tr><th scope="col">Cards per message</th><th scope="col">Message bits with overhead</th><th scope="col">Achieved card bit rate</th><th scope="col">Per cent of advertised</th><th scope="col">Binding cost</th></tr></thead>
<tbody>
{{range .Blocking}}<tr><td>{{.Factor}}</td><td>{{.BitsPerMsg}}</td><td>{{.RateText}}</td><td>{{.PercentText}}</td><td>{{.BoundText}}</td></tr>
{{end}}</tbody>
</table>
<p>{{if .Reached}}The advertised rate is first reached at a blocking factor of <strong>{{.ReachedAt}}</strong>.{{else}}The advertised rate is <strong>never reached</strong> at any blocking factor up to 1000 under this overhead. That is the honest answer, not a missing one: every message spends {{.OverheadBits}} bits on something other than card images, so the card bit rate climbs towards the line rate without ever arriving.{{end}}</p>
<h3>Failure register</h3>
<p>{{.Register.Failures}} serious failures over {{.Register.Jobs}} jobs and {{.Register.Messages}} messages: {{.Register.LostRFNM}} lost RFNM, {{.Register.Garbled}} garbled data, {{.Register.Other}} other. That is {{.Register.PerMillionJobs}} per million jobs and {{.Register.PerMillionMessages}} per million messages.</p>
<p>The report stresses two diagnostic facts. First, {{.Register.SilentRFNMLoss}} of the {{.Register.LostRFNM}} lost RFNMs came with <strong>no type 9 IMP-to-Host message</strong>, although that is how the loss should have been announced; the loss was silent. Second, {{if .Register.Systematic}}every one of the {{.Register.Garbled}} garbled messages struck the <strong>same card image, number {{.Register.ConcentratedAt}}</strong>. A fault that always lands on one ordinal is systematic, not random.{{else}}the garbled messages struck card images {{range .Register.GarbledOrdinals}}{{.}} {{end}}&mdash; no single ordinal, so this register shows no systematic concentration.{{end}} HASP at UCSB silently ignored the garbled image rather than printing it, so nothing recorded what the garbling looked like.</p>
<p>The register counts claims. It classifies and totals what was reported; it does not diagnose anything, and neither could the authors, who could not provoke either failure at will.</p>
</article>
<p>The system measured here is the UCSB RJE/RJOR facility of RFC 105, modelled separately in this repository as <code>cmd/rje105</code>. Rates are integer milli-bit/s and milli-per-cent, rounded half away from zero; this is a steady-rate calculation, not a protocol simulation. Historical documents, not production protocol recommendations.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc113.txt">Official RFC 113</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
