package main

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"
)

type Message struct {
	Name   string `json:"name"`
	SentAt string `json:"sent_at"`
}
type Scenario struct {
	Reference     string    `json:"reference"`
	MaxAgeSeconds *uint32   `json:"max_age_seconds"`
	Messages      []Message `json:"messages"`
}
type Result struct {
	Name       string `json:"name"`
	SentAt     string `json:"sent_at"`
	UTC        string `json:"utc,omitempty"`
	AgeSeconds *int64 `json:"age_seconds,omitempty"`
	Status     string `json:"status"`
	Issue      string `json:"issue,omitempty"`
}
type Report struct {
	ReferenceUTC  string   `json:"reference_utc"`
	MaxAgeSeconds uint32   `json:"max_age_seconds"`
	Results       []Result `json:"results"`
}

// A deliberately narrow dated timestamp format: second precision, known offset.
var timestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(Z|[+-](0[0-9]|1[0-9]|2[0-3]):[0-5][0-9])$`)

func parse(s string) (time.Time, error) {
	if !timestamp.MatchString(s) || strings.HasSuffix(s, "-00:00") {
		return time.Time{}, fmt.Errorf("require a dated 24-hour timestamp with Z or a known numeric offset")
	}
	t, e := time.Parse(time.RFC3339, s)
	if e != nil || t.Year() < 1 || t.Year() > 9998 {
		return time.Time{}, fmt.Errorf("invalid date/time or year outside 0001–9998")
	}
	return t, nil
}
func plan(s Scenario) (Report, error) {
	ref, e := parse(s.Reference)
	if e != nil {
		return Report{}, fmt.Errorf("reference: %w", e)
	}
	if s.MaxAgeSeconds == nil || *s.MaxAgeSeconds > 604800 {
		return Report{}, fmt.Errorf("explicit max_age_seconds must be 0..604800")
	}
	if len(s.Messages) == 0 || len(s.Messages) > 100 {
		return Report{}, fmt.Errorf("expected 1–100 messages")
	}
	r := Report{ReferenceUTC: ref.UTC().Format(time.RFC3339), MaxAgeSeconds: *s.MaxAgeSeconds, Results: []Result{}}
	seen := map[string]bool{}
	for _, m := range s.Messages {
		if m.Name == "" || m.Name != strings.TrimSpace(m.Name) || len(m.Name) > 100 || seen[m.Name] {
			return Report{}, fmt.Errorf("names must be unique trimmed 1–100 byte labels")
		}
		seen[m.Name] = true
		row := Result{Name: m.Name, SentAt: m.SentAt, Status: "invalid"}
		sent, e := parse(m.SentAt)
		if e != nil {
			row.Issue = e.Error()
		} else {
			row.UTC = sent.UTC().Format(time.RFC3339)
			// Second-precision Unix values avoid time.Duration saturation for old dates.
			age := ref.Unix() - sent.Unix()
			row.AgeSeconds = &age
			switch {
			case age < 0:
				row.Status = "future"
				row.Issue = "timestamp is later than the supplied reference"
			case age <= int64(*s.MaxAgeSeconds):
				row.Status = "within window"
			default:
				row.Status = "outside window"
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 41 · Message freshness</title>
<style>body{font:18px system-ui;max-width:1200px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}a{color:#075fa3}</style>
<h1>RFC 41 · Message freshness</h1>
<p>Reference: {{.ReferenceUTC}} · Maximum age: {{.MaxAgeSeconds}} seconds, inclusive.</p>
<p>Synthetic examples normalize dated timestamps to UTC. Missing or unknown offsets are flagged; no local timezone is guessed. Negative age identifies a future timestamp.</p>
<table><thead><tr><th>Message</th><th>Supplied timestamp</th><th>UTC</th><th>Age seconds</th><th>Status / issue</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.SentAt}}</td><td>{{.UTC}}</td><td>{{if .UTC}}{{.AgeSeconds}}{{else}}unknown{{end}}</td><td>{{.Status}}{{if .Issue}} / {{.Issue}}{{end}}</td></tr>{{end}}</tbody></table>
<p>The response window and modern timestamp syntax are exercise choices inspired by RFC 41's operational concern. The tool never sends, suppresses, or prioritizes real messages.</p>
<p>Timestamp freshness does not prove clock accuracy, delivery delay, authenticity, or whether a response is needed. No historical teletype format or standards compliance is implemented.</p>
<p>Static Go-generated report with no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc41.txt">Official RFC 41</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/freshness41">Source, tests and instructions</a></p></html>
`))
