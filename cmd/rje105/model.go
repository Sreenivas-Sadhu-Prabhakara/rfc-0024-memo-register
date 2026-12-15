package main

import (
	"encoding/hex"
	"fmt"
	"html/template"
	"strings"
)

// RFC 105 states that 'byte' means 8 bits, "with those eight bits numbered 0-7
// from left to right". Every bit position named in this lab follows that
// convention: bit 0 is the most significant bit, bit 7 the least.
//
// Section I.B describes the prologue a user sends to RJE at socket x'200':
//
//	byte 1  zeros, indicating message Type 0. RJE discards it unexamined.
//	byte 2  flags specifying the format of the file that follows:
//	          bits 0-1 = 00  Class A (stream-oriented)
//	                   = 01  not defined, should not occur
//	                   = 10  Class B (variable-length record)
//	                   = 11  Class C (fixed-length record)
//	          bits 2-7       not examined, should be zeros
//
// Once made, the class declaration prevails for the life of the connection.
// Regardless of class, the user transmits the file as card images, "each of
// which will be padded on the right with blanks or truncated on the right to
// 80 bytes if necessary". A connection is terminated if RJE waits more than
// the time limit for a transmission, "for now ... one minute per record".
const (
	cardWidth      = 80
	maxCardBytes   = 160 // Lab bound: twice a card. RFC 105 states no bound.
	maxCards       = 200
	maxSubmissions = 20
	maxAttempts    = 10
)

// classes is indexed by the value of bits 0-1 of the flag byte.
var classes = [4]string{
	"Class A (stream-oriented)",
	"not defined, should not occur",
	"Class B (variable-length record)",
	"Class C (fixed-length record)",
}

type Submission struct {
	Name string `json:"name"`
	// Prologue is the two prologue bytes as hex digits; spaces are ignored so
	// the two bytes can be grouped in the sample file.
	Prologue string   `json:"prologue"`
	Cards    []string `json:"cards"`
	// Waits holds one observed wait, in seconds, per card image.
	Waits []int `json:"wait_seconds"`
	// Outcomes is the login sequence: "accepted" or "rejected" per request.
	Outcomes []string `json:"connection_outcomes"`
}

type Scenario struct {
	// WaitLimit is the per-record wait limit in seconds. RFC 105's current
	// value is 60; the note says it may be shortened or lengthened.
	WaitLimit   int          `json:"wait_limit_seconds"`
	Submissions []Submission `json:"submissions"`
}

type Card struct {
	Index       int    `json:"index"` // 1-based, as reported on the page
	Original    string `json:"original"`
	Length      int    `json:"original_length"`
	Normalised  string `json:"normalised"`
	Disposition string `json:"disposition"` // padded, truncated or exact
	Blanks      int    `json:"blanks_added,omitempty"`
	Dropped     string `json:"dropped_from_right,omitempty"`
	Wait        int    `json:"wait_seconds"`
}

type Attempt struct {
	Index   int    `json:"index"`
	Outcome string `json:"outcome"`
	State   string `json:"state"`
	Note    string `json:"note"`
}

type Result struct {
	Name     string `json:"name"`
	Prologue string `json:"prologue"`
	// FirstByte is reported, but RJE discards it unexamined whatever it holds.
	FirstByte string `json:"first_byte"`
	TypeZero  bool   `json:"type_zero"`
	FlagByte  string `json:"flag_byte"`
	ClassBits string `json:"class_bits_0_1"`
	Class     string `json:"class"`
	Defined   bool   `json:"class_defined"`
	// FlagBits is bits 2-7 of the flag byte, which RJE does not examine.
	FlagBits     string `json:"flag_bits_2_7"`
	FlagBitsZero bool   `json:"flag_bits_2_7_zero"`
	Cards        []Card `json:"cards"`
	Padded       int    `json:"padded"`
	Truncated    int    `json:"truncated"`
	Exact        int    `json:"exact"`
	// TerminatedAt is the 1-based index of the first record whose wait exceeded
	// the limit. That record and every later one went unprocessed.
	TerminatedAt *int      `json:"terminated_at_record,omitempty"`
	NotProcessed int       `json:"records_not_processed,omitempty"`
	Attempts     []Attempt `json:"login_attempts"`
	Login        string    `json:"login_outcome"`
}

type Report struct {
	WaitLimit int      `json:"wait_limit_seconds"`
	Results   []Result `json:"results"`
}

// prologueBytes decodes the two prologue bytes.
func prologueBytes(h string) ([]byte, error) {
	b, err := hex.DecodeString(strings.Join(strings.Fields(h), ""))
	if err != nil {
		return nil, fmt.Errorf("prologue %q is not valid hex: %w", h, err)
	}
	if len(b) != 2 {
		return nil, fmt.Errorf("prologue %q decodes to %d bytes; RJE's prologue is exactly 2", h, len(b))
	}
	return b, nil
}

// login walks a sequence of connection requests under RFC 105 section I.A: the
// Logger rejects the first call when RJE is not in core, so a rejected user
// reissues the request; a second rejection means the NCP's resources were
// exhausted. The note describes no third attempt, so later outcomes are
// reported unevaluated rather than guessed.
func login(outcomes []string) ([]Attempt, string, error) {
	attempts := make([]Attempt, 0, len(outcomes))
	rejections, settled := 0, false
	for i, o := range outcomes {
		a := Attempt{Index: i + 1, Outcome: o}
		switch {
		case o != "accepted" && o != "rejected":
			return nil, "", fmt.Errorf("connection outcome %d is %q; expected \"accepted\" or \"rejected\"", i+1, o)
		case settled:
			a.State = "not evaluated"
			a.Note = "RFC 105 describes only the first call and one reissue"
		case o == "accepted":
			a.State, settled = "connected", true
			a.Note = "in contact with RJE; RJE considers the user logged in"
		case rejections == 0:
			rejections, a.State = 1, "should reissue"
			a.Note = "RJE was not in core: the Logger rejects the first call, reads RJE in and dispatches it, so reissue the request"
		default:
			a.State, settled = "resources exhausted", true
			a.Note = "a second rejection indicates the NCP's resources were exhausted"
		}
		attempts = append(attempts, a)
	}
	return attempts, attempts[len(attempts)-1].State, nil
}

func plan(s Scenario) (Report, error) {
	if s.WaitLimit < 1 {
		return Report{}, fmt.Errorf("wait_limit_seconds is %d; it must be at least 1 (RFC 105's current limit is 60 seconds per record)", s.WaitLimit)
	}
	if len(s.Submissions) < 1 || len(s.Submissions) > maxSubmissions {
		return Report{}, fmt.Errorf("provide between 1 and %d submissions, got %d", maxSubmissions, len(s.Submissions))
	}
	r := Report{WaitLimit: s.WaitLimit, Results: []Result{}}
	for i, sub := range s.Submissions {
		if strings.TrimSpace(sub.Name) == "" {
			return Report{}, fmt.Errorf("submission %d has no name", i+1)
		}
		b, err := prologueBytes(sub.Prologue)
		if err != nil {
			return Report{}, fmt.Errorf("submission %q: %w", sub.Name, err)
		}
		if len(sub.Cards) > maxCards {
			return Report{}, fmt.Errorf("submission %q has %d card images; at most %d are accepted", sub.Name, len(sub.Cards), maxCards)
		}
		if len(sub.Waits) != len(sub.Cards) {
			return Report{}, fmt.Errorf("submission %q has %d card images but %d wait times; RJE waits once per record", sub.Name, len(sub.Cards), len(sub.Waits))
		}
		if len(sub.Outcomes) < 1 || len(sub.Outcomes) > maxAttempts {
			return Report{}, fmt.Errorf("submission %q needs between 1 and %d connection outcomes, got %d", sub.Name, maxAttempts, len(sub.Outcomes))
		}
		for j, card := range sub.Cards {
			if len(card) > maxCardBytes {
				return Report{}, fmt.Errorf("submission %q card %d is %d bytes; this lab accepts at most %d", sub.Name, j+1, len(card), maxCardBytes)
			}
			for k := 0; k < len(card); k++ {
				if card[k] < 0x20 || card[k] > 0x7e {
					return Report{}, fmt.Errorf("submission %q card %d byte %d is 0x%02x; this lab accepts printable ASCII only", sub.Name, j+1, k+1, card[k])
				}
			}
			if sub.Waits[j] < 0 {
				return Report{}, fmt.Errorf("submission %q record %d has a wait of %d seconds; a wait cannot be negative", sub.Name, j+1, sub.Waits[j])
			}
		}
		attempts, outcome, err := login(sub.Outcomes)
		if err != nil {
			return Report{}, fmt.Errorf("submission %q: %w", sub.Name, err)
		}
		bits := b[1] >> 6
		res := Result{
			Name:         sub.Name,
			Prologue:     fmt.Sprintf("%02x%02x", b[0], b[1]),
			FirstByte:    fmt.Sprintf("%02x", b[0]),
			TypeZero:     b[0] == 0,
			FlagByte:     fmt.Sprintf("%08b", b[1]),
			ClassBits:    fmt.Sprintf("%02b", bits),
			Class:        classes[bits],
			Defined:      bits != 1,
			FlagBits:     fmt.Sprintf("%06b", b[1]&0x3f),
			FlagBitsZero: b[1]&0x3f == 0,
			Cards:        []Card{},
			Attempts:     attempts,
			Login:        outcome,
		}
		for j, raw := range sub.Cards {
			// RJE waits for each record in turn, so a wait over the limit
			// terminates the connection before that record is processed.
			if sub.Waits[j] > s.WaitLimit {
				at := j + 1
				res.TerminatedAt, res.NotProcessed = &at, len(sub.Cards)-j
				break
			}
			c := Card{Index: j + 1, Original: raw, Length: len(raw), Wait: sub.Waits[j]}
			switch {
			case len(raw) == cardWidth:
				c.Disposition, c.Normalised = "exact", raw
				res.Exact++
			case len(raw) < cardWidth:
				c.Blanks = cardWidth - len(raw)
				c.Disposition, c.Normalised = "padded", raw+strings.Repeat(" ", c.Blanks)
				res.Padded++
			default:
				c.Disposition, c.Normalised, c.Dropped = "truncated", raw[:cardWidth], raw[cardWidth:]
				res.Truncated++
			}
			res.Cards = append(res.Cards, c)
		}
		r.Results = append(r.Results, res)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 105 &middot; RJE prologue and card-image lab</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem;white-space:pre;font-size:.8rem}.f{color:#8a3b00}</style>
<h1>RFC 105 &middot; RJE prologue and card-image lab</h1>
<p>UCSB accepted pseudo card files for batch processing at socket x'200', site 3. RJE served one user at a time; while it was not in core the Logger rejected the first call, read RJE in and dispatched it, so a user whose first request was rejected simply reissued it. A second rejection meant the NCP's resources were exhausted.</p>
<p>The conversation then opened with two bytes. The <strong>first byte is zeros</strong>, indicating message Type 0; RJE discards it <em>unexamined</em>, so a non-zero first byte is a finding about the sender, not something RJE would have noticed. The <strong>second byte is flags</strong> describing the file: bits 0-1 give the class, where <code>00</code> is Class A (stream-oriented), <code>01</code> is not defined and should not occur, <code>10</code> is Class B (variable-length record) and <code>11</code> is Class C (fixed-length record). Bits 2-7 are not examined by RJE but should be zeros, so this lab reports both facts. The declaration prevails for the life of the connection. <em>Bits are numbered 0-7 from left to right, the convention RFC 105 states for itself.</em></p>
<p>Whatever the class, the file travels as card images, and each one is <strong>padded on the right with blanks or truncated on the right to 80 bytes</strong>. A connection is terminated if RJE waits longer than the limit for a transmission &mdash; currently one minute per record. Here the limit is <strong>{{.WaitLimit}} seconds</strong>, and a wait equal to the limit is within it: only a strictly greater wait terminates the connection.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Prologue <code>{{.Prologue}}</code> &middot; first byte <code>{{.FirstByte}}</code>: {{if .TypeZero}}zeros, message Type 0{{else}}<span class="f">not zeros, so not message Type 0</span>{{end}}, discarded unexamined either way &middot; flag byte <code>{{.FlagByte}}</code></p>
<p>Bits 0-1 = <code>{{.ClassBits}}</code>: {{if .Defined}}{{.Class}}{{else}}<span class="f">{{.Class}}</span>{{end}} &middot; bits 2-7 = <code>{{.FlagBits}}</code>: {{if .FlagBitsZero}}zeros, as they should be{{else}}<span class="f">not zeros; RJE does not examine them, but RFC 105 says they should be zero</span>{{end}}</p>
<p>Cards padded: {{.Padded}} &middot; truncated: {{.Truncated}} &middot; already exact: {{.Exact}}{{if .TerminatedAt}} &middot; <span class="f">connection terminated waiting for record {{.TerminatedAt}}; {{.NotProcessed}} record(s) were not processed</span>{{end}}</p>
<table><thead><tr><th scope="col">Record</th><th scope="col">Wait (s)</th><th scope="col">Original length</th><th scope="col">Result</th><th scope="col">Normalised 80-byte card</th><th scope="col">Dropped from the right</th></tr></thead><tbody>
{{range .Cards}}<tr><td>{{.Index}}</td><td>{{.Wait}}</td><td>{{.Length}}</td><td>{{.Disposition}}{{if .Blanks}} ({{.Blanks}} blanks added){{end}}</td><td><code>{{.Normalised}}</code></td><td>{{if .Dropped}}<code>{{.Dropped}}</code>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
<p>Login: <strong>{{.Login}}</strong></p>
<table><thead><tr><th scope="col">Request</th><th scope="col">Outcome</th><th scope="col">State</th><th scope="col">Why</th></tr></thead><tbody>
{{range .Attempts}}<tr><td>{{.Index}}</td><td>{{.Outcome}}</td><td>{{.State}}</td><td>{{.Note}}</td></tr>
{{end}}</tbody></table>
</article>
{{end}}
<p>This lab decodes a prologue and normalises card images on paper. It opens no socket, speaks to no NCP, submits no job to HASP, and does not implement the Class A break character, the Class B record headers or the remote job output retrieval half of RFC 105. The printable-ASCII restriction on card text and the 160-byte input bound are this lab's conventions, not the note's; RFC 105 requires valid EBCDIC characters outside SYSIN data sets and states no input bound. Historical document, not a production protocol recommendation.</p>
<p>Static saved Go output, not a live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc105.txt">Official RFC 105</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
