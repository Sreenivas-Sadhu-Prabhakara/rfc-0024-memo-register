package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 103 patches a logical error in the NCP interrupt function. The program
// interrupt key has two jobs: suspend the user process, and switch the
// keyboard input stream to a dormant supervisory process. INS/INR control
// messages do only the first. They travel on the control link, concurrently
// with the user's keyboard link, so the receiving host cannot use relative
// arrival times to decide where in the typed input the switch belongs.
//
// The solution puts the switch point in the data stream itself. For ASCII
// streams RFC 103 defines four rules, and this lab implements them:
//
//  1. Character messages use eight bit fields for each character code.
//  2. For every defined ASCII code the leftmost bit of that field is zero,
//     so a defined character is octal 000..177.
//  3. An interrupt sync character, arbitrarily given the code octal 200, is
//     placed in the data stream at the correct point in the typing sequence.
//  4. All codes from octal 201 to octal 377 are officially to be ignored by
//     a receiving host, reserved for additional control information. The note
//     observes that this reservation cannot be objected to for the sync
//     character itself, because it is filtered out by the system and never
//     appears in a user's input buffer.
//
// This splitter walks a stream of octets and reports which characters the
// receiving host would buffer for the suspended user process, which it would
// hand to the newly activated supervisory routine, and what it discarded.
const (
	// syncCode is the interrupt sync character of rule 3.
	syncCode = 0o200
	// definedMax is the largest defined ASCII code of rule 2; octal 201 up to
	// octal 377 is the reserved range of rule 4.
	definedMax = 0o177

	maxOctets  = 4096
	maxStreams = 20
)

type Stream struct {
	Name string `json:"name"`
	// Hex is the stream's octets as hex digits. A hex string keeps the sample
	// input readable; []byte would arrive as base64 and hide the structure.
	Hex string `json:"hex"`
}

type Scenario struct {
	Streams []Stream `json:"streams"`
}

// Ignored records one reserved code that rule 4 drops instead of delivering.
type Ignored struct {
	Offset int    `json:"byte_offset"`
	Octal  string `json:"octal"`
	Side   string `json:"side"` // which stream it was dropped from
}

type Result struct {
	Name   string `json:"name"`
	Octets int    `json:"octets"`
	// Sync reports whether an interrupt sync character appeared at all. A
	// stream without one is a finding, not an error: nothing switches.
	Sync       bool `json:"interrupt_sync_seen"`
	SyncOffset *int `json:"sync_byte_offset,omitempty"`
	// Extra sync characters after the first. House rule, see README.
	ExtraSyncs []int `json:"additional_sync_offsets"`
	// Delivered characters, control codes in caret notation.
	User            string    `json:"user_process"`
	UserOctets      int       `json:"user_process_octets"`
	Super           string    `json:"supervisory"`
	SuperOctets     int       `json:"supervisory_octets"`
	Ignored         []Ignored `json:"reserved_ignored"`
	IgnoredOctets   int       `json:"reserved_ignored_octets"`
	DeliveredOctets int       `json:"delivered_octets"`
}

type Report struct {
	Results []Result `json:"results"`
}

// SyncText describes the switch point for the HTML report.
func (r Result) SyncText() string {
	if r.SyncOffset == nil {
		return "no interrupt sync character; nothing switched"
	}
	return fmt.Sprintf("byte %d", *r.SyncOffset)
}

// octets parses the hex field, ignoring spaces so a stream can be grouped by
// field in the sample file.
func octets(h string) ([]byte, error) {
	var out []byte
	hi := -1
	for i, c := range h {
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
		case c >= 'a' && c <= 'f':
			v = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = int(c-'A') + 10
		case c == ' ' || c == '\n' || c == '\t' || c == '\r':
			continue
		default:
			return nil, fmt.Errorf("character %q at position %d is not a hex digit", string(c), i)
		}
		if hi < 0 {
			hi = v
			continue
		}
		out = append(out, byte(hi<<4|v))
		hi = -1
	}
	if hi >= 0 {
		return nil, fmt.Errorf("hex stream has an odd number of digits")
	}
	return out, nil
}

// caret renders delivered characters, so a control code is legible on the page.
func caret(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		switch {
		case c < 0x20:
			sb.WriteByte('^')
			sb.WriteByte(c + 64)
		case c == 0x7f:
			sb.WriteString("^?")
		default:
			sb.WriteByte(c)
		}
	}
	return sb.String()
}

// split walks one stream and routes every octet.
func split(s Stream, b []byte) Result {
	res := Result{Name: s.Name, Octets: len(b), ExtraSyncs: []int{}, Ignored: []Ignored{}}
	var user, super []byte
	for i, c := range b {
		switch {
		case c == syncCode:
			// House rule: the first sync switches the stream, later ones are
			// reported at their offsets and filtered out of both streams.
			if res.SyncOffset == nil {
				offset := i
				res.SyncOffset, res.Sync = &offset, true
				continue
			}
			res.ExtraSyncs = append(res.ExtraSyncs, i)
		case c > definedMax:
			res.Ignored = append(res.Ignored, Ignored{Offset: i, Octal: fmt.Sprintf("%03o", c), Side: side(res.Sync)})
		default:
			if res.Sync {
				super = append(super, c)
			} else {
				user = append(user, c)
			}
		}
	}
	res.User, res.UserOctets = caret(user), len(user)
	res.Super, res.SuperOctets = caret(super), len(super)
	res.IgnoredOctets = len(res.Ignored)
	res.DeliveredOctets = len(user) + len(super)
	return res
}

func side(switched bool) string {
	if switched {
		return "supervisory"
	}
	return "user process"
}

func plan(s Scenario) (Report, error) {
	if len(s.Streams) < 1 || len(s.Streams) > maxStreams {
		return Report{}, fmt.Errorf("provide between 1 and %d streams, got %d", maxStreams, len(s.Streams))
	}
	r := Report{Results: []Result{}}
	for i, st := range s.Streams {
		if strings.TrimSpace(st.Name) == "" {
			return Report{}, fmt.Errorf("stream %d has no name", i+1)
		}
		b, err := octets(st.Hex)
		if err != nil {
			return Report{}, fmt.Errorf("stream %q: %w", st.Name, err)
		}
		if len(b) == 0 {
			return Report{}, fmt.Errorf("stream %q is empty; a typing sequence is at least one octet", st.Name)
		}
		if len(b) > maxOctets {
			return Report{}, fmt.Errorf("stream %q has %d octets; the limit is %d", st.Name, len(b), maxOctets)
		}
		r.Results = append(r.Results, split(st, b))
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 103 &middot; Interrupt sync stream splitter</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 103 &middot; Interrupt sync stream splitter</h1>
<p>A program interrupt key &mdash; the break key, the help request button &mdash; does two things at once. It suspends the user process, and it switches the keyboard input stream to a dormant supervisory process. Whatever was typed before the key stays buffered for the suspended process; whatever is typed after it belongs to the supervisor.</p>
<p>The NCP of early 1971 did only the first half. Its INS and INR control messages suspend a remote process, but they say nothing about <em>where</em> the stream should be cut. The reason is plain once stated: those control messages travel on the control link, while the typing travels on the user's keyboard link, and the two links run concurrently. An INS can overtake or fall behind the characters it was meant to divide, so the receiving host cannot read arrival times as synchronising information. It is told to switch, and it cannot tell which characters are the user's and which are the supervisor's.</p>
<p>RFC 103's answer is to move the switch point into the band that carries the typing. Character messages use eight bit fields; every defined ASCII code leaves the leftmost bit zero, so a character is octal 000 to 177; an <strong>interrupt sync character</strong>, arbitrarily given the code octal 200, is placed in the data stream at the correct point in the typing sequence; and all codes from octal 201 to octal 377 are officially ignored by a receiving host, reserved for later control information. Because the sync character is filtered out by the system and never reaches a user's input buffer, reserving it costs nobody a character. This page is that receiving host's bookkeeping: for each stream, what the user process keeps, what the supervisory routine gets, and what was dropped.</p>
<p>Control codes are shown in caret notation, so CARRIAGE RETURN reads as <code>^M</code> and octal 177 as <code>^?</code>.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>{{.Octets}} octets &middot; switch point: {{.SyncText}} &middot; delivered: {{.DeliveredOctets}} &middot; ignored as reserved: {{.IgnoredOctets}}</p>
<table>
<thead><tr><th scope="col">Destination</th><th scope="col">Octets</th><th scope="col">Characters</th></tr></thead>
<tbody>
<tr><td>User process (before the sync)</td><td>{{.UserOctets}}</td><td>{{if .User}}<code>{{.User}}</code>{{else}}&mdash; nothing buffered{{end}}</td></tr>
<tr><td>Supervisory routine (after the sync)</td><td>{{.SuperOctets}}</td><td>{{if .Super}}<code>{{.Super}}</code>{{else}}&mdash; nothing delivered{{end}}</td></tr>
</tbody>
</table>
{{if .Ignored}}<table>
<thead><tr><th scope="col">Ignored byte</th><th scope="col">Code</th><th scope="col">Dropped from</th></tr></thead>
<tbody>
{{range .Ignored}}<tr><td>{{.Offset}}</td><td>octal {{.Octal}}</td><td>{{.Side}}</td></tr>
{{end}}</tbody>
</table>{{end}}
{{if .ExtraSyncs}}<p>Further interrupt sync characters at byte {{range $i, $v := .ExtraSyncs}}{{if $i}}, {{end}}{{$v}}{{end}}. RFC 103 does not say what a second sync means, so this lab chose a rule: the first sync switches the stream, and later ones are reported here and filtered out of both streams, never delivered as text.</p>{{end}}
{{if not .Sync}}<p>No interrupt sync character appeared, so nothing switched and the whole typing sequence stayed with the user process. That is a finding, not an error.</p>{{end}}
</article>
{{end}}
<h2>The tension with RFC 89</h2>
<p>Three weeks earlier, <a href="https://www.rfc-editor.org/rfc/rfc89.txt">RFC 89</a> reported the MIT&ndash;Multics firsts and the local agreement that made them work. That agreement also put 7-bit ASCII into 8-bit fields, but right-adjusted with the most significant bit <strong>set</strong>: <code>A</code>, octal 101, went on the wire as octal 301. RFC 103 requires the opposite. Its rule 2 demands the leading bit be <strong>clear</strong> for every defined character, because the whole high half, octal 200 through 377, is reserved for control &mdash; the sync character and whatever came later. Read together, the same octet means different things three weeks apart: octal 301 is the letter <code>A</code> under one convention and an ignored reserved code under the other. That is what a local site-pair agreement looks like next to a proposed network rule, and why the network needed the rule. The RFC 89 convention has its own lab in this repository, <code>cmd/netascii89</code>.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc103.txt">Official RFC 103</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
