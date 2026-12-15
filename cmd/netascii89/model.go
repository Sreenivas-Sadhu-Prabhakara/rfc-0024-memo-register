package main

import (
	"encoding/hex"
	"fmt"
	"html/template"
	"strings"
)

const (
	lineFeed  = 0x0a
	maxChars  = 4096
	defRubout = 0x7f
)

type Stream struct {
	Name      string `json:"name"`
	Operation string `json:"operation"`
	Text      string `json:"text,omitempty"`
	Octets    string `json:"octets,omitempty"`
}
type Scenario struct {
	Streams []Stream `json:"streams"`
	Rubout  *int     `json:"rubout,omitempty"`
	Editing bool     `json:"local_rubout_editing"`
}
type Violation struct {
	Index int    `json:"index"`
	Octet string `json:"octet"`
}
type Result struct {
	Name       string      `json:"name"`
	Operation  string      `json:"operation"`
	Octets     string      `json:"octets"`
	Characters int         `json:"characters"`
	Violations []Violation `json:"msb_violations"`
	EndsWithLF bool        `json:"ends_with_line_feed"`
	Verdict    string      `json:"terminator_verdict"`
	Before     string      `json:"assembled_line_before"`
	Canonical  string      `json:"canonicalised_line"`
	Deleted    int         `json:"characters_deleted"`
	Underflows []int       `json:"rubout_with_nothing_to_delete"`
}
type Report struct {
	Rubout  string   `json:"rubout_character"`
	Editing bool     `json:"local_rubout_editing"`
	Results []Result `json:"results"`
}

// Control codes are invisible in a browser, so report them in caret notation.
func printable(bs []byte) string {
	var b strings.Builder
	for _, c := range bs {
		if c < 0x20 || c == 0x7f {
			b.WriteByte('^')
			b.WriteByte(c ^ 0x40)
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}
func hexText(bs []byte) string {
	parts := make([]string, len(bs))
	for i, c := range bs {
		parts[i] = fmt.Sprintf("%02X", c)
	}
	return strings.Join(parts, " ")
}
func plan(s Scenario) (Report, error) {
	rubout := defRubout
	if s.Rubout != nil {
		rubout = *s.Rubout
	}
	if rubout < 0 || rubout > 0x7f {
		return Report{}, fmt.Errorf("rubout character code %d is not 7-bit ASCII (0..127)", rubout)
	}
	r := Report{Rubout: fmt.Sprintf("%s (0x%02X)", printable([]byte{byte(rubout)}), rubout), Editing: s.Editing, Results: []Result{}}
	if len(s.Streams) < 1 || len(s.Streams) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 streams, got %d", len(s.Streams))
	}
	names := map[string]bool{}
	for _, st := range s.Streams {
		if st.Name == "" || strings.TrimSpace(st.Name) != st.Name || len(st.Name) > 100 || names[st.Name] {
			return Report{}, fmt.Errorf("blank, padded, oversized or duplicate stream name %q", st.Name)
		}
		names[st.Name] = true
		row := Result{Name: st.Name, Operation: st.Operation, Violations: []Violation{}, Underflows: []int{}}
		var chars []byte
		switch st.Operation {
		case "encode":
			for _, c := range st.Text {
				if c > 0x7f {
					return Report{}, fmt.Errorf("stream %q: %q is not a 7-bit ASCII character", st.Name, c)
				}
				chars = append(chars, byte(c))
			}
			if len(chars) > maxChars {
				return Report{}, fmt.Errorf("stream %q: %d characters exceeds the %d limit", st.Name, len(chars), maxChars)
			}
			octets := make([]byte, len(chars))
			for i, c := range chars {
				octets[i] = c | 0x80 // 7 bits right-adjusted in an 8-bit field, marked.
			}
			row.Octets = hexText(octets)
		case "decode":
			octets, err := hex.DecodeString(strings.ReplaceAll(st.Octets, " ", ""))
			if err != nil {
				return Report{}, fmt.Errorf("stream %q: malformed hex octets: %w", st.Name, err)
			}
			if len(octets) > maxChars {
				return Report{}, fmt.Errorf("stream %q: %d characters exceeds the %d limit", st.Name, len(octets), maxChars)
			}
			row.Octets = hexText(octets)
			for i, o := range octets {
				if o&0x80 == 0 {
					row.Violations = append(row.Violations, Violation{i, fmt.Sprintf("0x%02X", o)})
				}
				chars = append(chars, o&0x7f)
			}
		default:
			return Report{}, fmt.Errorf("stream %q: unknown operation %q, want encode or decode", st.Name, st.Operation)
		}
		row.Characters = len(chars)
		row.EndsWithLF = len(chars) > 0 && chars[len(chars)-1] == lineFeed
		row.Verdict = "ends with the agreed Multics EOL, ASCII LINE FEED"
		if !row.EndsWithLF {
			row.Verdict = "does not end with LINE FEED, so Multics sees no end of line"
		}
		line := []byte{}
		for i, c := range chars {
			if s.Editing && c == byte(rubout) {
				if len(line) == 0 {
					row.Underflows = append(row.Underflows, i)
					continue
				}
				line = line[:len(line)-1]
				row.Deleted++
				continue
			}
			line = append(line, c)
		}
		row.Before = printable(chars)
		row.Canonical = printable(line)
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 89 &middot; Network ASCII codec and line canonicaliser</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}code{background:white;border:1px solid #ccd6df;padding:.1rem .3rem;overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 89 &middot; Network ASCII codec and line canonicaliser</h1>
<p>In January 1971 Bob Metcalfe wrote up some &quot;historic moments in networking&quot;: an MIT Dynamic Modeling terminal had just been turned into a Multics terminal over the ARPANET, a second experiment attached it to Harvard's PDP-10, and a third shipped a program from Harvard to MIT to run on the Evans &amp; Sutherland display and sent the picture back. None of it ran on a finished Network Control Program; it ran on what the memo calls an &quot;interim interim NCP&quot;.</p>
<p>To make the two machines hold a &quot;polite conversation&quot; a task force agreed three local conventions, and this page models them. <strong>Network ASCII</strong>: each 7-bit ASCII character travels right-adjusted in an 8-bit field with the most significant bit set, so the letter A (0x41) goes on the wire as 0xC1. <strong>Terminator</strong>: because Multics was built for line-oriented half-duplex terminals, every transmission ends with the Multics end-of-line character, ASCII LINE FEED. <strong>RUBOUT</strong>: the first driver had none, because the network input stream bypassed Multics' typewriter device interface module and so skipped line canonicalization; MIT fixed it by doing local RUBOUT editing while assembling the line, each RUBOUT deleting the character just typed.</p>
<p>Encoding marks the octets and reports them. Decoding checks that every octet really is marked, reports any that is not, and recovers the 7 bits. Control codes are shown in caret notation: LINE FEED as <code>^J</code>, RUBOUT as <code>^?</code>.</p>
<p>Rubout character: <code>{{.Rubout}}</code> &middot; Local RUBOUT editing during line assembly: {{if .Editing}}enabled{{else}}disabled{{end}}</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Operation: {{.Operation}} &middot; 7-bit characters: {{.Characters}}</p>
<p>Octets: <code>{{.Octets}}</code></p>
<p>Marking: {{if .Violations}}{{len .Violations}} octet(s) break the agreed convention &mdash; {{range .Violations}}index {{.Index}} is {{.Octet}} with its most significant bit clear; {{end}}{{else}}every octet has its most significant bit set{{end}}</p>
<p>Terminator: this transmission {{.Verdict}}.</p>
<table><tbody>
<tr><th>Assembled line before canonicalisation</th><td><code>{{.Before}}</code></td></tr>
<tr><th>After local RUBOUT editing</th><td><code>{{.Canonical}}</code></td></tr>
<tr><th>Characters deleted</th><td>{{.Deleted}}{{if .Underflows}} &middot; RUBOUT with nothing to delete at character index{{range .Underflows}} {{.}}{{end}}{{end}}</td></tr>
</tbody></table></article>{{end}}
<p>A clear most significant bit, a missing LINE FEED and a RUBOUT with nothing left to delete are reported as findings, not errors: the point of the exercise is to see a convention being broken rather than to stop at it.</p>
<p>RFC 89 also names marking and padding, which bend a message so its last data bit falls on a 36-bit word boundary. Those are not implemented here. This was one site pair's 1971 local agreement, not a network standard, and there is no NCP, no IMP-HOST protocol and no QUIT handling in this model. It is an educational model, not historical compliance.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc89.txt">Official RFC 89</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
