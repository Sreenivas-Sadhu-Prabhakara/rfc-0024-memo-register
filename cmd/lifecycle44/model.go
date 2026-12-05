package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Event struct {
	Action string `json:"action"`
	Bytes  uint32 `json:"bytes,omitempty"`
}
type Trace struct {
	Name   string  `json:"name"`
	Events []Event `json:"events"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Step struct {
	Number int `json:"number"`
	Event
	Before  string `json:"before"`
	After   string `json:"after"`
	Outcome string `json:"outcome"`
	Issue   string `json:"issue,omitempty"`
}
type Result struct {
	Name          string `json:"name"`
	Steps         []Step `json:"steps"`
	FinalState    string `json:"final_state"`
	SentBytes     uint64 `json:"simulated_sent_bytes"`
	RejectedBytes uint64 `json:"rejected_send_bytes"`
	Rejections    int    `json:"rejections"`
}
type Report struct {
	Results []Result `json:"results"`
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Traces) < 1 || len(s.Traces) > 20 {
		return r, fmt.Errorf("expected 1..20 traces")
	}
	names := map[string]bool{}
	for _, t := range s.Traces {
		if t.Name == "" || strings.TrimSpace(t.Name) != t.Name || len(t.Name) > 100 || names[t.Name] || len(t.Events) < 1 || len(t.Events) > 200 {
			return Report{}, fmt.Errorf("trace needs a unique trimmed 1..100-byte name and 1..200 events")
		}
		names[t.Name] = true
		row := Result{Name: t.Name, FinalState: "open", Steps: []Step{}}
		for i, e := range t.Events {
			if e.Action != "send" && e.Action != "block" && e.Action != "resume" && e.Action != "close" {
				return Report{}, fmt.Errorf("%s event %d: unknown action", t.Name, i+1)
			}
			if (e.Action == "send" && (e.Bytes < 1 || e.Bytes > 1048576)) || (e.Action != "send" && e.Bytes != 0) {
				return Report{}, fmt.Errorf("%s event %d: send requires 1..1048576 bytes; control events require zero", t.Name, i+1)
			}
			step := Step{Number: i + 1, Event: e, Before: row.FinalState, Outcome: "applied"}
			switch e.Action {
			case "send":
				if row.FinalState == "open" {
					step.Outcome = "sent"
					row.SentBytes += uint64(e.Bytes)
				} else {
					step.Outcome = "rejected"
					step.Issue = "send not allowed while " + row.FinalState
					row.RejectedBytes += uint64(e.Bytes)
				}
			case "close":
				if row.FinalState == "closed" {
					step.Outcome = "no-op"
				}
				row.FinalState = "closed"
			case "block", "resume":
				if row.FinalState == "closed" {
					step.Outcome = "rejected"
					step.Issue = "closed is terminal; create a new connection outside this model"
				} else {
					target := "blocked"
					if e.Action == "resume" {
						target = "open"
					}
					if row.FinalState == target {
						step.Outcome = "no-op"
					}
					row.FinalState = target
				}
			}
			if step.Outcome == "rejected" {
				row.Rejections++
			}
			step.After = row.FinalState
			row.Steps = append(row.Steps, step)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 44 · Block versus close</title>
<style>body{font:18px system-ui;max-width:1200px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 44 · Block versus close</h1>
<p>Educational local lifecycle inspector: every independent trace starts open. Block temporarily rejects sends; resume reopens a blocked connection; close is terminal. Rejected sends are neither buffered nor retried.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Final: {{.FinalState}} · Simulated sent bytes: {{.SentBytes}} · Rejected send bytes: {{.RejectedBytes}} · Rejected actions: {{.Rejections}}</p>
<table><thead><tr><th>Step</th><th>Action / bytes</th><th>Before</th><th>After</th><th>Outcome</th><th>Issue</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Number}}</td><td>{{.Action}} / {{.Bytes}}</td><td>{{.Before}}</td><td>{{.After}}</td><td>{{.Outcome}}</td><td>{{.Issue}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>RFC 44 proposes separate BLOCK and CLOSE commands. This model's resume action, terminal-close rule, idempotence, immediate local transitions and byte accounting are explicit teaching choices. It implements no historical wire commands, SUSPEND acknowledgment, peer synchronization, buffers, flow control, switching or reconnection.</p>
<p>“Sent” means the local simulated gate accepted a byte count; it proves no network transmission, receipt or application processing. Closing does not undo bytes previously accepted.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input. Historical proposals are not production recommendations or standards-compliance claims.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc44.txt">Official RFC 44</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/lifecycle44">Source, tests and instructions</a></p></html>
`))
