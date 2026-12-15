package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Case struct {
	Name     string `json:"name"`
	Valid    bool   `json:"valid"`
	Capacity bool   `json:"capacity"`
	Accepted bool   `json:"accepted"`
	Attempt  int    `json:"attempt"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Decision struct {
	Kind  string
	Retry bool
}

func classify(valid, capacity, accepted bool) Decision {
	if !valid {
		return Decision{"protocol-error", false}
	}
	if !capacity {
		return Decision{"resource-overflow", true}
	}
	if !accepted {
		return Decision{"refused", false}
	}
	return Decision{"accepted", false}
}
func backoff(attempt int) (int, error) {
	if attempt < 0 || attempt > 6 {
		return 0, fmt.Errorf("retry budget exhausted")
	}
	return 1 << attempt, nil
}

type Result struct {
	Name     string `json:"name"`
	Valid    bool   `json:"valid"`
	Capacity bool   `json:"capacity"`
	Accepted bool   `json:"accepted"`
	Attempt  int    `json:"attempt"`
	Kind     string `json:"kind"`
	Retry    bool   `json:"retry"`
	Delay    *int   `json:"delay_units,omitempty"`
	Note     string `json:"note,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

// DelayText renders the retry delay cell: absent delays are not zeros.
func (r Result) DelayText() string {
	switch {
	case r.Delay != nil:
		return fmt.Sprint(*r.Delay)
	case r.Note != "":
		return r.Note
	}
	return "no retry"
}
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return r, fmt.Errorf("expected 1..20 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("invalid or duplicate case name")
		}
		names[c.Name] = true
		if c.Attempt < 0 || c.Attempt > 20 {
			return Report{}, fmt.Errorf("case %q: attempt must be 0..20", c.Name)
		}
		d := classify(c.Valid, c.Capacity, c.Accepted)
		row := Result{Name: c.Name, Valid: c.Valid, Capacity: c.Capacity, Accepted: c.Accepted, Attempt: c.Attempt, Kind: d.Kind, Retry: d.Retry}
		if d.Retry {
			delay, err := backoff(c.Attempt)
			if err != nil {
				row.Note = err.Error()
			} else {
				row.Delay = &delay
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 57 &middot; Overflow is not refusal</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 57 &middot; Overflow is not refusal</h1>
<p>In June 1970 Kraley and Newkirk set down the ideas they had left out of NWG/RFC 54. The first is that two unlike things were being reported the same way. A real error, such as an <code>RFC</code> naming two send sockets, can only come from a broken NCP and should never happen; RFC 54 answered it with <code>ERR</code>, and RFC 57 proposes widening <code>ERR</code> with an eight bit type field, enumerating types 0 through 9. An overflow is different: nobody did anything wrong, the receiving host simply had no room to build the tables and queues an <code>RFC</code> needs, and the cure is to ask again later. RFC 54 reported that overflow by returning <code>CLS</code>, the same answer as a refusal, so the initiating user &ldquo;is deluded into thinking that he was refused by the foreign process, when, in fact, this was not the case.&rdquo; The note proposes a separate <code>OVF</code> command carrying both socket numbers, handled like <code>CLS</code> but telling the user he has overtaxed the foreign host rather than been turned away. The note goes on to propose <code>RST</code> and <code>RSR</code> for restarting after a hard crash, and admits the network may still be carrying messages from before it.</p>
<p>This lab keeps those four answers apart. Each named case supplies three facts about one connection request &mdash; whether the request itself was well formed, whether the foreign host had resources, and whether the process accepted it &mdash; and the first that fails decides the outcome: <code>protocol-error</code>, <code>resource-overflow</code>, <code>refused</code> or <code>accepted</code>. Only <code>resource-overflow</code> is retryable, which is the whole point of RFC 57's distinction. For a retryable case the attempt number is spent against a bounded doubling budget of seven attempts (delay 1, 2, 4 &hellip; 64 units); past that the budget is exhausted and the caller must stop. The budget is a modern teaching addition, not part of the note.</p>
<table>
<thead><tr><th scope="col">Case</th><th scope="col">Well formed</th><th scope="col">Resources</th><th scope="col">Accepted</th><th scope="col">Outcome</th><th scope="col">Retryable</th><th scope="col">Attempt</th><th scope="col">Delay units</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{if .Valid}}yes{{else}}no{{end}}</td><td>{{if .Capacity}}yes{{else}}no{{end}}</td><td>{{if .Accepted}}yes{{else}}no{{end}}</td><td><code>{{.Kind}}</code></td><td>{{if .Retry}}yes{{else}}no{{end}}</td><td>{{.Attempt}}</td><td>{{.DelayText}}</td></tr>
{{end}}</tbody>
</table>
<p>The delay column reads &ldquo;no retry&rdquo; where the outcome is not retryable, since a protocol error or a refusal is not cured by waiting. Where a retryable case has spent more than six attempts it reads <code>retry budget exhausted</code> instead of a number: the lab will not invent an eighth delay.</p>
<p>Nothing here is on the wire. No <code>OVF</code>, <code>ERR</code>, <code>RST</code> or <code>RSR</code> message is encoded, no connection is opened and no retry is performed; a real retry would also need idempotency, jitter and an overall deadline. This is an educational model of one distinction the note argues for, not historical compliance or a production recommendation.</p>
<p>Static saved Go output, not a live backend. Run the CLI for your own cases.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
