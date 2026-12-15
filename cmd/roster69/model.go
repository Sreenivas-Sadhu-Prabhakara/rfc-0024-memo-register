package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 69 is a single administrative paragraph. A. K. Bhushan, writing from
// M.I.T. on 22 September 1970, asks every holder of a distribution list to
// delete his name and add Mr. Albert Vezza's in its place, and gives Vezza's
// address. Its header records that it updates RFC 52, the standing
// distribution list the change applies to.
//
// This lab performs that one edit on a named roster: delete one entry, add
// one entry. The remaining entries keep their positions, the caller's own
// slice is left untouched, and the edit is refused rather than guessed at when
// the name to delete is absent or listed twice, or the name to add is already
// on the list.

// Case is one named roster and the single delete-and-add edit to apply to it.
type Case struct {
	Name   string   `json:"name"`
	Roster []string `json:"roster"`
	Delete string   `json:"delete"`
	Add    string   `json:"add"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name    string   `json:"name"`
	Roster  []string `json:"roster"`
	Delete  string   `json:"delete"`
	Add     string   `json:"add"`
	Size    int      `json:"size"`
	Updated []string `json:"updated"`
	Error   string   `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// Row pairs one roster position before and after the edit, so the report can
// show that nothing but the replaced entry moved. A refused edit has no after
// column.
type Row struct {
	Position int
	Before   string
	After    string
	Changed  bool
}

func (r Result) Rows() []Row {
	rows := make([]Row, 0, len(r.Roster))
	for i, before := range r.Roster {
		row := Row{Position: i + 1, Before: before}
		if i < len(r.Updated) {
			row.After = r.Updated[i]
			row.Changed = row.After != before
		}
		rows = append(rows, row)
	}
	return rows
}

// replace carries out the RFC 69 request on one roster. It is the original
// lab's logic, unchanged: the result is a fresh slice, so the caller's roster
// is never written to, and an ambiguous or impossible edit is an error rather
// than a silent partial change.
func replace(roster []string, old, next string) ([]string, error) {
	if old == "" || next == "" || old == next {
		return nil, fmt.Errorf("invalid replacement")
	}
	out := append([]string{}, roster...)
	found := -1
	for i, v := range out {
		if v == next {
			return nil, fmt.Errorf("replacement already exists")
		}
		if v == old {
			if found >= 0 {
				return nil, fmt.Errorf("duplicate old entry")
			}
			found = i
		}
	}
	if found < 0 {
		return nil, fmt.Errorf("missing old entry")
	}
	out[found] = next
	return out, nil
}

// checkRoster bounds the list itself. Repeated entries are deliberately not
// rejected here: RFC 69 asks for one name to be deleted, and replace reports a
// roster that names it twice as an ambiguous edit.
func checkRoster(roster []string) error {
	if len(roster) < 1 || len(roster) > 200 {
		return fmt.Errorf("roster must hold between 1 and 200 entries, got %d", len(roster))
	}
	for i, name := range roster {
		if name == "" || strings.TrimSpace(name) != name || len(name) > 100 {
			return fmt.Errorf("roster entry %d is blank, untrimmed or over 100 bytes", i+1)
		}
	}
	return nil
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
		row := Result{Name: c.Name, Roster: c.Roster, Delete: c.Delete, Add: c.Add, Size: len(c.Roster), Updated: []string{}}
		if row.Roster == nil {
			row.Roster = []string{}
		}
		// A refused edit is reported in place rather than failing the run, so
		// the committed sample can show what the validation turns down.
		if err := checkRoster(c.Roster); err != nil {
			row.Error = err.Error()
		} else if updated, err := replace(c.Roster, c.Delete, c.Add); err != nil {
			row.Error = err.Error()
		} else {
			row.Updated = updated
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 69 &middot; Distribution list replacement</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}ins{background:#dcf2e1;text-decoration:none}del{color:#7a4a4a}</style>
<h1>RFC 69 &middot; Distribution list replacement</h1>
<p>RFC 69, <em>Distribution List Change for MIT</em>, is one paragraph. A. K. Bhushan wrote from M.I.T. on 22 September 1970 asking everyone who kept a distribution list to delete his name from it and add Mr. Albert Vezza's instead, and gave Vezza's address at Project MAC. Its header records that it <strong>updates RFC 52</strong>, the standing distribution list of eighteen recipients that Postel and Crocker had revised that July; this repository has a separate lab for RFC 52 at <code>cmd/dispatch52</code>. Nothing in the note changes a protocol. It changes who receives the mail, which in 1970 was how the network's working documents reached the people building it.</p>
<p>This lab performs that one edit. Each case supplies a roster, the entry to delete and the entry to add. Every other entry keeps its position, the replacement lands exactly where the deleted entry was, and the roster handed in is never written to. An edit the note's one-for-one wording cannot describe is refused instead of guessed at: a name that is not on the list, a name the list holds twice, a replacement already present, or a blank name on either side. The rosters below are fictional team identifiers, so no historical contact details appear here.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Entries: {{.Size}} &middot; Delete: <code>{{if .Delete}}{{.Delete}}{{else}}(blank){{end}}</code> &middot; Add: <code>{{if .Add}}{{.Add}}{{else}}(blank){{end}}</code> &middot; {{if .Error}}Refused{{else}}Applied{{end}}</p>
{{if .Error}}<p><strong>Refused:</strong> {{.Error}}</p>{{end}}
<table>
<thead><tr><th scope="col">Position</th><th scope="col">Before</th><th scope="col">After</th></tr></thead>
<tbody>
{{range .Rows}}<tr><td>{{.Position}}</td><td>{{if .Changed}}<del>{{.Before}}</del>{{else}}{{.Before}}{{end}}</td><td>{{if .After}}{{if .Changed}}<ins>{{.After}}</ins>{{else}}{{.After}}{{end}}{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody>
</table>
</article>
{{end}}
<p>Entries are compared as exact byte strings: there is no case folding, no nickname matching and no address normalisation, so <code>ops-east</code> and <code>Ops-East</code> are two different recipients. The lab edits a list and sends nothing; it has no mail transport, no acknowledgement that a holder applied the change, and no record of when a roster was last correct. It is an educational reading of a 1970 administrative note, not a contact-management system.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
