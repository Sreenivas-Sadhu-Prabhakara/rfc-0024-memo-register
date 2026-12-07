package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Event struct {
	Action string `json:"action"`
	ID     string `json:"id,omitempty"`
	Peer   string `json:"peer,omitempty"`
}
type Trace struct {
	Name     string  `json:"name"`
	Capacity int     `json:"capacity"`
	Events   []Event `json:"events"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Request struct {
	ID       string `json:"id"`
	Peer     string `json:"peer"`
	Reported bool   `json:"reported"`
}
type Step struct {
	Number int `json:"number"`
	Event
	State    string    `json:"state"`
	Outcome  string    `json:"outcome"`
	Selected string    `json:"selected,omitempty"`
	Notice   string    `json:"notice,omitempty"`
	Rejected []string  `json:"auto_rejected,omitempty"`
	Queue    []Request `json:"queue"`
}
type Result struct {
	Name             string    `json:"name"`
	Capacity         int       `json:"capacity"`
	Steps            []Step    `json:"steps"`
	FinalState       string    `json:"final_state"`
	Accepted         string    `json:"accepted_request,omitempty"`
	ConnectedPeer    string    `json:"connected_peer,omitempty"`
	Pending          []Request `json:"pending"`
	AutoRejected     []string  `json:"auto_rejected"`
	ExplicitRejected []string  `json:"explicit_rejected"`
	Overflow         []string  `json:"overflow_discarded"`
}
type Report struct {
	Results []Result `json:"results"`
}

func label(v string) bool            { return v != "" && strings.TrimSpace(v) == v && len(v) <= 100 }
func snapshot(q []Request) []Request { return append([]Request{}, q...) }
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Traces) < 1 || len(s.Traces) > 20 {
		return r, fmt.Errorf("expected 1..20 traces")
	}
	names := map[string]bool{}
	for _, t := range s.Traces {
		if !label(t.Name) || names[t.Name] || t.Capacity < 1 || t.Capacity > 64 || len(t.Events) < 1 || len(t.Events) > 200 {
			return Report{}, fmt.Errorf("invalid/duplicate trace name, capacity or event count")
		}
		names[t.Name] = true
		row := Result{Name: t.Name, Capacity: t.Capacity, FinalState: "inactive", Steps: []Step{}, Pending: []Request{}, AutoRejected: []string{}, ExplicitRejected: []string{}, Overflow: []string{}}
		q := []Request{}
		ids := map[string]bool{}
		for i, e := range t.Events {
			if e.Action != "listen" && e.Action != "request" && e.Action != "status" && e.Action != "accept" && e.Action != "reject" {
				return Report{}, fmt.Errorf("unknown action at event %d", i+1)
			}
			if e.Action == "request" {
				if !label(e.ID) || !label(e.Peer) || ids[e.ID] {
					return Report{}, fmt.Errorf("request needs a unique ID and peer label")
				}
				ids[e.ID] = true
			} else if e.ID != "" || e.Peer != "" {
				return Report{}, fmt.Errorf("only request carries id and peer")
			}
			step := Step{Number: i + 1, Event: e}
			switch e.Action {
			case "listen":
				switch row.FinalState {
				case "inactive":
					row.FinalState = "open"
					step.Outcome = "listening"
				case "open":
					step.Outcome = "already listening"
				default:
					step.Outcome = "rejected: already connected"
				}
			case "request":
				switch {
				case row.FinalState != "open":
					step.Outcome = "auto-rejected: socket not open"
					step.Rejected = []string{e.ID}
					row.AutoRejected = append(row.AutoRejected, e.ID)
				case len(q) == t.Capacity:
					step.Outcome = "discarded: queue full"
					step.Notice = "simulated ERR: request queue full"
					row.Overflow = append(row.Overflow, e.ID)
				default:
					q = append(q, Request{ID: e.ID, Peer: e.Peer})
					step.Outcome = "queued"
				}
			case "status":
				step.Outcome = "no unreported request"
				for j := range q {
					if !q[j].Reported {
						q[j].Reported = true
						step.Selected = q[j].ID
						step.Outcome = "disclosed; request retained"
						break
					}
				}
			case "accept", "reject":
				switch {
				case row.FinalState != "open":
					step.Outcome = "rejected: socket not open"
				case len(q) == 0:
					step.Outcome = "no pending request"
				default:
					first := q[0]
					step.Selected = first.ID
					q = q[1:]
					if e.Action == "reject" {
						row.ExplicitRejected = append(row.ExplicitRejected, first.ID)
						step.Outcome = "request rejected"
					} else {
						row.Accepted = first.ID
						row.ConnectedPeer = first.Peer
						row.FinalState = "connected"
						step.Outcome = "request accepted"
						for _, pending := range q {
							step.Rejected = append(step.Rejected, pending.ID)
							row.AutoRejected = append(row.AutoRejected, pending.ID)
						}
						q = []Request{}
					}
				}
			}
			step.State = row.FinalState
			step.Queue = snapshot(q)
			row.Steps = append(row.Steps, step)
		}
		row.Pending = snapshot(q)
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 46 · Bounded request queues</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 46 · Bounded request queues</h1>
<p>A local educational model of incoming connection requests. Open means listening and unconnected. Status discloses the earliest unreported request but retains it until accept or reject. Reported requests still occupy capacity.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Capacity: {{.Capacity}} · Final: {{.FinalState}} · Accepted: {{.Accepted}} · Connected peer: {{.ConnectedPeer}}</p>
<p>Auto-rejected: {{range .AutoRejected}}{{.}}; {{end}} · Explicitly rejected: {{range .ExplicitRejected}}{{.}}; {{end}} · Overflow discarded: {{range .Overflow}}{{.}}; {{end}}</p>
<table><thead><tr><th>Step</th><th>Action / request / peer</th><th>Outcome / selected</th><th>State</th><th>Queue (reported?)</th><th>Auto-rejected / notice</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Number}}</td><td>{{.Action}} / {{.ID}} / {{.Peer}}</td><td>{{.Outcome}} / {{.Selected}}</td><td>{{.State}}</td><td>{{range .Queue}}{{.ID}} ({{.Reported}}); {{end}}</td><td>{{range .Rejected}}{{.}}; {{end}}{{.Notice}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>Overflow produces only a simulated ERR notice; auto-rejection produces no real CLS command. Local accept immediately marks connected by teaching choice. Request IDs, capacities, repeated-listen handling and trace order are supplied exercise conventions. No peers are contacted.</p>
<p>This request-only subset omits accept/reject/close notification events, asynchronous handshake, socket binary identifiers, data flow, RFNM, timers, UCC and NCP wire encoding. It is not historical standards compliance or a production admission controller.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc46.txt">Official RFC 46</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/queue46">Source, tests and instructions</a></p></html>
`))
