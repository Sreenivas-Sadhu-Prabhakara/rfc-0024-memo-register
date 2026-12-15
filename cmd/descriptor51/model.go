package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 51 proposes NIL, a Network Interchange Language spoken between a HOST
// and an abstract Network Machine. Section 1.2 subdivides NIL into four
// sublanguages, and section 1.2.4 then states the rule this lab checks:
//
//	Thus a complete "program descriptor" will contain four distinct sections:
//	        environment section
//	        data declaration section
//	        control section
//	        operation section
//
// The memo adds that the identification section is omitted "because it
// corresponds to the log in and socket grabbing part of the initialization
// procedure", so a descriptor carries exactly these four and no fifth.
//
// This lab checks a set of named descriptors for those four sections. A
// section counts as present only when it carries non-whitespace text. The
// check is on completeness of the prose, never on whether the text is valid
// NIL: nothing here parses beads, structures or the metalanguage.
type Descriptor struct {
	Name        string `json:"name"`
	Environment string `json:"environment"`
	Data        string `json:"data"`
	Control     string `json:"control"`
	Operations  string `json:"operations"`
}

type Scenario struct {
	Descriptors []Descriptor `json:"descriptors"`
}

type Result struct {
	Name     string   `json:"name"`
	Present  []string `json:"present_sections"`
	Missing  []string `json:"missing_sections"`
	Complete bool     `json:"complete"`
}

type Report struct {
	Results       []Result `json:"results"`
	Total         int      `json:"total"`
	CompleteCount int      `json:"complete_count"`
}

// classify splits a descriptor's sections into present and missing, in the
// order RFC 51 section 1.2.4 lists them.
func classify(d Descriptor) (present, missing []string) {
	present, missing = []string{}, []string{}
	for _, section := range []struct{ name, text string }{
		{"environment", d.Environment},
		{"data", d.Data},
		{"control", d.Control},
		{"operations", d.Operations},
	} {
		if strings.TrimSpace(section.text) == "" {
			missing = append(missing, section.name)
		} else {
			present = append(present, section.name)
		}
	}
	return present, missing
}

func plan(s Scenario) (Report, error) {
	report := Report{Results: []Result{}}
	if len(s.Descriptors) < 1 || len(s.Descriptors) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 descriptors")
	}
	seen := map[string]bool{}
	for _, d := range s.Descriptors {
		if d.Name == "" || strings.TrimSpace(d.Name) != d.Name || len(d.Name) > 100 || seen[d.Name] {
			return Report{}, fmt.Errorf("invalid or duplicate descriptor name")
		}
		seen[d.Name] = true
		present, missing := classify(d)
		row := Result{Name: d.Name, Present: present, Missing: missing, Complete: len(missing) == 0}
		if row.Complete {
			report.CompleteCount++
		}
		report.Results = append(report.Results, row)
	}
	report.Total = len(report.Results)
	return report, nil
}

func names(v []string) string {
	if len(v) == 0 {
		return "none"
	}
	return strings.Join(v, ", ")
}

func (r Result) PresentText() string { return names(r.Present) }
func (r Result) MissingText() string { return names(r.Missing) }
func (r Result) Verdict() string {
	if r.Complete {
		return "complete"
	}
	return "incomplete"
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 51 &middot; Program descriptor section check</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 51 &middot; Program descriptor section check</h1>
<p>M. Elie's May 1970 memo proposes NIL, a Network Interchange Language spoken between a HOST and an abstract Network Machine. Section 1.2 divides NIL into four sublanguages, and section 1.2.4 concludes that a complete <em>program descriptor</em> contains four distinct sections: <code>environment</code>, <code>data declaration</code>, <code>control</code> and <code>operation</code>. The memo omits a fifth, identification, section because it belongs to the log-in and socket-grabbing part of initialization.</p>
<p>This lab takes a set of named descriptors and reports which of those four sections each one actually carries. A section counts as present only when it holds text that is not blank or whitespace. Completeness of prose is all that is checked; nothing here parses NIL, beads or structures, so a present section is never judged correct.</p>
<p>{{.CompleteCount}} of {{.Total}} descriptors carry all four sections.</p>
<table>
<thead><tr><th scope="col">Descriptor</th><th scope="col">Sections present</th><th scope="col">Sections missing</th><th scope="col">Verdict</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.PresentText}}</td><td>{{.MissingText}}</td><td>{{.Verdict}}</td></tr>
{{end}}</tbody>
</table>
<p>A whitespace-only section is reported missing, because RFC 51 asks a descriptor to describe its context, not to reserve a heading for it. Equally, a descriptor reported complete has only cleared the section-count bar: the memo's own worked examples go on to define beads, parameter fields and VECTOR or PLEX structures that this lab never reads.</p>
<p>Educational model inspired by a historical document. It is not a NIL parser, interpreter or bead encoder, and it is not a standards-compliance or production protocol recommendation. Static saved Go output; there is no live backend.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
</html>
`))
