package main

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Profile struct {
	DefaultCase   string `json:"default_case"`
	CaseShift     string `json:"case_shift"`
	ControlEscape string `json:"control_escape"`
	EchoCase      int    `json:"echo_case"`
}
type Sequence struct {
	Name string `json:"name"`
	Keys string `json:"keys"`
}
type Scenario struct {
	Profile   Profile    `json:"profile"`
	Sequences []Sequence `json:"sequences"`
}
type Key struct {
	Index   int    `json:"index"`
	Struck  string `json:"struck"`
	Emitted string `json:"emitted"`
	Code    *int   `json:"code,omitempty"`
	Hex     string `json:"hex,omitempty"`
	Note    string `json:"note,omitempty"`
}
type Result struct {
	Name     string   `json:"name"`
	Keys     []Key    `json:"keys"`
	Codes    []int    `json:"codes"`
	Within   bool     `json:"within_128_code_set"`
	Findings []string `json:"findings"`
}
type Report struct {
	Profile  Profile  `json:"profile"`
	EchoedBy string   `json:"echoed_by"`
	EchoNote string   `json:"echo_note"`
	Results  []Result `json:"results"`
}

func (k Key) CodeText() string {
	if k.Code == nil {
		return "none"
	}
	return strconv.Itoa(*k.Code) + " · " + k.Hex
}
func (r Result) CodesText() string {
	if len(r.Codes) == 0 {
		return "none"
	}
	parts := make([]string, len(r.Codes))
	for i, c := range r.Codes {
		parts[i] = strconv.Itoa(c)
	}
	return strings.Join(parts, " ")
}

var controlNames = strings.Fields("NUL SOH STX ETX EOT ENQ ACK BEL BS HT LF VT FF CR SO SI DLE DC1 DC2 DC3 DC4 NAK SYN ETB CAN EM SUB ESC FS GS RS US")

// formatControl lists the RFC 97 section 2C characters, which this lab passes through unnormalised.
var formatControl = map[int]bool{9: true, 10: true, 11: true, 12: true, 13: true}

func codeName(c int) string {
	switch {
	case c < 32:
		return controlNames[c]
	case c == 32:
		return "SP"
	case c == 127:
		return "DEL"
	}
	return string(rune(c))
}

// controlCode maps a struck key to the control code RFC 97 section 3B asks the escape character to produce.
func controlCode(k byte) (int, bool) {
	if k >= 'a' && k <= 'z' {
		k -= 32
	}
	if k >= '@' && k <= '_' {
		return int(k) ^ 0x40, true
	}
	if k == '?' {
		return 0x7f, true
	}
	return 0, false
}

// shiftCase returns the key in the requested case and whether it was alphabetic at all.
func shiftCase(k byte, upper bool) (byte, bool) {
	switch {
	case k >= 'a' && k <= 'z':
		if upper {
			return k - 32, true
		}
		return k, true
	case k >= 'A' && k <= 'Z':
		if upper {
			return k, true
		}
		return k + 32, true
	}
	return k, false
}

func single(label, s string) (byte, error) {
	if utf8.RuneCountInString(s) != 1 {
		return 0, fmt.Errorf("%s must be a single character", label)
	}
	if s[0] < 0x20 || s[0] > 0x7e {
		return 0, fmt.Errorf("%s must be a printable ASCII character", label)
	}
	return s[0], nil
}

func plan(s Scenario) (Report, error) {
	r := Report{Profile: s.Profile, Results: []Result{}}
	if s.Profile.DefaultCase != "upper" && s.Profile.DefaultCase != "lower" {
		return Report{}, fmt.Errorf(`default_case must be "upper" or "lower"`)
	}
	upper := s.Profile.DefaultCase == "upper"
	if s.Profile.EchoCase < 1 || s.Profile.EchoCase > 3 {
		return Report{}, fmt.Errorf("echo_case must be 1, 2 or 3")
	}
	shift, err := single("case_shift", s.Profile.CaseShift)
	if err != nil {
		return Report{}, err
	}
	escape, err := single("control_escape", s.Profile.ControlEscape)
	if err != nil {
		return Report{}, err
	}
	if shift == escape {
		return Report{}, fmt.Errorf("case_shift and control_escape must differ")
	}
	if len(s.Sequences) < 1 || len(s.Sequences) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 sequences")
	}
	if s.Profile.EchoCase == 1 {
		r.EchoedBy = "serving site"
		r.EchoNote = "Case 1 is serving-site echoed, so the user site must explicitly command the server out of the RFC 97 convention 3A default first."
	} else {
		r.EchoedBy = "user site"
		r.EchoNote = "Cases 2 and 3 are user-site echoed, which is exactly what RFC 97 convention 3A has the server assume until explicitly commanded otherwise."
	}
	for _, seq := range s.Sequences {
		if seq.Name == "" || strings.TrimSpace(seq.Name) != seq.Name || len(seq.Name) > 100 {
			return Report{}, fmt.Errorf("sequence name must be non-blank, trimmed and at most 100 bytes")
		}
		if len(seq.Keys) > 1024 {
			return Report{}, fmt.Errorf("sequence %q exceeds 1024 keys", seq.Name)
		}
		row := Result{Name: seq.Name, Keys: []Key{}, Codes: []int{}, Within: true, Findings: []string{}}
		pendingShift, pendingEscape := false, false
		for i := 0; i < len(seq.Keys); i++ {
			struck := seq.Keys[i]
			if struck < 0x20 || struck > 0x7e {
				return Report{}, fmt.Errorf("sequence %q key %d is outside printable ASCII", seq.Name, i+1)
			}
			key := Key{Index: i + 1, Struck: string(struck)}
			emit := func(c int) {
				code := c
				key.Code = &code
				key.Hex = fmt.Sprintf("0x%02X", c)
				key.Emitted = codeName(c)
				row.Codes = append(row.Codes, c)
				if c < 0 || c > 127 {
					row.Within = false
				}
			}
			switch {
			case pendingEscape:
				pendingEscape = false
				if c, ok := controlCode(struck); ok {
					emit(c)
					key.Note = "control escape converted this key to " + codeName(c)
					if formatControl[c] {
						key.Note += "; format control character passed through unnormalised"
					}
				} else {
					key.Emitted = "none"
					key.Note = "control escape applied to a key with no control equivalent"
					row.Findings = append(row.Findings, fmt.Sprintf("key %d: control escape applied to %q, which has no control equivalent; nothing emitted", i+1, string(struck)))
				}
			case pendingShift:
				pendingShift = false
				out, alpha := shiftCase(struck, !upper)
				emit(int(out))
				if alpha {
					other := "lower"
					if !upper {
						other = "upper"
					}
					key.Note = "case shift emitted this key in " + other + " case"
				} else {
					key.Note = "case shift had no alphabetic key to shift; key passed through"
				}
			case struck == shift:
				pendingShift = true
				key.Emitted = "none"
				key.Note = "case shift character; shifts the next key struck"
			case struck == escape:
				pendingEscape = true
				key.Emitted = "none"
				key.Note = "control escape character; converts the next key struck"
			default:
				out, alpha := shiftCase(struck, upper)
				emit(int(out))
				if alpha {
					key.Note = "default " + s.Profile.DefaultCase + " case applied"
				}
			}
			row.Keys = append(row.Keys, key)
		}
		if pendingShift || pendingEscape {
			last := &row.Keys[len(row.Keys)-1]
			which := "case shift"
			if pendingEscape {
				which = "control escape"
			}
			last.Note = "dangling " + which + "; nothing follows it to modify"
			row.Findings = append(row.Findings, fmt.Sprintf("key %d: %s struck at the end of the sequence with nothing to modify", last.Index, which))
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 97 · Telnet input conventions on a single-case terminal</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e7eef5;padding:0 .2rem}</style>
<h1>RFC 97 · Telnet input conventions on a single-case terminal</h1>
<p>RFC 97 asks the Telnet process to make a terminal at a user site logically equivalent to one directly connected to the server site, which means the user must be able to generate all 128 ASCII character codes. A 1971 teletype could not do that. Many had one case of letters only, no way to hold down a control key for every code, and perhaps sixty keys in all. Convention 3B answers this with two-character sequences: the user declares a default case for letters, a <em>case shift</em> character that puts the next letter in the other case, and a <em>control escape</em> character that converts the next key struck into its control code. Two keys struck in order stand in for a key the terminal does not have, so a small keyboard still reaches the whole code set.</p>
<p>Terminal profile — default case: <strong>{{.Profile.DefaultCase}}</strong> · case shift: <code>{{.Profile.CaseShift}}</code> · control escape: <code>{{.Profile.ControlEscape}}</code> · echo case: <strong>{{.Profile.EchoCase}}</strong> · echoed by: <strong>{{.EchoedBy}}</strong></p>
<p>{{.EchoNote}}</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>ASCII codes received by the server: <code>{{.CodesText}}</code> · every code within the 128-code set: <strong>{{if .Within}}yes{{else}}no{{end}}</strong></p>
<table><thead><tr><th>Key</th><th>Struck</th><th>Emitted</th><th>Decimal · hex</th><th>Note</th></tr></thead><tbody>
{{range .Keys}}<tr><td>{{.Index}}</td><td><code>{{.Struck}}</code></td><td>{{.Emitted}}</td><td>{{.CodeText}}</td><td>{{.Note}}</td></tr>{{end}}</tbody></table>
{{if .Findings}}<p>Findings:</p><ul>{{range .Findings}}<li>{{.}}</li>{{end}}</ul>{{else}}<p>No findings: every key struck was accounted for.</p>{{end}}</article>{{end}}
<p>A dangling case shift or control escape, and a control escape on a key with no control equivalent, are reported as findings rather than silently dropped. RFC 97 does not say what happens when the two escape characters are struck in a row, so this lab defines its own convention: modifiers never stack, and the key after a modifier is always data.</p>
<p>This is not the Telnet of RFC 854. There is no option negotiation, no IAC command, and no network connection of any kind: only the input-translation conventions of RFC 97 section 3B, applied to a typed stream. The format control characters HT, VT, FF, LF and CR are passed through unchanged, which RFC 97 sections 2C and 3C leave for further study. RFC 97 is explicitly a first cut whose authors expected the final protocol to differ.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc97.txt">Official RFC 97</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
