package main

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"
)

type Document struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}
type Participant struct {
	Name      string   `json:"name"`
	Documents []string `json:"documents"`
}
type Dispatch struct {
	Participant string `json:"participant"`
	Document    string `json:"document"`
	Version     string `json:"version"`
	SentAt      string `json:"sent_at"`
}
type Scenario struct {
	Title        string        `json:"title"`
	MeetingAt    string        `json:"meeting_at"`
	AsOf         string        `json:"as_of"`
	LeadHours    int           `json:"lead_hours"`
	Documents    []Document    `json:"documents"`
	Participants []Participant `json:"participants"`
	Dispatches   []Dispatch    `json:"dispatches"`
}
type Row struct {
	Participant     string `json:"participant"`
	Document        string `json:"document"`
	RequiredVersion string `json:"required_version"`
	SentVersion     string `json:"sent_version,omitempty"`
	SentAt          string `json:"sent_at,omitempty"`
	Status          string `json:"status"`
}
type Counts struct {
	OnTime   int `json:"on_time"`
	Late     int `json:"late"`
	Missing  int `json:"missing"`
	Pending  int `json:"pending"`
	Outdated int `json:"outdated"`
}
type Report struct {
	Title     string `json:"title"`
	MeetingAt string `json:"meeting_at"`
	AsOf      string `json:"as_of"`
	Deadline  string `json:"deadline"`
	LeadHours int    `json:"lead_hours"`
	Rows      []Row  `json:"rows"`
	Counts    Counts `json:"counts"`
}
type pair struct{ participant, document string }

func label(v string) bool { return v != "" && strings.TrimSpace(v) == v && len(v) <= 100 }

var stamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func timestamp(v string) (time.Time, error) {
	if !stamp.MatchString(v) || strings.HasSuffix(v, "-00:00") {
		return time.Time{}, fmt.Errorf("timestamp needs a dated RFC3339 value with a known explicit offset")
	}
	t, e := time.Parse(time.RFC3339Nano, v)
	if e != nil || t.Year() < 1900 {
		return time.Time{}, fmt.Errorf("invalid timestamp or year before 1900")
	}
	t = t.UTC()
	if t.Year() < 1900 || t.Year() > 9999 {
		return time.Time{}, fmt.Errorf("UTC timestamp year outside 1900..9999")
	}
	return t, nil
}
func utc(t time.Time) string { return t.Format(time.RFC3339Nano) }
func plan(s Scenario) (Report, error) {
	r := Report{Title: s.Title, LeadHours: s.LeadHours, Rows: []Row{}}
	if !label(s.Title) || s.LeadHours < 1 || s.LeadHours > 8760 || len(s.Documents) < 1 || len(s.Documents) > 20 || len(s.Participants) < 1 || len(s.Participants) > 100 || len(s.Dispatches) > 2000 {
		return r, fmt.Errorf("invalid title, lead hours or collection bounds")
	}
	meeting, e := timestamp(s.MeetingAt)
	if e != nil {
		return r, e
	}
	asof, e := timestamp(s.AsOf)
	if e != nil {
		return r, e
	}
	deadline := meeting.Add(-time.Duration(s.LeadHours) * time.Hour)
	r.MeetingAt, r.AsOf, r.Deadline = utc(meeting), utc(asof), utc(deadline)
	docs := map[string]string{}
	for _, d := range s.Documents {
		if !label(d.ID) || !label(d.Version) || docs[d.ID] != "" {
			return r, fmt.Errorf("invalid or duplicate document")
		}
		docs[d.ID] = d.Version
	}
	required := map[pair]bool{}
	names := map[string]bool{}
	for _, p := range s.Participants {
		if !label(p.Name) || names[p.Name] || len(p.Documents) < 1 || len(p.Documents) > 20 {
			return r, fmt.Errorf("invalid or duplicate participant")
		}
		names[p.Name] = true
		for _, id := range p.Documents {
			k := pair{p.Name, id}
			if docs[id] == "" || required[k] {
				return r, fmt.Errorf("unknown or duplicate required document")
			}
			required[k] = true
		}
	}
	records := map[pair]Dispatch{}
	for _, d := range s.Dispatches {
		k := pair{d.Participant, d.Document}
		if !required[k] || !label(d.Version) {
			return r, fmt.Errorf("dispatch must reference a required participant/document pair and a version")
		}
		if _, ok := records[k]; ok {
			return r, fmt.Errorf("ambiguous duplicate dispatch: supply one record per requirement")
		}
		t, e := timestamp(d.SentAt)
		if e != nil {
			return r, e
		}
		if t.After(asof) {
			return r, fmt.Errorf("dispatch is after as_of")
		}
		d.SentAt = utc(t)
		records[k] = d
	}
	for _, p := range s.Participants {
		for _, id := range p.Documents {
			row := Row{Participant: p.Name, Document: id, RequiredVersion: docs[id]}
			d, ok := records[pair{p.Name, id}]
			if !ok {
				if asof.Before(deadline) {
					row.Status = "pending"
					r.Counts.Pending++
				} else {
					row.Status = "missing"
					r.Counts.Missing++
				}
			} else {
				row.SentAt, row.SentVersion = d.SentAt, d.Version
				t, _ := timestamp(d.SentAt)
				switch {
				case d.Version != docs[id]:
					row.Status = "outdated"
					r.Counts.Outdated++
				case t.After(deadline):
					row.Status = "late"
					r.Counts.Late++
				default:
					row.Status = "on time"
					r.Counts.OnTime++
				}
			}
			r.Rows = append(r.Rows, row)
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 43 · Workshop pre-read checker</title>
<style>body{font:18px system-ui;max-width:1200px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}</style>
<h1>RFC 43 · Workshop pre-read checker</h1>
<p>{{.Title}}</p>
<p>Meeting: {{.MeetingAt}} · Snapshot: {{.AsOf}} · Lead time: {{.LeadHours}} hours · Dispatch deadline: {{.Deadline}}</p>
<p>On time: {{.Counts.OnTime}} · Late: {{.Counts.Late}} · Missing: {{.Counts.Missing}} · Pending: {{.Counts.Pending}} · Outdated: {{.Counts.Outdated}}</p>
<table><thead><tr><th>Participant</th><th>Document / required revision</th><th>Recorded revision</th><th>Recorded dispatch UTC</th><th>Status</th></tr></thead><tbody>
{{range .Rows}}<tr><td>{{.Participant}}</td><td>{{.Document}} / {{.RequiredVersion}}</td><td>{{.SentVersion}}</td><td>{{.SentAt}}</td><td>{{.Status}}</td></tr>{{end}}</tbody></table>
<p>The deadline is inclusive. Missing means no recorded dispatch at or after the deadline; pending means no record before the deadline. Outdated takes priority over timeliness. A recorded dispatch proves neither delivery nor reading, attendance or approval.</p>
<p>RFC 43 is a meeting notice mentioning advance documents, programmable terminal I/O and interactive networking. This educational policy tool is inspired by that notice; exact hours, revision checks and snapshot semantics are modern teaching choices. It implements no LIL interpreter or historical protocol and sends no messages.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc43.txt">Official RFC 43</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/workshop43">Source, tests and instructions</a></p></html>
`))
