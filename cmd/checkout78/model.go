package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

type Defect struct {
	Summary   string `json:"summary"`
	Component string `json:"component"`
	Category  string `json:"category"`
}
type Exercise struct {
	SiteA    string   `json:"site_a"`
	SiteB    string   `json:"site_b"`
	Document string   `json:"document"`
	Outcome  string   `json:"outcome"`
	Defects  []Defect `json:"defects"`
}
type Scenario struct {
	Exercises []Exercise `json:"exercises"`
}
type Result struct {
	Pair         string   `json:"pair"`
	Document     string   `json:"document"`
	Outcome      string   `json:"outcome"`
	Defects      []Defect `json:"defects"`
	NCPDefects   uint32   `json:"ncp_defects"`
	NSPDefects   uint32   `json:"nsp_defects"`
	OtherDefects uint32   `json:"other_defects"`
	NCPConformed bool     `json:"ncp_conformed"`
}
type Count struct {
	Label string `json:"label"`
	Count uint32 `json:"count"`
}
type Report struct {
	Results        []Result `json:"results"`
	Sites          []string `json:"sites"`
	ValidatedPairs []string `json:"validated_pairs"`
	UntestedPairs  []string `json:"untested_pairs"`
	ByComponent    []Count  `json:"defects_by_component"`
	ByCategory     []Count  `json:"defects_by_category"`
	TotalDefects   uint32   `json:"total_defects"`
	ConformingNCPs uint32   `json:"ncp_conforming_exercises"`
}

func label(s string) bool { return s != "" && strings.TrimSpace(s) == s && len(s) <= 100 }

// Unordered: a checkout of A with B is the same pair as B with A.
func pairName(a, b string) string {
	if b < a {
		a, b = b, a
	}
	return a + " / " + b
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}, Sites: []string{}, ValidatedPairs: []string{}, UntestedPairs: []string{}, ByComponent: []Count{}, ByCategory: []Count{}}
	if len(s.Exercises) < 1 || len(s.Exercises) > 20 {
		return r, fmt.Errorf("expected 1..20 exercises")
	}
	sites, seen, validated := map[string]bool{}, map[string]bool{}, map[string]bool{}
	byComponent, byCategory := map[string]uint32{}, map[string]uint32{}
	for _, e := range s.Exercises {
		if !label(e.SiteA) || !label(e.SiteB) {
			return Report{}, fmt.Errorf("site name must be non-blank, untrimmed-free and at most 100 bytes")
		}
		if e.SiteA == e.SiteB {
			return Report{}, fmt.Errorf("exercise names site %q on both ends", e.SiteA)
		}
		if !label(e.Document) {
			return Report{}, fmt.Errorf("protocol document must be non-blank, untrimmed-free and at most 100 bytes")
		}
		if len(e.Defects) > 20 {
			return Report{}, fmt.Errorf("expected at most 20 defects per exercise")
		}
		pair := pairName(e.SiteA, e.SiteB)
		key := pair + "\x00" + e.Document
		if seen[key] {
			return Report{}, fmt.Errorf("duplicate exercise for %s against %s", pair, e.Document)
		}
		seen[key] = true
		sites[e.SiteA], sites[e.SiteB], validated[pair] = true, true, true
		row := Result{Pair: pair, Document: e.Document, Outcome: e.Outcome, Defects: []Defect{}}
		for _, d := range e.Defects {
			if !label(d.Summary) || !label(d.Category) {
				return Report{}, fmt.Errorf("defect summary and category must be non-blank, untrimmed-free and at most 100 bytes")
			}
			switch d.Component {
			case "ncp":
				row.NCPDefects++
			case "nsp":
				row.NSPDefects++
			case "other":
				row.OtherDefects++
			default:
				return Report{}, fmt.Errorf("defect component %q is not ncp, nsp or other", d.Component)
			}
			byComponent[d.Component]++
			byCategory[d.Category]++
			r.TotalDefects++
			row.Defects = append(row.Defects, d)
		}
		row.NCPConformed = row.NCPDefects == 0
		if row.NCPConformed {
			r.ConformingNCPs++
		}
		r.Results = append(r.Results, row)
	}
	for site := range sites {
		r.Sites = append(r.Sites, site)
	}
	sort.Strings(r.Sites)
	for i, a := range r.Sites {
		for _, b := range r.Sites[i+1:] {
			pair := pairName(a, b)
			if validated[pair] {
				r.ValidatedPairs = append(r.ValidatedPairs, pair)
			} else {
				r.UntestedPairs = append(r.UntestedPairs, pair)
			}
		}
	}
	for _, component := range []string{"ncp", "nsp", "other"} {
		r.ByComponent = append(r.ByComponent, Count{component, byComponent[component]})
	}
	for category := range byCategory {
		r.ByCategory = append(r.ByCategory, Count{category, byCategory[category]})
	}
	sort.Slice(r.ByCategory, func(i, j int) bool { return r.ByCategory[i].Label < r.ByCategory[j].Label })
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 78 · Cross-site NCP checkout register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 78 · Cross-site NCP checkout register</h1>
<p>In RFC 78, Harslem, Heafner and White reported that UCSB and RAND had driven each other's consoles to check their Network Control Programs against the Document #1 protocol. Both NCPs responded as specified. The few problems found were not in an NCP at all: they were in RAND's Network Services Program, the layer that joins its video graphics consoles to the NCP, and they concerned data format conversion and how status information was displayed to a person. Both sites offered to help other sites verify their NCPs, and planned further exercises in data reconfiguration and file transmission.</p>
<p>This page keeps that distinction on the record. It is a checkout register: who validated with whom, against which protocol document, what the outcome was, and every defect filed against the component it belongs to, so an NSP fault is never charged to an NCP. It also shows which named sites have never been paired, which is the gap RFC 78's offer was meant to close. It is an administrative register, not a protocol implementation: nothing here speaks NCP, opens a connection or inspects a real host.</p>
<p>Sites named: {{len .Sites}} · Exercises: {{len .Results}} · NCP conformed in: {{.ConformingNCPs}} · Validated pairs: {{len .ValidatedPairs}} · Untested pairs: {{len .UntestedPairs}} · Defects recorded: {{.TotalDefects}}</p>
{{range .Results}}<article><h2>{{.Pair}}</h2>
<p>Validated against: {{.Document}} · NCP verdict: {{if .NCPConformed}}conformed, no NCP defect recorded{{else}}did not conform, {{.NCPDefects}} NCP defect(s) recorded{{end}}</p>
<p>Reported outcome: {{if .Outcome}}{{.Outcome}}{{else}}not recorded{{end}}</p>
<p>Defects by component — NCP: {{.NCPDefects}} · NSP: {{.NSPDefects}} · other: {{.OtherDefects}}</p>
{{if .Defects}}<table><thead><tr><th>Defect</th><th>Component</th><th>Category</th></tr></thead><tbody>
{{range .Defects}}<tr><td>{{.Summary}}</td><td>{{.Component}}</td><td>{{.Category}}</td></tr>{{end}}</tbody></table>{{else}}<p>No defects recorded for this exercise.</p>{{end}}</article>{{end}}
<h2>Pair coverage</h2>
<table><thead><tr><th>Site pair</th><th>State</th></tr></thead><tbody>
{{range .ValidatedPairs}}<tr><td>{{.}}</td><td>validated</td></tr>{{end}}
{{range .UntestedPairs}}<tr><td>{{.}}</td><td>untested</td></tr>{{end}}</tbody></table>
<p>An untested row means only that this input records no exercise between those two sites. It is not a claim that either NCP is faulty.</p>
<h2>Defects by component</h2>
<table><thead><tr><th>Component</th><th>Defects</th></tr></thead><tbody>
{{range .ByComponent}}<tr><td>{{.Label}}</td><td>{{.Count}}</td></tr>{{end}}</tbody></table>
<h2>Defects by category</h2>
{{if .ByCategory}}<table><thead><tr><th>Category</th><th>Defects</th></tr></thead><tbody>
{{range .ByCategory}}<tr><td>{{.Label}}</td><td>{{.Count}}</td></tr>{{end}}</tbody></table>{{else}}<p>No defects recorded.</p>{{end}}
<p>Component and category labels are supplied by whoever files the record. Nothing is authenticated, no test is executed and no host is contacted; the register trusts its input and only arranges it. Pair names are unordered, so an exercise entered as A with B aggregates identically to B with A.</p>
<p>RFC 78 is a one-page status note from 1970. This register is an educational model of the bookkeeping such checkouts need, not historical compliance with Document #1, a reconstruction of what UCSB and RAND actually logged, or a production conformance-test suite.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc78.txt">Official RFC 78</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
