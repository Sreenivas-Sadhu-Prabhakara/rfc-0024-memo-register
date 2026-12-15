package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 48 section IV sketches the NCP as five component programs over a set of
// queues. The fourth of them is the Output Scheduler. Three classes of message
// are sent to the Imp, each waiting in its own queue:
//
//	(a) Host-to-Imp messages   HIQ  - Host to Imp Queue
//	(b) Control messages       OCCQ - Output Control Command Queue
//	(c) Regular messages       ORMQ - Output Regular Message Queue
//
// Postel and Crocker write that a priority should be imposed among these
// classes, in the order given above, and that the Output Scheduler selects the
// highest priority message and gives it to the Output Handler.
//
// This lab takes one finite batch of messages that are all already queued and
// reports the order the Output Scheduler would hand them to the Output
// Handler: strictly by class priority, and within a class by arrival order.

// classQueue lists the three message classes, highest priority first, with the
// RFC 48 queue each is held in. Iterating it fixes the dispatch order.
var classQueue = []struct{ class, queue string }{
	{"host", "HIQ"},
	{"control", "OCCQ"},
	{"regular", "ORMQ"},
}

type Message struct {
	ID    string `json:"id"`
	Class string `json:"class"`
}

// Case is one named batch of already-queued messages.
type Case struct {
	Name     string    `json:"name"`
	Messages []Message `json:"messages"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Dispatch is one message as the Output Scheduler emits it.
type Dispatch struct {
	Order int `json:"order"`
	Message
	Queue string `json:"queue"`
	// Arrival is the message's one-based position in the offered batch, so a
	// reader can see which messages the priority rule moved.
	Arrival int `json:"arrival"`
}

type Result struct {
	Name       string     `json:"name"`
	Offered    int        `json:"offered"`
	Host       int        `json:"host"`
	Control    int        `json:"control"`
	Regular    int        `json:"regular"`
	Reordered  int        `json:"reordered"`
	Dispatched []Dispatch `json:"dispatched"`
	Error      string     `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// schedule orders one batch by RFC 48 class priority, FIFO within a class.
func schedule(in []Message) ([]Dispatch, error) {
	if len(in) > 1000 {
		return nil, fmt.Errorf("maximum 1000 messages")
	}
	queues := map[string][]Dispatch{}
	for _, cq := range classQueue {
		queues[cq.class] = []Dispatch{}
	}
	seen := map[string]bool{}
	for i, m := range in {
		if m.ID == "" || seen[m.ID] {
			return nil, fmt.Errorf("empty or duplicate ID")
		}
		if _, ok := queues[m.Class]; !ok {
			return nil, fmt.Errorf("unknown class")
		}
		seen[m.ID] = true
		queues[m.Class] = append(queues[m.Class], Dispatch{Message: m, Arrival: i + 1})
	}
	out := []Dispatch{}
	for _, cq := range classQueue {
		for _, d := range queues[cq.class] {
			d.Order = len(out) + 1
			d.Queue = cq.queue
			out = append(out, d)
		}
	}
	return out, nil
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
		row := Result{Name: c.Name, Offered: len(c.Messages), Dispatched: []Dispatch{}}
		for _, m := range c.Messages {
			switch m.Class {
			case "host":
				row.Host++
			case "control":
				row.Control++
			case "regular":
				row.Regular++
			}
		}
		// A rejected batch is reported in place rather than failing the run, so
		// the sample input can show what the validation refuses.
		out, err := schedule(c.Messages)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Dispatched = out
			for _, d := range out {
				if d.Order != d.Arrival {
					row.Reordered++
				}
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 48 &middot; Output Scheduler class priority</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 48 &middot; Output Scheduler class priority</h1>
<p>RFC 48 sketches a Network Control Program built from five component programs. One of them, the Output Scheduler, drains three queues of messages bound for the Imp: <code>HIQ</code> holds Host-to-Imp messages, <code>OCCQ</code> holds control messages, and <code>ORMQ</code> holds regular messages. Postel and Crocker suggest a priority among the three classes, in that order, with the scheduler always handing the highest priority message to the Output Handler.</p>
<p>This lab takes a finite batch of messages that are all already queued and reports the order they would leave in: every host message first, then every control message, then the regular ones, and inside each class the order they arrived. The arrival column shows where each message sat in the offered batch, so the effect of the priority rule is visible.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Offered: {{.Offered}} &middot; Host: {{.Host}} &middot; Control: {{.Control}} &middot; Regular: {{.Regular}} &middot; Moved by priority: {{.Reordered}}</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{end}}
{{if .Dispatched}}<table>
<thead><tr><th scope="col">Dispatch order</th><th scope="col">Message</th><th scope="col">Class</th><th scope="col">Queue</th><th scope="col">Arrival position</th></tr></thead>
<tbody>
{{range .Dispatched}}<tr><td>{{.Order}}</td><td>{{.ID}}</td><td>{{.Class}}</td><td><code>{{.Queue}}</code></td><td>{{.Arrival}}{{if ne .Order .Arrival}} (moved){{end}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>Strict class priority is predictable, but with a continuous stream of host and control work it would starve the regular queue. This batch is finite and every message is ready at the start, so the model has no arrival clock, no flow control, no link assignment, no per-host fairness and no Imp wire format. It is an educational reading of a 1970 design note, not a protocol implementation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
