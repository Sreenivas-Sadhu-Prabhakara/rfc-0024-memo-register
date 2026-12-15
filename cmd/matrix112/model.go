package main

import (
	"fmt"
	"html/template"
	"strings"
)

const (
	maxSites  = 50
	maxBuffer = 65535
)

// Buffer is one direction of chart column 2. A blank chart cell is neither a
// size nor dynamic, and stays unknown rather than defaulting to zero.
type Buffer struct {
	Chars   *int   `json:"chars,omitempty"`
	Dynamic bool   `json:"dynamic,omitempty"`
	Note    string `json:"note,omitempty"`
}

func (b Buffer) Known() bool { return b.Chars != nil || b.Dynamic }

func (b Buffer) Text() string {
	switch {
	case b.Chars != nil:
		return fmt.Sprintf("%d", *b.Chars)
	case b.Dynamic && b.Note != "":
		return "dynamic (" + b.Note + ")"
	case b.Dynamic:
		return "dynamic"
	case b.Note != "":
		return "unknown (" + b.Note + ")"
	}
	return "unknown"
}

func (b Buffer) check(site, direction string) error {
	if b.Chars == nil {
		return nil
	}
	if b.Dynamic {
		return fmt.Errorf("site %q: %s buffer is both a size and dynamic", site, direction)
	}
	if *b.Chars < 0 {
		return fmt.Errorf("site %q: %s buffer size %d is negative", site, direction, *b.Chars)
	}
	if *b.Chars > maxBuffer {
		return fmt.Errorf("site %q: %s buffer size %d exceeds %d characters", site, direction, *b.Chars, maxBuffer)
	}
	return nil
}

// Site is one transcribed row of the hand-drawn chart. Empty strings and nil
// pointers mean the cell is blank, N/A or illegible, never "no".
type Site struct {
	Name      string `json:"site"`
	System    string `json:"system,omitempty"`
	Mode      string `json:"line_or_char"`
	In        Buffer `json:"buffer_in"`
	Out       Buffer `json:"buffer_out"`
	EndOfLine string `json:"end_of_line"`
	Repr      string `json:"internal_representation"`
	Echo      string `json:"initial_echo_mode,omitempty"`
	Error     *bool  `json:"error_detection,omitempty"`
	Tape      *bool  `json:"punched_paper_tape,omitempty"`
	Interrupt string `json:"special_interrupt_actions,omitempty"`
	Terminals string `json:"terminals_supported,omitempty"`
	Modes     string `json:"communication_modes,omitempty"`
	Note      string `json:"note,omitempty"`
}

type Scenario struct {
	Chart string `json:"chart,omitempty"`
	Sites []Site `json:"sites"`
}

type Count struct {
	Value string   `json:"value"`
	Count int      `json:"count"`
	Sites []string `json:"sites"`
}

type Extreme struct {
	Chars int    `json:"chars"`
	Site  string `json:"site"`
}

type BufferStats struct {
	Direction string   `json:"direction"`
	Minimum   *Extreme `json:"minimum,omitempty"`
	Maximum   *Extreme `json:"maximum,omitempty"`
	Dynamic   []string `json:"dynamic_sites"`
	Unknown   []string `json:"unknown_sites"`
}

type Gap struct {
	Site   string `json:"site"`
	Column string `json:"column"`
}

type Report struct {
	Chart        string      `json:"chart,omitempty"`
	Sites        []Site      `json:"sites"`
	ASCII        []string    `json:"ascii_sites"`
	EBCDIC       []string    `json:"ebcdic_sites"`
	ReprUnknown  []string    `json:"internal_representation_unknown"`
	Conversion   []string    `json:"conversion_required_pairs"`
	Line         []string    `json:"line_at_a_time_sites"`
	Char         []string    `json:"character_at_a_time_sites"`
	Both         []string    `json:"both_line_and_character_sites"`
	ModeUnknown  []string    `json:"line_or_char_unknown"`
	Disagree     []string    `json:"line_versus_character_pairs"`
	EndOfLine    []Count     `json:"end_of_line_conventions"`
	EOLDistinct  []string    `json:"distinct_end_of_line_conventions"`
	EOLUnknown   []string    `json:"end_of_line_unknown"`
	BufferIn     BufferStats `json:"buffer_in"`
	BufferOut    BufferStats `json:"buffer_out"`
	Echo         []Count     `json:"initial_echo_modes"`
	EchoUnknown  []string    `json:"initial_echo_unknown"`
	ErrorYes     []string    `json:"error_detection_sites"`
	ErrorNo      []string    `json:"no_error_detection_sites"`
	ErrorUnknown []string    `json:"error_detection_unknown"`
	TapeYes      []string    `json:"punched_paper_tape_sites"`
	TapeNo       []string    `json:"no_punched_paper_tape_sites"`
	TapeUnknown  []string    `json:"punched_paper_tape_unknown"`
	Gaps         []Gap       `json:"coverage_gaps"`
}

var (
	modeValues = map[string]bool{"": true, "line": true, "char": true, "both": true}
	reprValues = map[string]bool{"": true, "ascii": true, "ebcdic": true}
	eolValues  = map[string]bool{"": true, "cr": true, "lf": true, "nl": true, "crlf": true}
)

func tally(counts []Count, value, site string) []Count {
	for i := range counts {
		if counts[i].Value == value {
			counts[i].Count++
			counts[i].Sites = append(counts[i].Sites, site)
			return counts
		}
	}
	return append(counts, Count{Value: value, Count: 1, Sites: []string{site}})
}

func bufferStats(direction string, sites []Site, pick func(Site) Buffer) BufferStats {
	stats := BufferStats{Direction: direction, Dynamic: []string{}, Unknown: []string{}}
	for _, site := range sites {
		b := pick(site)
		switch {
		case b.Chars != nil:
			if stats.Minimum == nil || *b.Chars < stats.Minimum.Chars {
				stats.Minimum = &Extreme{*b.Chars, site.Name}
			}
			if stats.Maximum == nil || *b.Chars > stats.Maximum.Chars {
				stats.Maximum = &Extreme{*b.Chars, site.Name}
			}
		case b.Dynamic:
			stats.Dynamic = append(stats.Dynamic, site.Name)
		default:
			stats.Unknown = append(stats.Unknown, site.Name)
		}
	}
	return stats
}

func plan(s Scenario) (Report, error) {
	if len(s.Sites) < 1 || len(s.Sites) > maxSites {
		return Report{}, fmt.Errorf("expected 1..%d sites, got %d", maxSites, len(s.Sites))
	}
	seen := map[string]bool{}
	for _, site := range s.Sites {
		if strings.TrimSpace(site.Name) == "" {
			return Report{}, fmt.Errorf("a site name is blank")
		}
		if seen[site.Name] {
			return Report{}, fmt.Errorf("duplicate site name %q", site.Name)
		}
		seen[site.Name] = true
		if !modeValues[site.Mode] {
			return Report{}, fmt.Errorf("site %q: line-or-char %q is not line, char, both or blank", site.Name, site.Mode)
		}
		if !reprValues[site.Repr] {
			return Report{}, fmt.Errorf("site %q: internal representation %q is not ascii, ebcdic or blank", site.Name, site.Repr)
		}
		if !eolValues[site.EndOfLine] {
			return Report{}, fmt.Errorf("site %q: end of line %q is not cr, lf, nl, crlf or blank", site.Name, site.EndOfLine)
		}
		if err := site.In.check(site.Name, "input"); err != nil {
			return Report{}, err
		}
		if err := site.Out.check(site.Name, "output"); err != nil {
			return Report{}, err
		}
	}

	r := Report{
		Chart: s.Chart, Sites: s.Sites,
		ASCII: []string{}, EBCDIC: []string{}, ReprUnknown: []string{}, Conversion: []string{},
		Line: []string{}, Char: []string{}, Both: []string{}, ModeUnknown: []string{}, Disagree: []string{},
		EndOfLine: []Count{}, EOLDistinct: []string{}, EOLUnknown: []string{},
		Echo: []Count{}, EchoUnknown: []string{},
		ErrorYes: []string{}, ErrorNo: []string{}, ErrorUnknown: []string{},
		TapeYes: []string{}, TapeNo: []string{}, TapeUnknown: []string{}, Gaps: []Gap{},
	}
	for _, site := range s.Sites {
		switch site.Repr {
		case "ascii":
			r.ASCII = append(r.ASCII, site.Name)
		case "ebcdic":
			r.EBCDIC = append(r.EBCDIC, site.Name)
		default:
			r.ReprUnknown = append(r.ReprUnknown, site.Name)
		}
		switch site.Mode {
		case "line":
			r.Line = append(r.Line, site.Name)
		case "char":
			r.Char = append(r.Char, site.Name)
		case "both":
			r.Both = append(r.Both, site.Name)
		default:
			r.ModeUnknown = append(r.ModeUnknown, site.Name)
		}
		if site.EndOfLine == "" {
			r.EOLUnknown = append(r.EOLUnknown, site.Name)
		} else {
			r.EndOfLine = tally(r.EndOfLine, site.EndOfLine, site.Name)
		}
		if site.Echo == "" {
			r.EchoUnknown = append(r.EchoUnknown, site.Name)
		} else {
			r.Echo = tally(r.Echo, site.Echo, site.Name)
		}
		switch {
		case site.Error == nil:
			r.ErrorUnknown = append(r.ErrorUnknown, site.Name)
		case *site.Error:
			r.ErrorYes = append(r.ErrorYes, site.Name)
		default:
			r.ErrorNo = append(r.ErrorNo, site.Name)
		}
		switch {
		case site.Tape == nil:
			r.TapeUnknown = append(r.TapeUnknown, site.Name)
		case *site.Tape:
			r.TapeYes = append(r.TapeYes, site.Name)
		default:
			r.TapeNo = append(r.TapeNo, site.Name)
		}
	}
	for _, c := range r.EndOfLine {
		r.EOLDistinct = append(r.EOLDistinct, c.Value)
	}

	// Each unordered pair once: a site is never compared with itself.
	for i, a := range s.Sites {
		for _, b := range s.Sites[i+1:] {
			if (a.Repr == "ascii" && b.Repr == "ebcdic") || (a.Repr == "ebcdic" && b.Repr == "ascii") {
				r.Conversion = append(r.Conversion, a.Name+" <-> "+b.Name)
			}
			if (a.Mode == "line" && b.Mode == "char") || (a.Mode == "char" && b.Mode == "line") {
				r.Disagree = append(r.Disagree, a.Name+" <-> "+b.Name)
			}
		}
	}

	r.BufferIn = bufferStats("input", s.Sites, func(s Site) Buffer { return s.In })
	r.BufferOut = bufferStats("output", s.Sites, func(s Site) Buffer { return s.Out })

	for _, site := range s.Sites {
		gap := func(missing bool, column string) {
			if missing {
				r.Gaps = append(r.Gaps, Gap{site.Name, column})
			}
		}
		gap(site.Mode == "", "1 line or char")
		gap(!site.In.Known(), "2 terminal I/O buffer (IN)")
		gap(!site.Out.Known(), "2 terminal I/O buffer (OUT)")
		gap(site.EndOfLine == "", "3 end of line")
		gap(site.Repr == "", "6 internal representation")
		gap(site.Echo == "", "8 initial echo mode")
		gap(site.Error == nil, "9 error detection")
		gap(site.Tape == nil, "10 punched paper tape")
	}
	return r, nil
}

var page = template.Must(template.New("report").Funcs(template.FuncMap{
	"known": func(s string) string {
		if s == "" {
			return "unknown"
		}
		return s
	},
	"flag": func(b *bool) string {
		if b == nil {
			return "unknown"
		}
		if *b {
			return "yes"
		}
		return "no"
	},
	"list": func(v []string) string {
		if len(v) == 0 {
			return "none"
		}
		return strings.Join(v, ", ")
	},
}).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 112 &middot; Terminal support fault lines</title>
<style>body{font:18px system-ui;max-width:1400px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;font-size:15px}th,td{text-align:left;padding:.5rem;border:1px solid #ccd6df;vertical-align:top}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}.u{color:#8a5a00;font-style:italic}</style>
<h1>RFC 112 &middot; Terminal support fault lines</h1>
<p>RFC 106 was a blank questionnaire: ten questions, posted on 3 March 1971 to the Technical Liaison at every HOST on the ARPA Network, asking how that system handled keyboard terminals. RFC 112 is the answer. T.C. O'Sullivan of Raytheon Data Systems telephoned the sites, drew their replies into one hand-ruled chart dated 25 March 1971, and circulated it on 1 April 1971 for the User/Server Site Protocol Committee, which was then arguing about TELNET.</p>
<p>The chart matters because it shows what a TELNET design had to bridge. If one host stores text in EBCDIC and another in ASCII, every character crossing between them has to be converted by somebody. If a user site hands the network a finished line while the server site expects to act on each keystroke, echoing and interrupt handling break. If one host ends a line on carriage return and another on a newline character, neither can parse the other's input. This page sorts the transcribed rows into exactly those fault lines.</p>

<article><h2>Internal representation: the code-conversion split</h2>
<p><strong>ASCII ({{len .ASCII}}):</strong> {{list .ASCII}}</p>
<p><strong>EBCDIC ({{len .EBCDIC}}):</strong> {{list .EBCDIC}}</p>
<p><strong>Not stated ({{len .ReprUnknown}}):</strong> {{list .ReprUnknown}}</p>
<p>{{len .Conversion}} site pairs need code conversion to interoperate. A pair is listed once.</p>
<p>{{list .Conversion}}</p></article>

<article><h2>Line versus character discipline</h2>
<p><strong>Line at a time ({{len .Line}}):</strong> {{list .Line}}</p>
<p><strong>Character at a time ({{len .Char}}):</strong> {{list .Char}}</p>
<p><strong>Both ({{len .Both}}):</strong> {{list .Both}}</p>
<p><strong>Not stated ({{len .ModeUnknown}}):</strong> {{list .ModeUnknown}}</p>
<p>{{len .Disagree}} pairs disagree outright, a line-at-a-time site against a character-at-a-time one. A site that reported both is compatible with either and raises no pair.</p>
<p>{{list .Disagree}}</p></article>

<article><h2>End of line</h2>
{{range .EndOfLine}}<p><strong>{{.Value}} ({{.Count}}):</strong> {{list .Sites}}</p>{{end}}
<p>Distinct conventions in play: {{list .EOLDistinct}}. Not stated: {{list .EOLUnknown}}.</p></article>

<article><h2>Buffer capacity</h2>
{{with .BufferIn}}<p><strong>Input:</strong> minimum {{if .Minimum}}{{.Minimum.Chars}} characters ({{.Minimum.Site}}){{else}}no fixed size reported{{end}}, maximum {{if .Maximum}}{{.Maximum.Chars}} characters ({{.Maximum.Site}}){{else}}no fixed size reported{{end}}. Dynamic: {{list .Dynamic}}. <span class="u">Unknown: {{list .Unknown}}</span>.</p>{{end}}
{{with .BufferOut}}<p><strong>Output:</strong> minimum {{if .Minimum}}{{.Minimum.Chars}} characters ({{.Minimum.Site}}){{else}}no fixed size reported{{end}}, maximum {{if .Maximum}}{{.Maximum.Chars}} characters ({{.Maximum.Site}}){{else}}no fixed size reported{{end}}. Dynamic: {{list .Dynamic}}. <span class="u">Unknown: {{list .Unknown}}</span>.</p>{{end}}
<p>Sites that reported a dynamic or pooled buffer are counted as dynamic and left out of the minimum and maximum, because they reported no number to compare.</p></article>

<article><h2>Echo, error detection and paper tape</h2>
{{range .Echo}}<p><strong>Initial echo mode &mdash; {{.Value}} ({{.Count}}):</strong> {{list .Sites}}</p>{{end}}
<p><span class="u">Initial echo mode not stated ({{len .EchoUnknown}}): {{list .EchoUnknown}}</span></p>
<p><strong>Error detection, yes ({{len .ErrorYes}}):</strong> {{list .ErrorYes}}. No ({{len .ErrorNo}}): {{list .ErrorNo}}. <span class="u">Unknown ({{len .ErrorUnknown}}): {{list .ErrorUnknown}}</span>.</p>
<p><strong>Punched paper tape, yes ({{len .TapeYes}}):</strong> {{list .TapeYes}}. No ({{len .TapeNo}}): {{list .TapeNo}}. <span class="u">Unknown ({{len .TapeUnknown}}): {{list .TapeUnknown}}</span>.</p></article>

<article><h2>Coverage gaps</h2>
<p>{{len .Gaps}} cells are blank, marked N/A, or illegible in the hand-drawn chart. They are reported as unknown and are never counted as a "no".</p>
<table><thead><tr><th>Site</th><th>Chart column</th></tr></thead><tbody>
{{range .Gaps}}<tr><td>{{.Site}}</td><td>{{.Column}}</td></tr>{{end}}</tbody></table></article>

<article><h2>The transcribed matrix</h2>
<table><thead><tr><th>Site</th><th>System</th><th>1 Line or char</th><th>2 Buffer IN</th><th>2 Buffer OUT</th><th>3 End of line</th><th>4 Special interrupt actions</th><th>5 Terminals supported</th><th>6 Internal representation</th><th>7 Communication modes</th><th>8 Initial echo mode</th><th>9 Error detection</th><th>10 Punched paper tape</th><th>Transcription note</th></tr></thead><tbody>
{{range .Sites}}<tr><td>{{.Name}}</td><td>{{known .System}}</td><td>{{known .Mode}}</td><td>{{.In.Text}}</td><td>{{.Out.Text}}</td><td>{{known .EndOfLine}}</td><td>{{known .Interrupt}}</td><td>{{known .Terminals}}</td><td>{{known .Repr}}</td><td>{{known .Modes}}</td><td>{{known .Echo}}</td><td>{{flag .Error}}</td><td>{{flag .Tape}}</td><td>{{.Note}}</td></tr>{{end}}</tbody></table></article>

<p><strong>Where this data comes from.</strong> {{known .Chart}} The RFC 112 text file carries only O'Sullivan's covering letter; the chart exists solely in the PDF rendition, hand-lettered on ruled paper. Every value above was read by eye from page 2 and page 3 of that scan and may contain reading errors. Ditto marks were expanded to the value they repeat. Four buffer cells could not be read at all &mdash; SRI-AI input and output, and the output figures for ARC and for MAC on the PDP-10 &mdash; and are reported unknown. SDC's output buffer is legible but says "indeterminate" rather than a number. Six sites have "N.A." under initial echo mode, UCLA's echo cell holds an ambiguous ditto and a question mark, and Lincoln Laboratory's paper tape cell says "N/A"; all are unknown here. The chart writes MAC twice, for two different machines, so this transcription distinguishes them as MAC (PDP-10 DMCG) and MAC (Multics).</p>
<p>This is a snapshot of 25 March 1971, taken while TELNET was still being argued about. It is a historical record, not a protocol recommendation, and nothing here describes a system in use today. The companion lab <code>cmd/survey106</code> models the questionnaire that produced it; because RFC 106 carries only the blank form, that lab's answers are invented. This one is the real reply data.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc112.txt">Official RFC 112</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
