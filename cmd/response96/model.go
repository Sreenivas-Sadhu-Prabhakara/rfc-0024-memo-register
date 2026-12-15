package main

import (
	"fmt"
	"html/template"
	"strings"
	"unicode/utf8"
)

// Granularity of an access approach's declared per-interaction overhead.
const (
	perCharacter = "character"
	perCommand   = "command"
)

type Command struct {
	Name       string   `json:"name"`
	Words      []string `json:"command_words"`
	Operands   int      `json:"operand_chars"`
	Delimiters int      `json:"delimiters"`
}
type Speed struct {
	Label string `json:"label"`
	Rate  int    `json:"chars_per_second"`
}
type Approach struct {
	Name     string `json:"name"`
	Overhead int    `json:"overhead_ms"`
	Per      string `json:"overhead_per"`
}
type Scenario struct {
	Commands   []Command  `json:"commands"`
	Speeds     []Speed    `json:"speeds"`
	Approaches []Approach `json:"approaches"`
}

type CommandRow struct {
	Name       string `json:"name"`
	Words      string `json:"command_words"`
	WordCount  int    `json:"command_word_count"`
	WordChars  int    `json:"command_word_chars"`
	Operands   int    `json:"operand_chars"`
	Delimiters int    `json:"delimiters"`
	Full       int    `json:"typed_in_full"`
	Recognised int    `json:"typed_with_recognition"`
	Echoed     int    `json:"echoed_by_system"`
	Saved      int    `json:"keystrokes_saved"`
	SavedPct   int64  `json:"saved_percent_hundredths"`
}
type CellRow struct {
	Command      string `json:"command"`
	FullMs       string `json:"full_ms"`
	RecognisedMs string `json:"recognised_ms"`
	SavedMs      string `json:"saved_ms"`
	full, rec    int64
}
type Cell struct {
	Approach     string    `json:"approach"`
	Overhead     int       `json:"overhead_ms"`
	Per          string    `json:"overhead_per"`
	Commands     []CellRow `json:"commands"`
	FullMs       string    `json:"total_full_ms"`
	RecognisedMs string    `json:"total_recognised_ms"`
	SavedMs      string    `json:"total_saved_ms"`
	full, rec    int64
}
type SpeedBlock struct {
	Label      string   `json:"label"`
	Rate       int      `json:"chars_per_second"`
	Approaches []Cell   `json:"approaches"`
	Fastest    []string `json:"fastest_by_recognised_typing"`
}
type Report struct {
	Commands        []CommandRow `json:"commands"`
	TotalFull       int          `json:"total_typed_in_full"`
	TotalRecognised int          `json:"total_typed_with_recognition"`
	TotalSaved      int          `json:"total_keystrokes_saved"`
	TotalSavedPct   int64        `json:"total_saved_percent_hundredths"`
	Approaches      []string     `json:"approach_names"`
	Speeds          []SpeedBlock `json:"speeds"`
	Unit            int64        `json:"millisecond_denominator"`
}

func (c CommandRow) SavedPctText() string  { return percent(c.SavedPct) }
func (r Report) TotalSavedPctText() string { return percent(r.TotalSavedPct) }

func percent(hundredths int64) string {
	return fmt.Sprintf("%d.%02d", hundredths/100, hundredths%100)
}

// milli renders exact timing units as truncated milliseconds for display only.
func milli(units, denom int64) string {
	return fmt.Sprintf("%d.%03d", units/denom, (units%denom)*1000/denom)
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// elapsed is the pipelining rule: an interaction completes no faster than its
// characters move at terminal speed, and no faster than its overhead allows.
func elapsed(chars int, period, overhead int64, per string) int64 {
	transmission := int64(chars) * period
	if per == perCharacter {
		overhead *= int64(chars)
	}
	if overhead > transmission {
		return overhead
	}
	return transmission
}

func named(name string, seen map[string]bool) bool {
	if name == "" || strings.TrimSpace(name) != name || len(name) > 100 || seen[name] {
		return false
	}
	seen[name] = true
	return true
}

func plan(s Scenario) (Report, error) {
	if len(s.Commands) < 1 || len(s.Commands) > 100 {
		return Report{}, fmt.Errorf("expected 1..100 commands")
	}
	if len(s.Speeds) < 1 || len(s.Speeds) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 terminal speeds")
	}
	if len(s.Approaches) < 1 || len(s.Approaches) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 access approaches")
	}
	report := Report{Commands: []CommandRow{}, Approaches: []string{}, Speeds: []SpeedBlock{}}
	commandNames := map[string]bool{}
	for _, c := range s.Commands {
		if !named(c.Name, commandNames) {
			return Report{}, fmt.Errorf("command names must be unique, trimmed, non-blank and at most 100 bytes")
		}
		if len(c.Words) < 1 || len(c.Words) > 10 {
			return Report{}, fmt.Errorf("command %q: expected 1..10 command words", c.Name)
		}
		if c.Operands < 0 || c.Operands > 1000 || c.Delimiters < 0 || c.Delimiters > 1000 {
			return Report{}, fmt.Errorf("command %q: operand characters and delimiters must each be 0..1000", c.Name)
		}
		row := CommandRow{Name: c.Name, Words: strings.Join(c.Words, " "), WordCount: len(c.Words), Operands: c.Operands, Delimiters: c.Delimiters}
		for _, w := range c.Words {
			n := utf8.RuneCountInString(w)
			if n < 1 || n > 64 || strings.TrimSpace(w) != w {
				return Report{}, fmt.Errorf("command %q: each command word must be trimmed and 1..64 characters", c.Name)
			}
			row.WordChars += n
		}
		row.Full = row.WordChars + c.Operands + c.Delimiters
		row.Recognised = row.WordCount + c.Operands + c.Delimiters
		row.Echoed = row.WordChars - row.WordCount
		row.Saved = row.Full - row.Recognised
		row.SavedPct = int64(row.Saved) * 10000 / int64(row.Full)
		report.Commands = append(report.Commands, row)
		report.TotalFull += row.Full
		report.TotalRecognised += row.Recognised
		report.TotalSaved += row.Saved
	}
	report.TotalSavedPct = int64(report.TotalSaved) * 10000 / int64(report.TotalFull)

	// One timing unit is a millisecond divided by the least common multiple of
	// the terminal speeds, so every character time below is an exact integer.
	denom := int64(1)
	speedLabels := map[string]bool{}
	for _, sp := range s.Speeds {
		if !named(sp.Label, speedLabels) {
			return Report{}, fmt.Errorf("terminal speed labels must be unique, trimmed, non-blank and at most 100 bytes")
		}
		if sp.Rate < 1 || sp.Rate > 1000 {
			return Report{}, fmt.Errorf("terminal speed %q: characters per second must be 1..1000", sp.Label)
		}
		denom = denom / gcd(denom, int64(sp.Rate)) * int64(sp.Rate)
		if denom > 10_000_000 {
			return Report{}, fmt.Errorf("terminal speeds share no exact timing base within the supported range")
		}
	}
	report.Unit = denom

	approachNames := map[string]bool{}
	for _, a := range s.Approaches {
		if !named(a.Name, approachNames) {
			return Report{}, fmt.Errorf("access approach names must be unique, trimmed, non-blank and at most 100 bytes")
		}
		if a.Overhead < 0 || a.Overhead > 60000 {
			return Report{}, fmt.Errorf("approach %q: per-interaction overhead must be 0..60000 ms", a.Name)
		}
		if a.Per != perCharacter && a.Per != perCommand {
			return Report{}, fmt.Errorf("approach %q: overhead_per must be %q or %q", a.Name, perCharacter, perCommand)
		}
		report.Approaches = append(report.Approaches, a.Name)
	}

	for _, sp := range s.Speeds {
		block := SpeedBlock{Label: sp.Label, Rate: sp.Rate, Approaches: []Cell{}, Fastest: []string{}}
		period := denom / int64(sp.Rate) * 1000
		for _, a := range s.Approaches {
			cell := Cell{Approach: a.Name, Overhead: a.Overhead, Per: a.Per, Commands: []CellRow{}}
			overhead := int64(a.Overhead) * denom
			for _, row := range report.Commands {
				full := elapsed(row.Full, period, overhead, a.Per)
				rec := elapsed(row.Recognised, period, overhead, a.Per)
				cell.Commands = append(cell.Commands, CellRow{
					Command: row.Name, FullMs: milli(full, denom), RecognisedMs: milli(rec, denom),
					SavedMs: milli(full-rec, denom), full: full, rec: rec,
				})
				cell.full += full
				cell.rec += rec
			}
			cell.FullMs, cell.RecognisedMs = milli(cell.full, denom), milli(cell.rec, denom)
			cell.SavedMs = milli(cell.full-cell.rec, denom)
			block.Approaches = append(block.Approaches, cell)
		}
		best := block.Approaches[0].rec
		for _, c := range block.Approaches[1:] {
			if c.rec < best {
				best = c.rec
			}
		}
		for _, c := range block.Approaches {
			if c.rec == best {
				block.Fastest = append(block.Fastest, c.Approach)
			}
		}
		report.Speeds = append(report.Speeds, block)
	}
	return report, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 96 &middot; Typing economy and response time for remote NIC access</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}section{margin:2.5rem 0}</style>
<h1>RFC 96 &middot; Typing economy and response time for remote NIC access</h1>
<p>In February 1971 the Network Information Center ran its online service on NLS(T), the typewriter version of the SRI Online System. It was comfortable on a local terminal running at 30 characters a second. RFC 96 asks a plain question: what happens when the same system is reached across the network by someone sitting at a 10 character per second terminal, behind a heavily loaded host?</p>
<p>Two details of NLS(T) carry the question. A command is a pair of words &mdash; an operation class and a data structure type &mdash; followed by operands and delimiters. And the system is full duplex: the user types only the <strong>first character</strong> of each command word, and the system immediately spells out the rest as feedback. So the user types fewer characters, but every one of those spelled-out characters still has to arrive, and each interaction still has to cross whatever sits between the terminal and SRI.</p>
<p>RFC 96 proposes three ways to bridge that gap &mdash; User Program Telnet, an NLS(T) Front End, and Monitor Telnet &mdash; and proposes measuring them for about three calendar months with one cooperating site. It reports no measurements. This page does the arithmetic those measurements would be fed into: how many keystrokes first-character recognition saves, and what that saving is worth in time at each terminal speed under each access approach.</p>

<section><h2>What the user types</h2>
<p>Typed in full means every character of both command words. Typed with recognition means one character per command word. Operands and delimiters are typed either way. Characters echoed by the system are the spell-out that recognition buys, which is exactly the keystroke saving.</p>
<table><thead><tr><th>Command</th><th>Command words</th><th>Word chars</th><th>Operand chars</th><th>Delimiters</th><th>Typed in full</th><th>Typed with recognition</th><th>Echoed by system</th><th>Keystrokes saved</th><th>Saved %</th></tr></thead><tbody>
{{range .Commands}}<tr><td>{{.Name}}</td><td>{{.Words}}</td><td>{{.WordChars}} in {{.WordCount}}</td><td>{{.Operands}}</td><td>{{.Delimiters}}</td><td>{{.Full}}</td><td>{{.Recognised}}</td><td>{{.Echoed}}</td><td>{{.Saved}}</td><td>{{.SavedPctText}}</td></tr>{{end}}
<tr><th>All commands</th><th></th><th></th><th></th><th></th><th>{{.TotalFull}}</th><th>{{.TotalRecognised}}</th><th>{{.TotalSaved}}</th><th>{{.TotalSaved}}</th><th>{{.TotalSavedPctText}}</th></tr></tbody></table></section>

<section><h2>Total elapsed time by terminal speed and access approach</h2>
<p>Each interaction takes the larger of two things: the time its characters need at terminal speed, and the declared overhead of the access approach. An approach charging overhead per character pays it once for every character; an approach charging per command pays it once for the whole parsed command. Every figure is milliseconds for the whole command set, typed with recognition, with the figure for typing in full in brackets.</p>
<table><thead><tr><th>Terminal speed</th>{{range .Approaches}}<th>{{.}}</th>{{end}}<th>Fastest with recognition</th></tr></thead><tbody>
{{range .Speeds}}<tr><td>{{.Label}} ({{.Rate}} char/sec)</td>{{range .Approaches}}<td>{{.RecognisedMs}} ({{.FullMs}})</td>{{end}}<td>{{range $i, $n := .Fastest}}{{if $i}}, {{end}}{{$n}}{{end}}</td></tr>{{end}}</tbody></table>
<p>Where two approaches are listed as fastest they are exactly equal: the terminal is slow enough to hide the difference between their overheads.</p></section>

{{range .Speeds}}<section><h2>{{.Label}} &mdash; {{.Rate}} char/sec, per command</h2>
{{range .Approaches}}<article><h3>{{.Approach}}</h3>
<p>Declared overhead: {{.Overhead}} ms per {{.Per}} &middot; Totals: {{.FullMs}} ms typed in full, {{.RecognisedMs}} ms with recognition, {{.SavedMs}} ms saved.</p>
<table><thead><tr><th>Command</th><th>Typed in full (ms)</th><th>With recognition (ms)</th><th>Saved (ms)</th></tr></thead><tbody>
{{range .Commands}}<tr><td>{{.Command}}</td><td>{{.FullMs}}</td><td>{{.RecognisedMs}}</td><td>{{.SavedMs}}</td></tr>{{end}}</tbody></table></article>{{end}}
</section>{{end}}

<section><h2>How to read the saving</h2>
<p>Compare the saved-millisecond totals down the terminal speed sections. At 10 char/sec a saved keystroke is worth a tenth of a second, and recognition is worth seconds across a handful of commands. At 30 char/sec the same keystroke is worth a third of that, and once an access approach's overhead exceeds the character time the saving stops shrinking with speed and flattens out at the overhead instead: the connection, not the typewriter, has become the limit. That is the trade RFC 96 proposed to measure.</p></section>

<section><h2>Boundaries</h2>
<p><strong>The per-approach overheads are illustrative input, not measurements.</strong> RFC 96 proposes to collect response-time statistics and does not report any. Changing them changes every time on this page, and nothing here establishes what a real User Program Telnet, NLS(T) Front End or Monitor Telnet would have cost.</p>
<p>No network, no NLS and no human factors are modelled. Timing assumes a steady character rate with no line turnaround, no propagation delay, no queueing and no retransmission. Separators between command words and operands are not counted; a command word of one character saves nothing, and a one-word command is accepted and saves the characters of that single word. Milliseconds are displayed truncated to three decimals; all arithmetic and every comparison use exact integers. This is an educational model, not historical compliance.</p></section>

<p>Timing unit: one millisecond divided by {{.Unit}}, the least common multiple of the terminal speeds above.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc96.txt">Official RFC 96</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
