package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 106 circulates a blank questionnaire to the Technical Liaison contact at
// each HOST site, to inform an early TELNET specification. A committee member
// telephones each site to record the answers, a separate questionnaire is
// filled out for each HOST directly interfaced to an IMP, and the note states
// that the results will be tabulated and distributed as an RFC. This lab is
// that tabulator: it validates the returned forms and summarises them.
//
// The four structured questions modelled here are:
//
//	1 keyboard input handling: line at a time, character at a time, or both
//	  (an explanation is required on the form when both is chosen)
//	2 maximum buffer size for input of a physical line and for output, in
//	  characters
//	3 for CR, LF, NL and CR,LF: how the convention is implemented and what the
//	  system does, recorded per terminal type, with "not available" and
//	  "available but with no meaning" as explicit options
//	4 the special character or characters used to awaken a process during data
//	  entry
//
// Questions 5 to 10 are free prose and are not modelled.
const (
	modeLine = "line"
	modeChar = "character"
	modeBoth = "both"

	statusImplemented = "implemented"
	statusUnavailable = "unavailable" // the key is not available on the terminal
	statusMeaningless = "meaningless" // available, but has no meaning
	statusBlank       = ""            // left blank on the returned form

	maxSites     = 100
	maxHosts     = 20
	maxResponses = 100
	maxBuffer    = 65535 // characters; a stated bound, not a figure from RFC 106
	maxName      = 100
)

// keyNames are the question 3 keying conventions, in the order the form prints
// them.
var keyNames = [4]string{"CR", "LF", "NL", "CR,LF"}

type Invitation struct {
	Site  string   `json:"site"`
	Hosts []string `json:"hosts"`
}

// Keying holds one status per question 3 keying convention.
type Keying struct {
	CR   string `json:"cr"`
	LF   string `json:"lf"`
	NL   string `json:"nl"`
	CRLF string `json:"cr_lf"`
}

func (k Keying) statuses() [4]string { return [4]string{k.CR, k.LF, k.NL, k.CRLF} }

type Response struct {
	Site         string   `json:"site"`          // Installation on the form
	Host         string   `json:"host"`          // System; one form per HOST on an IMP
	PreparedBy   string   `json:"prepared_by"`   // Prepared By on the form
	Mode         string   `json:"mode"`          // question 1
	BothNote     string   `json:"both_note"`     // question 1, required when mode is both
	InputChars   int      `json:"input_chars"`   // question 2
	OutputChars  int      `json:"output_chars"`  // question 2
	TerminalType string   `json:"terminal_type"` // question 3
	Keying       Keying   `json:"keying"`        // question 3
	WakeUp       []string `json:"wake_up"`       // question 4
}

type Scenario struct {
	Invited   []Invitation `json:"invited"`
	Responses []Response   `json:"responses"`
}

// Finding is one returned form, judged for completeness.
type Finding struct {
	Site       string   `json:"site"`
	Host       string   `json:"host"`
	PreparedBy string   `json:"prepared_by"`
	Complete   bool     `json:"complete"`
	Missing    []string `json:"missing"`
}

func (f Finding) MissingText() string {
	if len(f.Missing) == 0 {
		return "complete"
	}
	return strings.Join(f.Missing, "; ")
}

type Modes struct {
	Line      int `json:"line_at_a_time"`
	Character int `json:"character_at_a_time"`
	Both      int `json:"both"`
}

type Buffers struct {
	Min    int `json:"min_chars"`
	Max    int `json:"max_chars"`
	Median int `json:"median_chars"`
}

type Keyed struct {
	Key         string `json:"key"`
	Implemented int    `json:"implemented"`
	Unavailable int    `json:"unavailable"`
	Meaningless int    `json:"meaningless"`
	NotAnswered int    `json:"not_answered"`
}

type WakeUp struct {
	Character string   `json:"character"`
	Sites     []string `json:"sites"`
}

func (w WakeUp) SitesText() string { return strings.Join(w.Sites, ", ") }

// Host names one invited HOST and the site that was asked about it.
type Host struct {
	Site string `json:"site"`
	Host string `json:"host"`
}

type Report struct {
	Invited      int       `json:"invited_hosts"`
	Responded    int       `json:"responses_received"`
	Incomplete   int       `json:"incomplete_responses"`
	Findings     []Finding `json:"findings"`
	Modes        Modes     `json:"question_1_modes"`
	Input        Buffers   `json:"question_2_input_buffer"`
	Output       Buffers   `json:"question_2_output_buffer"`
	Keying       []Keyed   `json:"question_3_keying"`
	WakeUps      []WakeUp  `json:"question_4_wake_up_characters"`
	NotResponded []Host    `json:"hosts_not_responded"`
}

func checkName(what, name string) error {
	if name == "" || strings.TrimSpace(name) != name || len(name) > maxName {
		return fmt.Errorf("%s name %q must be non-blank, untrimmed-free and at most %d bytes", what, name, maxName)
	}
	return nil
}

// median is the lower of the two middle values for an even count, which keeps
// the statistic an exact character count rather than a half character.
func newBuffers(v []int) Buffers {
	sorted := append([]int(nil), v...)
	sort.Ints(sorted)
	return Buffers{Min: sorted[0], Max: sorted[len(sorted)-1], Median: sorted[(len(sorted)-1)/2]}
}

type hostKey struct{ site, host string }

func plan(s Scenario) (Report, error) {
	r := Report{Findings: []Finding{}, Keying: []Keyed{}, WakeUps: []WakeUp{}, NotResponded: []Host{}}
	if len(s.Invited) == 0 {
		return r, fmt.Errorf("no invited sites: the questionnaire goes to the Technical Liaison contact at each HOST site")
	}
	if len(s.Invited) > maxSites {
		return r, fmt.Errorf("expected at most %d invited sites, got %d", maxSites, len(s.Invited))
	}
	invited := map[string]map[string]bool{}
	var order []hostKey
	for _, inv := range s.Invited {
		if err := checkName("site", inv.Site); err != nil {
			return r, err
		}
		if invited[inv.Site] != nil {
			return r, fmt.Errorf("site %q is invited twice", inv.Site)
		}
		if len(inv.Hosts) == 0 || len(inv.Hosts) > maxHosts {
			return r, fmt.Errorf("site %q must list 1..%d HOSTs: one questionnaire is filled out for each HOST directly interfaced to an IMP", inv.Site, maxHosts)
		}
		hosts := map[string]bool{}
		for _, h := range inv.Hosts {
			if err := checkName("HOST", h); err != nil {
				return r, err
			}
			if hosts[h] {
				return r, fmt.Errorf("site %q lists HOST %q twice", inv.Site, h)
			}
			hosts[h] = true
			order = append(order, hostKey{inv.Site, h})
		}
		invited[inv.Site] = hosts
	}
	r.Invited = len(order)

	if len(s.Responses) == 0 {
		return r, fmt.Errorf("no responses received: there is nothing to tabulate")
	}
	if len(s.Responses) > maxResponses {
		return r, fmt.Errorf("expected at most %d responses, got %d", maxResponses, len(s.Responses))
	}

	seen := map[hostKey]bool{}
	var ins, outs []int
	counts := [4]Keyed{}
	for i := range counts {
		counts[i].Key = keyNames[i]
	}
	wake := map[string]map[string]bool{}

	for _, resp := range s.Responses {
		if err := checkName("installation", resp.Site); err != nil {
			return r, err
		}
		if err := checkName("HOST", resp.Host); err != nil {
			return r, err
		}
		if err := checkName("preparer", resp.PreparedBy); err != nil {
			return r, err
		}
		hosts, ok := invited[resp.Site]
		if !ok {
			return r, fmt.Errorf("response for HOST %q names installation %q, which was not invited", resp.Host, resp.Site)
		}
		if !hosts[resp.Host] {
			return r, fmt.Errorf("installation %q was not invited to answer for HOST %q", resp.Site, resp.Host)
		}
		key := hostKey{resp.Site, resp.Host}
		if seen[key] {
			return r, fmt.Errorf("two responses describe HOST %q at %q; one questionnaire is filled out per HOST", resp.Host, resp.Site)
		}
		seen[key] = true

		switch resp.Mode {
		case modeLine:
			r.Modes.Line++
		case modeChar:
			r.Modes.Character++
		case modeBoth:
			r.Modes.Both++
		default:
			return r, fmt.Errorf("HOST %q: question 1 answer %q is not %q, %q or %q", resp.Host, resp.Mode, modeLine, modeChar, modeBoth)
		}

		// Ordered so a form with two bad sizes always reports input first.
		for _, b := range []struct {
			what string
			size int
		}{{"input", resp.InputChars}, {"output", resp.OutputChars}} {
			what, size := b.what, b.size
			if size <= 0 {
				return r, fmt.Errorf("HOST %q: question 2 %s buffer size %d must be a positive character count", resp.Host, what, size)
			}
			if size > maxBuffer {
				return r, fmt.Errorf("HOST %q: question 2 %s buffer size %d exceeds the %d character bound this lab accepts", resp.Host, what, size, maxBuffer)
			}
		}
		ins = append(ins, resp.InputChars)
		outs = append(outs, resp.OutputChars)

		finding := Finding{Site: resp.Site, Host: resp.Host, PreparedBy: resp.PreparedBy, Missing: []string{}}
		if resp.Mode == modeBoth && strings.TrimSpace(resp.BothNote) == "" {
			finding.Missing = append(finding.Missing, "question 1 explanation for a both answer")
		}
		if strings.TrimSpace(resp.TerminalType) == "" {
			finding.Missing = append(finding.Missing, "question 3 terminal type")
		}
		for i, status := range resp.Keying.statuses() {
			switch status {
			case statusImplemented:
				counts[i].Implemented++
			case statusUnavailable:
				counts[i].Unavailable++
			case statusMeaningless:
				counts[i].Meaningless++
			case statusBlank:
				counts[i].NotAnswered++
				finding.Missing = append(finding.Missing, "question 3 "+keyNames[i])
			default:
				return r, fmt.Errorf("HOST %q: question 3 %s status %q is not %q, %q, %q or blank", resp.Host, keyNames[i], status, statusImplemented, statusUnavailable, statusMeaningless)
			}
		}
		if len(resp.WakeUp) == 0 {
			finding.Missing = append(finding.Missing, "question 4 wake-up characters")
		}
		for _, c := range resp.WakeUp {
			if err := checkName("wake-up character", c); err != nil {
				return r, err
			}
			if wake[c] == nil {
				wake[c] = map[string]bool{}
			}
			wake[c][resp.Site] = true
		}
		finding.Complete = len(finding.Missing) == 0
		if !finding.Complete {
			r.Incomplete++
		}
		r.Findings = append(r.Findings, finding)
	}

	r.Responded = len(r.Findings)
	r.Input = newBuffers(ins)
	r.Output = newBuffers(outs)
	r.Keying = counts[:]
	for c, sites := range wake {
		row := WakeUp{Character: c, Sites: []string{}}
		for site := range sites {
			row.Sites = append(row.Sites, site)
		}
		sort.Strings(row.Sites)
		r.WakeUps = append(r.WakeUps, row)
	}
	sort.Slice(r.WakeUps, func(i, j int) bool { return r.WakeUps[i].Character < r.WakeUps[j].Character })
	for _, k := range order {
		if !seen[k] {
			r.NotResponded = append(r.NotResponded, Host{Site: k.site, Host: k.host})
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 106 &middot; Network HOST questionnaire tabulator</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin-bottom:2rem}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}p.warn{background:#fff3cd;border:1px solid #d9b84c;padding:.8rem}</style>
<h1>RFC 106 &middot; Network HOST questionnaire tabulator</h1>
<p>On 3 March 1971 T.C. O&rsquo;Sullivan of RDS circulated this questionnaire, for the USER/SERVER SITE PROTOCOL Committee, to the Technical Liaison contact at every HOST site. The answers were to inform early versions of TELNET and a full TELNET protocol specification. A committee member would telephone each site to record the answers, and a separate form was to be filled out for each HOST directly interfaced to an IMP. The note says the results will be tabulated and distributed as an RFC; this page is that tabulation.</p>
<p>Four of the ten questions carry structured answers: how keyboard input is handled (a line at a time, a character at a time, or both), the maximum input and output buffer sizes in characters, what each of the keying conventions CR, LF, NL and CR,LF does, and which characters awaken a process during data entry. The tabulator checks each returned form for missing answers, then summarises the answers across forms and lists the invited HOSTs that have not replied, since chasing non-responders is the real work of a survey.</p>
<p class="warn"><strong>The answers below are illustrative, not historical.</strong> RFC 106 contains the blank questionnaire only; it carries no site's replies. The site and system names are the era's, but every answer here was invented for this lab and is not a record of what any installation reported.</p>

<h2>Returned forms</h2>
<p>{{.Responded}} of {{.Invited}} invited HOSTs returned a form; {{.Incomplete}} of those are incomplete. A &ldquo;both&rdquo; answer to question 1 with no explanation counts as incomplete, as the form asks for one.</p>
<table>
<thead><tr><th scope="col">Installation</th><th scope="col">HOST</th><th scope="col">Prepared by</th><th scope="col">Complete</th><th scope="col">Missing answers</th></tr></thead>
<tbody>
{{range .Findings}}<tr><td>{{.Site}}</td><td>{{.Host}}</td><td>{{.PreparedBy}}</td><td>{{if .Complete}}yes{{else}}no{{end}}</td><td>{{.MissingText}}</td></tr>
{{end}}</tbody>
</table>

<h2>Question 1 &middot; keyboard input handling</h2>
<table>
<thead><tr><th scope="col">Answer</th><th scope="col">Systems</th></tr></thead>
<tbody>
<tr><td>Line at a time</td><td>{{.Modes.Line}}</td></tr>
<tr><td>Character at a time</td><td>{{.Modes.Character}}</td></tr>
<tr><td>Both</td><td>{{.Modes.Both}}</td></tr>
</tbody>
</table>

<h2>Question 2 &middot; maximum buffer sizes</h2>
<p>Characters per physical line of keyboard input, and per unit of output to a terminal, printer or screen. All figures are integers. For an even number of responses the median reported is the lower of the two middle values, so it stays an exact character count that some system actually reported.</p>
<table>
<thead><tr><th scope="col">Direction</th><th scope="col">Minimum</th><th scope="col">Median</th><th scope="col">Maximum</th></tr></thead>
<tbody>
<tr><td>Input</td><td>{{.Input.Min}}</td><td>{{.Input.Median}}</td><td>{{.Input.Max}}</td></tr>
<tr><td>Output</td><td>{{.Output.Min}}</td><td>{{.Output.Median}}</td><td>{{.Output.Max}}</td></tr>
</tbody>
</table>

<h2>Question 3 &middot; keying conventions</h2>
<p>Counted per returned form, for the terminal type that form names. &ldquo;Unavailable&rdquo; is the form's <em>key not available</em>; &ldquo;meaningless&rdquo; is its <em>available but has no meaning</em>.</p>
<table>
<thead><tr><th scope="col">Key strokes</th><th scope="col">Implemented</th><th scope="col">Unavailable</th><th scope="col">Meaningless</th><th scope="col">Not answered</th></tr></thead>
<tbody>
{{range .Keying}}<tr><td><code>{{.Key}}</code></td><td>{{.Implemented}}</td><td>{{.Unavailable}}</td><td>{{.Meaningless}}</td><td>{{.NotAnswered}}</td></tr>
{{end}}</tbody>
</table>

<h2>Question 4 &middot; characters that awaken a process</h2>
<table>
<thead><tr><th scope="col">Character</th><th scope="col">Reported by</th></tr></thead>
<tbody>
{{range .WakeUps}}<tr><td><code>{{.Character}}</code></td><td>{{.SitesText}}</td></tr>
{{end}}</tbody>
</table>

<h2>Invited HOSTs still to answer</h2>
{{if .NotResponded}}<table>
<thead><tr><th scope="col">Installation</th><th scope="col">HOST</th></tr></thead>
<tbody>
{{range .NotResponded}}<tr><td>{{.Site}}</td><td>{{.Host}}</td></tr>
{{end}}</tbody>
</table>{{else}}<p>Every invited HOST has returned a form.</p>{{end}}

<p>Completeness here is structural: the tabulator can see that an answer is missing, but it cannot tell whether an answer that is present is true. Questions 5 to 10 of the form are free prose and are not modelled. This is an educational reconstruction of an administrative tabulation, not a protocol implementation and not a production recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc106.txt">Official RFC 106</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
