package main

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Profile struct {
	Escape          string `json:"escape"`
	CharacterDelete string `json:"character_delete"`
	LineDelete      string `json:"line_delete"`
	LogicalLineEnd  string `json:"logical_line_end"`
	SystemEscape    string `json:"system_escape"`
	HostLineEnd     string `json:"host_line_end"`
}
type Sequence struct {
	Name string `json:"name"`
	Keys string `json:"keys"`
}
type Scenario struct {
	Profile   Profile    `json:"profile"`
	Sequences []Sequence `json:"sequences"`
}
type Code struct {
	Code int    `json:"code"`
	Hex  string `json:"hex"`
	Name string `json:"name"`
}
type Coverage struct {
	GraphicKeys       int      `json:"graphic_keys"`
	ControlKeys       int      `json:"control_keys"`
	KeyableKeys       int      `json:"keyable_keys"`
	KeysWithoutASCII  []string `json:"keys_with_no_single_ascii_code"`
	DirectlyKeyable   int      `json:"directly_keyable_codes"`
	EscapeOnly        int      `json:"escape_only_codes"`
	Unreachable       int      `json:"unreachable_codes"`
	Sum               int      `json:"sum"`
	SumsTo128         bool     `json:"sums_to_128"`
	UnkeyableGraphics []Code   `json:"unkeyable_graphics"`
	UnkeyableControls []Code   `json:"unkeyable_controls"`
}
type Keystroke struct {
	Index  int    `json:"index"`
	Key    string `json:"key"`
	Code   *int   `json:"code,omitempty"`
	Hex    string `json:"hex,omitempty"`
	Action string `json:"action"`
}
type Line struct {
	Index      int    `json:"index,omitempty"`
	Codes      []int  `json:"codes"`
	Text       string `json:"text"`
	Terminator string `json:"terminator"`
}
type Result struct {
	Name        string      `json:"name"`
	Keys        []Keystroke `json:"keys"`
	Lines       []Line      `json:"lines"`
	Pending     *Line       `json:"pending_line,omitempty"`
	UserProgram []string    `json:"user_program"`
	Findings    []string    `json:"findings"`
}
type Report struct {
	Profile         Profile  `json:"profile"`
	HostLineEndCode *int     `json:"host_line_end_code,omitempty"`
	HostLineEndNote string   `json:"host_line_end_note"`
	Coverage        Coverage `json:"coverage"`
	Results         []Result `json:"results"`
}

// cent is the 2741 cent graphic, a key the terminal has and ASCII has no code for.
const cent = '¢'

// unkeyable lists the 7 ASCII graphics RFC 110 says a 2741 cannot key.
const unkeyable = "{}[]^\\`"

var controlNames = strings.Fields("NUL SOH STX ETX EOT ENQ ACK BEL BS HT LF VT FF CR SO SI DLE DC1 DC2 DC3 DC4 NAK SYN ETB CAN EM SUB ESC FS GS RS US")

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

func keyable2741(k rune) bool {
	switch k {
	case ' ', '\b', '\t', '\n', cent:
		return true
	}
	return k >= 0x21 && k <= 0x7e && !strings.ContainsRune(unkeyable, k)
}

func keyLabel(k rune) string {
	switch k {
	case ' ':
		return "SP"
	case '\b':
		return "BS"
	case '\t':
		return "HT"
	case '\n':
		return "NL"
	case cent:
		return "cent"
	}
	if k < 0x21 || k > 0x7e {
		return fmt.Sprintf("U+%04X", k)
	}
	return string(k)
}

func hexValue(k rune) (int, bool) {
	switch {
	case k >= '0' && k <= '9':
		return int(k - '0'), true
	case k >= 'a' && k <= 'f':
		return int(k-'a') + 10, true
	case k >= 'A' && k <= 'F':
		return int(k-'A') + 10, true
	}
	return 0, false
}

// escapeReachable: this lab's escape form is the escape key plus two hexadecimal
// digits naming the target code, so it reaches every code in 0..127 and no other.
func escapeReachable(c int) bool { return c >= 0 && c <= 127 }

// coverage partitions the 128 ASCII codes rather than asserting RFC 110's arithmetic.
func coverage() Coverage {
	c := Coverage{
		KeysWithoutASCII:  []string{"the cent graphic", "the New Line control (NL)"},
		UnkeyableGraphics: []Code{},
		UnkeyableControls: []Code{},
	}
	keyable := map[int]bool{0x20: true, 0x08: true, 0x09: true} // SP, BS, HT
	for code := 0x21; code <= 0x7e; code++ {
		if !strings.ContainsRune(unkeyable, rune(code)) {
			keyable[code] = true
			c.GraphicKeys++
		}
	}
	c.GraphicKeys++   // the cent key, which has no single ASCII code
	c.ControlKeys = 4 // SP, BS, HT and NL; NL has no single ASCII code
	c.KeyableKeys = c.GraphicKeys + c.ControlKeys
	for code := 0; code < 128; code++ {
		switch {
		case keyable[code]:
			c.DirectlyKeyable++
		case escapeReachable(code):
			c.EscapeOnly++
			entry := Code{Code: code, Hex: fmt.Sprintf("0x%02X", code), Name: codeName(code)}
			if code < 0x20 || code == 0x7f {
				c.UnkeyableControls = append(c.UnkeyableControls, entry)
			} else {
				c.UnkeyableGraphics = append(c.UnkeyableGraphics, entry)
			}
		default:
			c.Unreachable++
		}
	}
	c.Sum = c.DirectlyKeyable + c.EscapeOnly + c.Unreachable
	c.SumsTo128 = c.Sum == 128
	return c
}

func (c Coverage) GraphicsText() string { return codesText(c.UnkeyableGraphics) }
func (c Coverage) ControlsText() string { return codesText(c.UnkeyableControls) }
func (c Coverage) WithoutASCIIText() string {
	return strings.Join(c.KeysWithoutASCII, " and ")
}

func codesText(list []Code) string {
	parts := make([]string, len(list))
	for i, e := range list {
		parts[i] = e.Name + " " + e.Hex
	}
	return strings.Join(parts, " · ")
}

func (k Keystroke) CodeText() string {
	if k.Code == nil {
		return "none"
	}
	return strconv.Itoa(*k.Code) + " · " + k.Hex
}

func (l Line) CodesText() string {
	if len(l.Codes) == 0 {
		return "none"
	}
	parts := make([]string, len(l.Codes))
	for i, c := range l.Codes {
		parts[i] = strconv.Itoa(c)
	}
	return strings.Join(parts, " ")
}

func (r Report) HostLineEndText() string {
	if r.HostLineEndCode == nil {
		return "no single ASCII code"
	}
	return fmt.Sprintf("%d · 0x%02X", *r.HostLineEndCode, *r.HostLineEndCode)
}

// lineText renders delivered codes, naming the ones with no printable graphic.
func lineText(codes []int) string {
	var b strings.Builder
	for _, c := range codes {
		if c > 0x20 && c < 0x7f {
			b.WriteRune(rune(c))
			continue
		}
		b.WriteString("<" + codeName(c) + ">")
	}
	return b.String()
}

func special(label, s string) (rune, error) {
	if utf8.RuneCountInString(s) != 1 {
		return 0, fmt.Errorf("%s must be a single character", label)
	}
	k := []rune(s)[0]
	if k < 0x20 || k > 0x7e {
		return 0, fmt.Errorf("%s must be a printable ASCII character", label)
	}
	if !keyable2741(k) {
		return 0, fmt.Errorf("%s (%s) is not a graphic a 2741 can key", label, string(k))
	}
	return k, nil
}

func plan(s Scenario) (Report, error) {
	r := Report{Profile: s.Profile, Coverage: coverage(), Results: []Result{}}
	switch s.Profile.HostLineEnd {
	case "nl":
		r.HostLineEndNote = "The NL key is delivered as the host's own new-line signal. RFC 110 notes NL has no defined ASCII code, so this lab reports no code for it."
	case "cr":
		code := 0x0d
		r.HostLineEndCode = &code
		r.HostLineEndNote = "The NL key is translated to CR, the line end this host expects."
	case "lf":
		code := 0x0a
		r.HostLineEndCode = &code
		r.HostLineEndNote = "The NL key is translated to LF, the line end this host expects."
	default:
		return Report{}, fmt.Errorf(`host_line_end must be "nl", "cr" or "lf"`)
	}
	escape, err := special("escape", s.Profile.Escape)
	if err != nil {
		return Report{}, err
	}
	charDelete, err := special("character_delete", s.Profile.CharacterDelete)
	if err != nil {
		return Report{}, err
	}
	lineDelete, err := special("line_delete", s.Profile.LineDelete)
	if err != nil {
		return Report{}, err
	}
	lineEnd, err := special("logical_line_end", s.Profile.LogicalLineEnd)
	if err != nil {
		return Report{}, err
	}
	systemEscape, err := special("system_escape", s.Profile.SystemEscape)
	if err != nil {
		return Report{}, err
	}
	seen := map[rune]bool{}
	for _, k := range []rune{escape, charDelete, lineDelete, lineEnd, systemEscape} {
		if seen[k] {
			return Report{}, fmt.Errorf("the five special characters must all differ; %s is used twice", string(k))
		}
		seen[k] = true
	}
	if len(s.Sequences) < 1 || len(s.Sequences) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 sequences")
	}
	for _, seq := range s.Sequences {
		if seq.Name == "" || strings.TrimSpace(seq.Name) != seq.Name || len(seq.Name) > 100 {
			return Report{}, fmt.Errorf("sequence name must be non-blank, trimmed and at most 100 bytes")
		}
		keys := []rune(seq.Keys)
		if len(keys) > 1024 {
			return Report{}, fmt.Errorf("sequence %q exceeds 1024 keystrokes", seq.Name)
		}
		row := Result{Name: seq.Name, Keys: []Keystroke{}, Lines: []Line{}, UserProgram: []string{}, Findings: []string{}}
		var line []int
		var user []rune
		toUser, escaping := false, false
		digits, value, escapeAt := 0, 0, 0
		// closeLine delivers the current line if anything was keyed since the last line end.
		closeLine := func(terminator string) bool {
			if len(line) == 0 {
				return false
			}
			row.Lines = append(row.Lines, Line{Index: len(row.Lines) + 1, Codes: line, Text: lineText(line), Terminator: terminator})
			line = nil
			return true
		}
		for i, k := range keys {
			if !keyable2741(k) {
				return Report{}, fmt.Errorf("sequence %q keystroke %d (%s) is not on the 2741 keyboard", seq.Name, i+1, keyLabel(k))
			}
			stroke := Keystroke{Index: i + 1, Key: keyLabel(k)}
			if escaping {
				if v, ok := hexValue(k); ok {
					value = value*16 + v
					digits++
					if digits < 2 {
						stroke.Action = "escape: first hexadecimal digit of the target code"
						row.Keys = append(row.Keys, stroke)
						continue
					}
					escaping = false
					if !escapeReachable(value) {
						return Report{}, fmt.Errorf("sequence %q keystroke %d names target code %d, outside 0..127", seq.Name, i+1, value)
					}
					code := value
					line = append(line, code)
					stroke.Code = &code
					stroke.Hex = fmt.Sprintf("0x%02X", code)
					stroke.Action = "escape: delivered " + codeName(code) + ", which the 2741 cannot key directly"
					row.Keys = append(row.Keys, stroke)
					continue
				}
				escaping, digits, value = false, 0, 0
				row.Findings = append(row.Findings, fmt.Sprintf("keystroke %d: escape sequence abandoned; %s is not a hexadecimal digit", i+1, keyLabel(k)))
				stroke.Action = "escape sequence abandoned here; "
			}
			switch {
			case toUser && k != systemEscape:
				user = append(user, k)
				stroke.Action += "interpreted by the user program, not sent to the server host"
			case k == systemEscape:
				if toUser {
					row.UserProgram = append(row.UserProgram, string(user))
					user, toUser = nil, false
					stroke.Action += "system escape: excursion ends, keys go to the server host again"
				} else {
					toUser = true
					stroke.Action += "system escape: keys now go to the user program"
				}
			case k == escape:
				escaping, digits, value, escapeAt = true, 0, 0, i+1
				stroke.Action += "escape: the next two hexadecimal digits name the target ASCII code"
			case k == charDelete:
				if len(line) == 0 {
					row.Findings = append(row.Findings, fmt.Sprintf("keystroke %d: character delete with nothing to delete; the input line was empty", i+1))
					stroke.Action += "character delete with nothing to delete"
					break
				}
				dropped := line[len(line)-1]
				line = line[:len(line)-1]
				stroke.Action += "character delete: removed itself and the preceding " + codeName(dropped)
			case k == lineDelete:
				if len(line) == 0 {
					row.Findings = append(row.Findings, fmt.Sprintf("keystroke %d: line delete on an empty input line; nothing to delete", i+1))
					stroke.Action += "line delete on an empty input line"
					break
				}
				stroke.Action += fmt.Sprintf("line delete: removed itself and the %d characters of the current input line", len(line))
				line = nil
			case k == lineEnd:
				if closeLine("logical line end character") {
					stroke.Action += fmt.Sprintf("logical line end: closed logical line %d, treated as if NL were keyed", len(row.Lines))
					break
				}
				stroke.Action += "logical line end with nothing keyed since the last line end; no line delivered"
			case k == '\n':
				if closeLine("NL key") {
					stroke.Action += fmt.Sprintf("NL: closed logical line %d", len(row.Lines))
					break
				}
				stroke.Action += "NL with nothing keyed since the last line end; no line delivered"
			case k == cent:
				row.Findings = append(row.Findings, fmt.Sprintf("keystroke %d: the cent key has no single ASCII code; nothing delivered to the server host", i+1))
				stroke.Action += "cent graphic keyed; it has no single ASCII code, so nothing was delivered"
			default:
				code := int(k)
				line = append(line, code)
				stroke.Code = &code
				stroke.Hex = fmt.Sprintf("0x%02X", code)
				stroke.Action += "delivered " + codeName(code)
			}
			row.Keys = append(row.Keys, stroke)
		}
		if escaping {
			row.Findings = append(row.Findings, fmt.Sprintf("keystroke %d: escape left dangling at the end of input; no target code followed it", escapeAt))
		}
		if toUser {
			row.UserProgram = append(row.UserProgram, string(user))
			row.Findings = append(row.Findings, "the system-escape excursion was never closed; the rest of the input went to the user program")
		}
		if len(line) > 0 {
			row.Pending = &Line{Codes: line, Text: lineText(line), Terminator: "none; no line end was keyed"}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 110 · A 2741 keyboard reaching all 128 ASCII codes</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e7eef5;padding:0 .2rem}</style>
<h1>RFC 110 · A 2741 keyboard reaching all 128 ASCII codes</h1>
<p>An IBM 2741 can key {{.Coverage.KeyableKeys}} different codes: {{.Coverage.GraphicKeys}} graphics plus the four controls SP, BS, HT and NL. ASCII has 128. The gap is not only a matter of count, and it runs both ways. Two keys the terminal has, {{.Coverage.WithoutASCIIText}}, have no single ASCII code at all, which is a different thing from an ASCII code with no key. Taking those two away leaves {{.Coverage.DirectlyKeyable}} codes a user can strike directly, and {{.Coverage.EscapeOnly}} ASCII codes with no key on the keyboard. RFC 110 answers that by choosing one key as an <em>escape</em> (or prefix) character which, together with the characters following it, converts into any desired ASCII code. Two or three keys struck in order stand in for a key the terminal does not have.</p>
<p>When NL is keyed, RFC 110 has the receiving program translate it into whichever line end suits the host: NL, CR or LF. This run uses <strong>{{.Profile.HostLineEnd}}</strong> ({{.HostLineEndText}}). {{.HostLineEndNote}}</p>
<h2>Coverage of the 128 ASCII codes</h2>
<table><thead><tr><th>Part</th><th>Codes</th></tr></thead><tbody>
<tr><td>Directly keyable on the 2741</td><td>{{.Coverage.DirectlyKeyable}}</td></tr>
<tr><td>Reachable only through the escape convention</td><td>{{.Coverage.EscapeOnly}}</td></tr>
<tr><td>Unreachable</td><td>{{.Coverage.Unreachable}}</td></tr>
<tr><th>Sum</th><th>{{.Coverage.Sum}}{{if .Coverage.SumsTo128}} — the three parts account for every ASCII code{{else}} — the partition does not add up{{end}}</th></tr>
</tbody></table>
<p>The {{.Coverage.EscapeOnly}} codes needing the escape are the 7 ASCII graphics a 2741 cannot key and the 31 other ASCII controls it cannot key.</p>
<p>Graphics ({{len .Coverage.UnkeyableGraphics}}): <code>{{.Coverage.GraphicsText}}</code></p>
<p>Controls ({{len .Coverage.UnkeyableControls}}): <code>{{.Coverage.ControlsText}}</code></p>
<h2>Translating keyed sequences into logical lines</h2>
<p>Terminal profile — escape: <code>{{.Profile.Escape}}</code> · character delete: <code>{{.Profile.CharacterDelete}}</code> · line delete: <code>{{.Profile.LineDelete}}</code> · logical line end: <code>{{.Profile.LogicalLineEnd}}</code> · system escape: <code>{{.Profile.SystemEscape}}</code></p>
{{range .Results}}<article><h3>{{.Name}}</h3>
<table><thead><tr><th>Keystroke</th><th>Key</th><th>Decimal · hex</th><th>What happened</th></tr></thead><tbody>
{{range .Keys}}<tr><td>{{.Index}}</td><td><code>{{.Key}}</code></td><td>{{.CodeText}}</td><td>{{.Action}}</td></tr>{{end}}</tbody></table>
{{if .Lines}}<p>Logical lines delivered to the server host:</p><ul>{{range .Lines}}<li>Line {{.Index}}: <code>{{.Text}}</code> — codes <code>{{.CodesText}}</code>, closed by the {{.Terminator}}</li>{{end}}</ul>{{else}}<p>No complete logical line was delivered to the server host.</p>{{end}}
{{with .Pending}}<p>Still in the input line when the input ended, not yet delivered: <code>{{.Text}}</code> — codes <code>{{.CodesText}}</code></p>{{end}}
{{if .UserProgram}}<p>Interpreted by the user program instead of the server host:</p><ul>{{range .UserProgram}}<li><code>{{.}}</code></li>{{end}}</ul>{{end}}
{{if .Findings}}<p>Findings:</p><ul>{{range .Findings}}<li>{{.}}</li>{{end}}</ul>{{else}}<p>No findings: every keystroke was accounted for.</p>{{end}}</article>{{end}}
<p>RFC 110 fixes the shape of the convention, not its encoding beyond "escape plus following characters". The encoding here is this lab's own: <strong>the escape key followed by two hexadecimal digits naming the target ASCII code</strong>, so that a brace is reached as escape 7 B. RFC 110 itself recommends mnemonic pairs instead (escape then <code>(</code> for a left brace, escape then two letters such as C R for a control); the uniform hexadecimal form was chosen so that the reachable set is exactly 0 to 127 and can be checked against the coverage partition.</p>
<p>Other rules this lab had to choose, marked as its own: a line end — either the logical line end character or NL — delivers a line only if something was keyed since the last one, so a logical line end followed by NL does not produce an empty extra line; inside a system-escape excursion every key is literal text for the user program, with no editing and no escape; and a dangling escape, a character delete with nothing to delete, and a line delete on an empty line are reported as findings rather than treated as errors.</p>
<p>Nothing here connects to a network or a server host. There is no INS or INR network control command, no attention button, and none of the other user-program commands RFC 110 lists. The cent graphic has no ASCII code at all, so keying it delivers nothing.</p>
<p>RFC 110 carries a notice that it was not reviewed for public release, is intended only for use with the ARPA network, and should not be quoted or cited in any publication unrelated to that network. It is a historical document, not a production protocol recommendation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc110.txt">Official RFC 110</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
