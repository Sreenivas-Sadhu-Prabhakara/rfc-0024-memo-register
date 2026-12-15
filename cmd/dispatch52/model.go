package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

type Case struct {
	Name       string   `json:"name"`
	Roster     []string `json:"roster"`
	Deliveries []string `json:"deliveries"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Result struct {
	Name       string   `json:"name"`
	Roster     []string `json:"roster"`
	Deliveries []string `json:"deliveries"`
	Expected   int      `json:"expected"`
	Recorded   int      `json:"recorded"`
	Findings   []string `json:"findings"`
	Reconciled bool     `json:"reconciled"`
}
type Report struct {
	Results []Result `json:"results"`
}

// audit is the preserved exercise: reconcile an expected roster against the
// identifiers actually recorded as delivered.
func audit(expected, actual []string) ([]string, error) {
	want := map[string]bool{}
	for _, id := range expected {
		if id == "" || want[id] {
			return nil, fmt.Errorf("invalid roster")
		}
		want[id] = true
	}
	counts := map[string]int{}
	for _, id := range actual {
		counts[id]++
	}
	out := []string{}
	for id := range want {
		if counts[id] != 1 {
			out = append(out, fmt.Sprintf("%s: expected 1, got %d", id, counts[id]))
		}
	}
	for id := range counts {
		if !want[id] {
			out = append(out, id+": unexpected")
		}
	}
	sort.Strings(out)
	return out, nil
}

func label(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= 100
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return r, fmt.Errorf("expected 1..20 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if !label(c.Name) || names[c.Name] {
			return Report{}, fmt.Errorf("blank, padded, oversized or duplicate case name")
		}
		names[c.Name] = true
		if len(c.Roster) < 1 || len(c.Roster) > 200 || len(c.Deliveries) > 1000 {
			return Report{}, fmt.Errorf("case %q: expected 1..200 roster entries and at most 1000 deliveries", c.Name)
		}
		for _, id := range append(append([]string{}, c.Roster...), c.Deliveries...) {
			if !label(id) {
				return Report{}, fmt.Errorf("case %q: blank, padded or oversized recipient identifier", c.Name)
			}
		}
		findings, err := audit(c.Roster, c.Deliveries)
		if err != nil {
			return Report{}, fmt.Errorf("case %q: %w", c.Name, err)
		}
		r.Results = append(r.Results, Result{
			Name: c.Name, Roster: c.Roster, Deliveries: c.Deliveries,
			Expected: len(c.Roster), Recorded: len(c.Deliveries),
			Findings: findings, Reconciled: len(findings) == 0,
		})
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 52 &middot; Distribution list reconciliation</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 52 &middot; Distribution list reconciliation</h1>
<p>RFC 52, revised 1 July 1970, is a list of people. Postel and Crocker name eighteen recipients and state the rule in one line: <q>One copy only will be sent from the author's site to:</q> each of them. The rest of the note is their most current addresses, with a request to correct them as necessary. One authoritative list, one copy each, kept current by its readers.</p>
<p>This lab takes that rule literally and checks it. Each case supplies a roster of recipients who should each receive exactly one copy, plus the identifiers a delivery log actually recorded. The audit reports every recipient whose recorded count is not one, and every identifier delivered to that was never on the roster. A roster with a blank or repeated entry is rejected rather than audited, because <q>one copy only</q> has no meaning for a list that names someone twice.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Roster: {{.Expected}} recipients &middot; Deliveries recorded: {{.Recorded}} &middot; {{if .Reconciled}}reconciled exactly{{else}}{{len .Findings}} finding(s){{end}}</p>
<table><thead><tr><th scope="col">Roster</th><th scope="col">Delivery log</th></tr></thead>
<tbody><tr><td>{{range .Roster}}<code>{{.}}</code> {{end}}</td><td>{{range .Deliveries}}<code>{{.}}</code> {{else}}&mdash;{{end}}</td></tr></tbody></table>
{{if .Findings}}<table><thead><tr><th scope="col">Finding</th></tr></thead>
<tbody>{{range .Findings}}<tr><td>{{.}}</td></tr>{{end}}</tbody></table>{{else}}<p>Every roster recipient appears exactly once and nothing extra was delivered.</p>{{end}}
</article>{{end}}
<p>An offline reconciliation can find missing, duplicated and unexpected records; it cannot prove that a copy was received, and it sends nothing. Recipients are fictional team identifiers, not the historical names and contact details in the document. Educational model inspired by a historical note, not standards compliance or a production protocol recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
