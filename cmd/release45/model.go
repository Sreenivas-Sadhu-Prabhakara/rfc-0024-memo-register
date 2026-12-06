package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

type Claim struct {
	Source string `json:"source"`
	Date   string `json:"date"`
}
type Milestone struct {
	ID     string  `json:"id"`
	Claims []Claim `json:"claims"`
}
type Dependency struct {
	Before  string `json:"before"`
	After   string `json:"after"`
	MinDays int    `json:"min_days"`
}
type Scenario struct {
	Milestones   []Milestone  `json:"milestones"`
	Dependencies []Dependency `json:"dependencies"`
}
type Finding struct {
	ID           string   `json:"id"`
	Claims       []Claim  `json:"claims"`
	Dates        []string `json:"distinct_dates"`
	Status       string   `json:"status"`
	SelectedDate string   `json:"selected_date,omitempty"`
}
type Check struct {
	Dependency
	GapDays *int64 `json:"gap_days,omitempty"`
	Status  string `json:"status"`
}
type Report struct {
	Milestones []Finding `json:"milestones"`
	Checks     []Check   `json:"checks"`
}
type edge struct{ before, after string }

func label(v string) bool { return v != "" && strings.TrimSpace(v) == v && len(v) <= 100 }
func day(v string) (int64, error) {
	if len(v) != 10 {
		return 0, fmt.Errorf("date must be YYYY-MM-DD")
	}
	t, e := time.Parse("2006-01-02", v)
	if e != nil || t.Year() < 1900 || t.Format("2006-01-02") != v {
		return 0, fmt.Errorf("invalid date or year outside 1900..9999")
	}
	// Unix-day subtraction avoids time.Duration saturation for distant years.
	return t.Unix() / 86400, nil
}
func plan(s Scenario) (Report, error) {
	r := Report{Milestones: []Finding{}, Checks: []Check{}}
	if len(s.Milestones) < 1 || len(s.Milestones) > 20 || len(s.Dependencies) > 100 {
		return r, fmt.Errorf("expected 1..20 milestones and 0..100 dependency checks")
	}
	found := map[string]Finding{}
	for _, m := range s.Milestones {
		if !label(m.ID) || len(m.Claims) < 1 || len(m.Claims) > 20 {
			return Report{}, fmt.Errorf("milestone needs a trimmed ID and 1..20 claims")
		}
		if _, ok := found[m.ID]; ok {
			return Report{}, fmt.Errorf("duplicate milestone ID")
		}
		sources := map[string]bool{}
		dates := map[string]bool{}
		f := Finding{ID: m.ID, Claims: append([]Claim{}, m.Claims...), Dates: []string{}, Status: "consistent"}
		for _, c := range m.Claims {
			if !label(c.Source) || sources[c.Source] {
				return Report{}, fmt.Errorf("claim sources must be unique trimmed labels within a milestone")
			}
			if _, e := day(c.Date); e != nil {
				return Report{}, e
			}
			sources[c.Source] = true
			dates[c.Date] = true
		}
		for d := range dates {
			f.Dates = append(f.Dates, d)
		}
		sort.Strings(f.Dates)
		if len(f.Dates) == 1 {
			f.SelectedDate = f.Dates[0]
		} else {
			f.Status = "conflicting"
		}
		found[m.ID] = f
		r.Milestones = append(r.Milestones, f)
	}
	edges := map[edge]bool{}
	for _, d := range s.Dependencies {
		a, oka := found[d.Before]
		b, okb := found[d.After]
		k := edge{d.Before, d.After}
		if !oka || !okb || d.Before == d.After || d.MinDays < 0 || d.MinDays > 365 || edges[k] {
			return Report{}, fmt.Errorf("dependency needs distinct known endpoints, a unique directed pair and min_days 0..365")
		}
		edges[k] = true
		check := Check{Dependency: d, Status: "unresolved"}
		if a.Status == "consistent" && b.Status == "consistent" {
			before, _ := day(a.SelectedDate)
			after, _ := day(b.SelectedDate)
			gap := after - before
			check.GapDays = &gap
			check.Status = "meets policy"
			if gap < int64(d.MinDays) {
				check.Status = "too soon"
			}
		}
		r.Checks = append(r.Checks, check)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 45 · Release-plan date claims</title>
<style>body{font:18px system-ui;max-width:1200px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}</style>
<h1>RFC 45 · Release-plan date claims</h1>
<p>Preserve evidence before scheduling: supplied date claims are grouped by milestone. Differing dates are flagged without selecting a winner. Dependency checks remain unresolved when either endpoint conflicts.</p>
<h2>Milestone claims</h2>
<table><thead><tr><th>Milestone</th><th>Supplied claims</th><th>Distinct dates</th><th>Status</th><th>Unambiguous date</th></tr></thead><tbody>
{{range .Milestones}}<tr><td>{{.ID}}</td><td>{{range .Claims}}{{.Source}}: {{.Date}}; {{end}}</td><td>{{range .Dates}}{{.}}; {{end}}</td><td>{{.Status}}</td><td>{{.SelectedDate}}</td></tr>{{end}}</tbody></table>
<h2>Pairwise policy checks</h2>
<table><thead><tr><th>Before</th><th>After</th><th>Minimum days</th><th>Actual gap days</th><th>Status</th></tr></thead><tbody>
{{range .Checks}}<tr><td>{{.Before}}</td><td>{{.After}}</td><td>{{.MinDays}}</td><td>{{if .GapDays}}{{.GapDays}}{{else}}unresolved{{end}}</td><td>{{.Status}}</td></tr>{{end}}</tbody></table>
<p>The first two sample milestones use date references from RFC 45; grouping April 28 and April 29 under one milestone is an explicit teaching hypothesis requiring human interpretation. The other milestones are fictional modern API rollout examples. No correction to the RFC is asserted.</p>
<p>“Consistent” means supplied claims agree, not that they are true or complete. “Meets policy” applies only to the displayed pairwise minimum gap, not release approval. Dates have day precision; no timezone, time of day, business calendar, graph scheduling or automated text extraction is modeled.</p>
<p>RFC 45 is an administrative announcement, not an implementable protocol. This is a modern educational audit tool. Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc45.txt">Official RFC 45</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/release45">Source, tests and instructions</a></p></html>
`))
