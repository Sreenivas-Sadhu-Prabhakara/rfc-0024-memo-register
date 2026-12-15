package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 75 is a one-page meeting notice. Crocker scheduled a Network Working
// Group meeting for 8:00 p.m. on Monday 16 November 1970 in room Astro VII of
// the Astroworld Hotel, alongside the FJCC in Houston, "to discuss several
// topics related to the practical use of the network", and listed four:
//
//	(a) accounting mechanisms
//	(b) documentation distribution
//	(c) person-to-person message sending and message storing
//	(d) access to systems by foreign users
//
// The notice adds that "Attendees are invited to raise other topics", so the
// four are a floor rather than a closed list.
//
// This lab audits a proposed agenda against that floor: for each named agenda
// it reports which of the four topics are covered, which are missing, and
// which further topics were raised. The short keys below are this lab's own
// handles for the four items; RFC 75 gives only the prose descriptions.
var agenda = []struct{ Label, Topic, Description string }{
	{"a", "accounting", "accounting mechanisms"},
	{"b", "documentation", "documentation distribution"},
	{"c", "messaging", "person-to-person message sending and message storing"},
	{"d", "access", "access to systems by foreign users"},
}

// Case is one named proposed agenda.
type Case struct {
	Name   string   `json:"name"`
	Topics []string `json:"topics"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Coverage is one of the four RFC 75 topics against a proposed agenda.
type Coverage struct {
	Label       string `json:"label"`
	Topic       string `json:"topic"`
	Description string `json:"description"`
	Covered     bool   `json:"covered"`
}

type Result struct {
	Name     string     `json:"name"`
	Topics   []string   `json:"topics"`
	Coverage []Coverage `json:"coverage"`
	Missing  []string   `json:"missing"`
	// Extra holds topics raised beyond the four, which RFC 75 invites.
	Extra []string `json:"extra"`
	Error string   `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// missing reports which of the four RFC 75 topics a proposed agenda omits,
// in the order the notice lists them. This is the lab's original logic.
func missing(topics []string) ([]string, error) {
	if len(topics) > 100 {
		return nil, fmt.Errorf("maximum 100 topics")
	}
	seen := map[string]bool{}
	for _, v := range topics {
		if v == "" || seen[v] {
			return nil, fmt.Errorf("empty or duplicate topic")
		}
		if len(v) > 100 {
			return nil, fmt.Errorf("topic longer than 100 bytes")
		}
		seen[v] = true
	}
	out := []string{}
	for _, item := range agenda {
		if !seen[item.Topic] {
			out = append(out, item.Topic)
		}
	}
	return out, nil
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed, overlong or duplicate name", i+1)
		}
		names[c.Name] = true
		topics := c.Topics
		if topics == nil {
			topics = []string{}
		}
		row := Result{Name: c.Name, Topics: topics, Coverage: []Coverage{}, Missing: []string{}, Extra: []string{}}
		// A rejected agenda is reported in place rather than failing the run, so
		// the committed sample can show what the validation refuses.
		gaps, err := missing(topics)
		if err != nil {
			row.Error = err.Error()
			r.Results = append(r.Results, row)
			continue
		}
		row.Missing = gaps
		required := map[string]bool{}
		for _, item := range agenda {
			required[item.Topic] = true
		}
		covered := map[string]bool{}
		for _, v := range topics {
			if required[v] {
				covered[v] = true
			} else {
				row.Extra = append(row.Extra, v)
			}
		}
		for _, item := range agenda {
			row.Coverage = append(row.Coverage, Coverage{item.Label, item.Topic, item.Description, covered[item.Topic]})
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 75 &middot; Agenda coverage for the November 1970 network meeting</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 75 &middot; Agenda coverage for the November 1970 network meeting</h1>
<p>RFC 75 is a one-page meeting notice, not a protocol. Taking advantage of the FJCC in Houston, Crocker scheduled a Network Working Group meeting for 8:00 p.m. on Monday 16 November 1970 in room Astro VII of the Astroworld Hotel, to discuss several topics related to the practical use of the network. He listed four: <code>(a)</code> accounting mechanisms, <code>(b)</code> documentation distribution, <code>(c)</code> person-to-person message sending and message storing, and <code>(d)</code> access to systems by foreign users. The notice then says attendees are invited to raise other topics, so those four are a floor rather than a closed list.</p>
<p>This lab audits a proposed agenda against that floor. For each named agenda it reports which of the four topics are covered, which are missing, and which further topics were raised. The short keys are this lab's own handles for the four items; the notice gives only the prose descriptions. An agenda the validation refuses is shown in place as a rejection.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Topics listed: {{if .Topics}}{{range $i, $t := .Topics}}{{if $i}}, {{end}}<code>{{$t}}</code>{{end}}{{else}}none{{end}}</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{else}}
<p>Missing: {{if .Missing}}{{range $i, $t := .Missing}}{{if $i}}, {{end}}<code>{{$t}}</code>{{end}}{{else}}none &mdash; all four topics are on the agenda{{end}} &middot; Raised beyond the four: {{if .Extra}}{{range $i, $t := .Extra}}{{if $i}}, {{end}}<code>{{$t}}</code>{{end}}{{else}}none{{end}}</p>
<table>
<thead><tr><th scope="col">RFC 75 item</th><th scope="col">Topic key</th><th scope="col">As the notice words it</th><th scope="col">On this agenda</th></tr></thead>
<tbody>
{{range .Coverage}}<tr><td>({{.Label}})</td><td><code>{{.Topic}}</code></td><td>{{.Description}}</td><td>{{if .Covered}}covered{{else}}missing{{end}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>This is an administrative checklist, not a protocol implementation: RFC 75 specifies no formats, no messages and no behaviour to implement. Matching is by exact topic key, so it cannot tell that two differently worded entries mean the same subject, and it does not judge whether a listed topic was actually discussed. Nothing here reads the clock: the meeting date and time are quoted from the notice and are not compared against any current time.</p>
<p>Static saved Go output, not a live backend. <a href="https://www.rfc-editor.org/rfc/rfc75.txt">Official RFC 75</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
