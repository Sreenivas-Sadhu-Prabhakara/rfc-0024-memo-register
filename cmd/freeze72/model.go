package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 72 is Bressler's note of 28 September 1970, written from M.I.T./Project
// MAC in answer to Crowther's RFC 67. It argues that the established protocol
// is not ideal but is agreed workable and already implemented - at Multics the
// programs were complete or in advanced debugging - so it proposes a
// moratorium of about six months on most changes.
//
// The note draws the line explicitly: do not make changes that only affect
// "the efficiency or ease of implementation". A major design problem should
// still be brought forward for consideration, "as could issues that represent
// extensions to the existing system". Changes to the details of the present
// system should not be made.
//
// This lab is the triage that line implies: given a proposed change's type and
// whether the moratorium is in effect, it reports whether the change is
// deferred until the network has been run and observed, or goes forward for
// human consideration.

// triage is the preserved exercise, unchanged from the pre-upgrade lab: it
// classifies one proposed change during or outside the moratorium.
func triage(kind string, frozen bool) (string, error) {
	switch kind {
	case "major-design":
		return "review-exception", nil
	case "extension":
		return "review-extension", nil
	case "efficiency", "ease":
		if frozen {
			return "defer", nil
		}
		return "review", nil
	default:
		return "", fmt.Errorf("unknown change type")
	}
}

// Case is one named proposed change put to the triage. Frozen says whether the
// moratorium is in effect; the model has no clock, so this is an input, never
// a date the program works out for itself.
type Case struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Frozen bool   `json:"frozen"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Frozen      bool   `json:"frozen"`
	Disposition string `json:"disposition,omitempty"`
	Error       string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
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
		row := Result{Name: c.Name, Kind: c.Kind, Frozen: c.Frozen}
		// A change type the note does not name is reported in place rather
		// than failing the run, so the sample input can show a rejection.
		if disposition, err := triage(c.Kind, c.Frozen); err != nil {
			row.Error = err.Error()
		} else {
			row.Disposition = disposition
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 72 &middot; Change triage during a protocol moratorium</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 72 &middot; Change triage during a protocol moratorium</h1>
<p>Robert Bressler wrote RFC 72 from M.I.T./Project MAC on 28 September 1970, answering Bill Crowther's RFC 67. His point was not that the host-host protocol was ideal, but that everyone had agreed it was workable and had begun building it: six months of hardware and software effort, and at Multics programs that were already complete or in advanced debugging. Reopening settled details would, he argued, retard that work by months, because the history of the protocol showed every raised idea being modified many times before it satisfied anyone.</p>
<p>So RFC 72 proposes a moratorium, for the next six months or however long it takes to get the system running and observe it. Specifically: make no changes that only affect the efficiency or ease of implementation. A major design problem, if one is uncovered, should still be brought forward for consideration, as could issues that represent extensions to the existing system. New ideas remain welcome, but offered for later implementation rather than immediate - Bressler suggests titling such documents &ldquo;Proposal for Post-Moratorium Changes to ...&rdquo;.</p>
<p>This lab is the triage that line implies. Each named proposed change carries a type and a flag saying whether the moratorium is in effect, and the lab reports what happens to it. A change whose type is <code>efficiency</code> or <code>ease</code> is deferred while the freeze holds and goes to ordinary review once it lifts. A <code>major-design</code> problem is the exception the note keeps open, and an <code>extension</code> is the other thing it still invites, so both go forward whether or not the freeze is on. Any other type is refused: RFC 72 names these and no more.</p>
<table>
<thead><tr><th scope="col">Proposed change</th><th scope="col">Change type</th><th scope="col">Moratorium in effect</th><th scope="col">Disposition</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td><code>{{.Kind}}</code></td><td>{{if .Frozen}}yes{{else}}no{{end}}</td><td>{{if .Error}}<strong>Rejected:</strong> {{.Error}}{{else}}<code>{{.Disposition}}</code>{{end}}</td></tr>
{{end}}</tbody>
</table>
<p>Review eligibility is not approval: a disposition of <code>review</code>, <code>review-exception</code> or <code>review-extension</code> only means the change goes to people, who may still say no. This is an administrative policy exercise, not a protocol. It has no clock - the moratorium's six months are an input flag, not a date the program works out - and no notion of who reviews, how long a freeze runs, or how a deferred change is picked up again. It is an educational reading of a 1970 memorandum, not historical compliance.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
