package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 77 is Postel's report on the three Network Working Group meetings held
// at the Fall Joint Computer Conference in Houston, 16 to 18 November 1970.
// The meetings opened with a listing of topics of concern, the first of which
// reads:
//
//	1) A site or group should be designated as protocol testers.  As NCP's
//	   are implemented they should be subjected to comprehensive testing by
//	   an independent group.
//
// The report also notes that RAND and UCSB had tested their own NCP
// implementations the week before and that things worked well.
//
// This lab is the administrative tool that concern implies, not a protocol:
// it keeps a register of submitted test evidence and decides which entries
// count, by the one rule the meeting asked for. Evidence counts only when the
// reviewing group is a different group from the one that built the thing, and
// when the review is recorded as having passed.

// Evidence is one submitted test record: who built the implementation, who
// reviewed it, and whether the review passed.
type Evidence struct {
	Builder  string `json:"builder"`
	Reviewer string `json:"reviewer"`
	Passed   bool   `json:"passed"`
}

// Case is one named register entry.
type Case struct {
	Name string `json:"name"`
	Evidence
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// label bounds a group label so a register entry cannot carry an unbounded or
// untrimmed name.
func label(s string) bool { return strings.TrimSpace(s) == s && len(s) <= 100 }

// audit is the preserved exercise: supplied evidence counts only when the
// builder and reviewer labels are both present and distinct and the review
// passed.
func audit(e Evidence) (bool, error) {
	if e.Builder == "" || e.Reviewer == "" {
		return false, fmt.Errorf("missing identity")
	}
	if !label(e.Builder) || !label(e.Reviewer) {
		return false, fmt.Errorf("group label must be trimmed and at most 100 bytes")
	}
	return e.Builder != e.Reviewer && e.Passed, nil
}

type Result struct {
	Name     string `json:"name"`
	Builder  string `json:"builder"`
	Reviewer string `json:"reviewer"`
	Passed   bool   `json:"passed"`
	// Independent records whether the reviewer is a different group from the
	// builder. It is the half of the rule the labels alone decide.
	Independent bool   `json:"independent"`
	Accepted    bool   `json:"accepted"`
	Error       string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// Verdict explains an accepted or refused entry in words, for the report.
func (r Result) Verdict() string {
	switch {
	case !r.Independent:
		return "Not counted: the same group built and reviewed"
	case !r.Passed:
		return "Not counted: the review is not recorded as passing"
	default:
		return "Counted as independent test evidence"
	}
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
		row := Result{Name: c.Name, Builder: c.Builder, Reviewer: c.Reviewer, Passed: c.Passed}
		// A refused entry is reported in place rather than failing the run, so
		// the committed sample can show what the validation turns away.
		accepted, err := audit(c.Evidence)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Accepted = accepted
			row.Independent = c.Builder != c.Reviewer
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 77 &middot; Independent test evidence register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}</style>
<h1>RFC 77 &middot; Independent test evidence register</h1>
<p>RFC 77 is a meeting report, not a protocol. Postel wrote it up after three Network Working Group sessions at the Fall Joint Computer Conference in Houston on 16, 17 and 18 November 1970. The sessions opened with a list of topics of concern, and the first one asked that a site or group be designated as protocol testers, so that NCP implementations would be subjected to comprehensive testing by an independent group. The report also records that RAND and UCSB had just tested their own NCP implementations and that things worked well, which is exactly the case the concern is about.</p>
<p>So this lab is an administrative tool rather than an implementation of anything. It keeps a register of submitted test evidence and applies the one rule the meeting asked for: evidence counts only when the group that reviewed the work is a different group from the group that built it, and when the review is recorded as having passed. Both conditions must hold. An entry missing either group label is refused outright and shown as a rejection.</p>
<table>
<thead><tr><th scope="col">Register entry</th><th scope="col">Built by</th><th scope="col">Reviewed by</th><th scope="col">Independent</th><th scope="col">Review</th><th scope="col">Verdict</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.Builder}}</td><td>{{.Reviewer}}</td>{{if .Error}}<td colspan="3"><strong>Rejected:</strong> {{.Error}}</td>{{else}}<td>{{if .Independent}}yes{{else}}no{{end}}</td><td>{{if .Passed}}passed{{else}}not passed{{end}}</td><td>{{.Verdict}}</td>{{end}}</tr>
{{end}}</tbody>
</table>
<p>The register compares labels; it does not authenticate them, so nothing here proves that two differently named groups are actually independent of each other, and nothing stops a group from filing its own evidence under another name. No test suite is run: the passed flag is a claim the submitter makes. The rule is also all-or-nothing, with no notion of partial coverage, of which protocol version was tested, or of when the test happened. RFC 77 names no designated tester, defines no evidence format and sets no acceptance rule, so the register and its fields are this lab's invention, read out of the meeting's first topic of concern rather than specified by it.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
