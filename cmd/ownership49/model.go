package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 49 is Meyer's write-up of two April 1970 telephone conversations with
// Steve Crocker about the host-host protocol. Item 7(e) states one point as a
// law rather than a proposal: NO PROCESS WHATSOEVER may request or accept
// connections or transmit or receive data over a socket having a user code not
// its own. This lab applies that law to caller-supplied labels: for each
// request it compares the actor against the socket's owner and allows the
// operation only when the two are identical.
//
// RFC 49 carves out two exceptions (an NCP process responsible for the
// transmission, and a privileged process closing or rejecting a connection
// between a foreign process and another local process). Neither is modelled
// here; the comparison stays a plain equality check.

// operations are the four acts RFC 49 item 7(e) places under the law.
var operations = map[string]string{
	"connect": "request a connection",
	"accept":  "accept a connection",
	"send":    "transmit data",
	"receive": "receive data",
}

type Request struct {
	Actor     string `json:"actor"`
	Owner     string `json:"owner"`
	Operation string `json:"operation"`
}

type Case struct {
	Name     string    `json:"name"`
	Requests []Request `json:"requests"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Request
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
	// Error carries a per-request validation failure. A rejected request is
	// reported rather than aborting the run, so a scenario can show one.
	Error string `json:"error,omitempty"`
}

type CaseReport struct {
	Name     string   `json:"name"`
	Results  []Result `json:"results"`
	Allowed  int      `json:"allowed"`
	Denied   int      `json:"denied"`
	Rejected int      `json:"rejected"`
}

type Report struct {
	Cases []CaseReport `json:"cases"`
}

// OperationText names the act under test for the report.
func (r Result) OperationText() string {
	if act, ok := operations[r.Operation]; ok {
		return act
	}
	return "not one of the four RFC 49 operations"
}

func check(r Request) (Result, error) {
	v := Result{Request: r}
	if r.Actor == "" || r.Owner == "" {
		return v, fmt.Errorf("actor and owner required")
	}
	if _, ok := operations[r.Operation]; !ok {
		return v, fmt.Errorf("unsupported operation")
	}
	v.Allowed = r.Actor == r.Owner
	v.Reason = "owner mismatch"
	if v.Allowed {
		v.Reason = "matching owner"
	}
	return v, nil
}

func plan(s Scenario) (Report, error) {
	r := Report{Cases: []CaseReport{}}
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return r, fmt.Errorf("expected 1..20 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] || len(c.Requests) < 1 || len(c.Requests) > 200 {
			return Report{}, fmt.Errorf("invalid/duplicate case name or request count")
		}
		names[c.Name] = true
		row := CaseReport{Name: c.Name, Results: []Result{}}
		for _, request := range c.Requests {
			v, err := check(request)
			switch {
			case err != nil:
				v.Reason, v.Error = "rejected before the ownership check", err.Error()
				row.Rejected++
			case v.Allowed:
				row.Allowed++
			default:
				row.Denied++
			}
			row.Results = append(row.Results, v)
		}
		r.Cases = append(r.Cases, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 49 &middot; Socket ownership check</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 49 &middot; Socket ownership check</h1>
<p>RFC 49 is Edwin Meyer's record of two telephone conversations with Steve Crocker in April 1970 about the host-host protocol: interrupts, socket identifiers, character sets, queueing of connection requests, and how a user should log in to a foreign host. Most of it is unsettled argument, but one point is put as a law. Reviewing a login scheme that would let a logger process borrow a user's own sockets, Meyer objects that a malicious process could tie up sockets 0 and 1 and talk to the logger in a real user's place, and concludes that <em>no process whatsoever may request or accept connections or transmit or receive data over a socket having a user code not its own</em>.</p>
<p>This lab applies that law literally. Each request names an actor, the user code owning the socket, and one of the four operations the law covers: <code>connect</code> (request a connection), <code>accept</code>, <code>send</code> (transmit data) and <code>receive</code>. The operation is allowed only when the actor and the owner are the same label. A request with a missing label, or an operation outside the four, is rejected before the ownership check rather than decided. RFC 49 excuses an NCP process responsible for the transmission, and a privileged process closing or rejecting someone else's connection; neither exception is modelled here, so both would be denied.</p>
{{range .Cases}}<article><h2>{{.Name}}</h2>
<p>{{len .Results}} requests &middot; Allowed: {{.Allowed}} &middot; Denied: {{.Denied}} &middot; Rejected: {{.Rejected}}</p>
<table>
<thead><tr><th scope="col">Actor</th><th scope="col">Socket owner</th><th scope="col">Operation</th><th scope="col">Verdict</th><th scope="col">Reason</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{if .Actor}}{{.Actor}}{{else}}&mdash;{{end}}</td><td>{{if .Owner}}{{.Owner}}{{else}}&mdash;{{end}}</td><td>{{if .Operation}}{{.Operation}}{{else}}&mdash;{{end}} <small>({{.OperationText}})</small></td><td>{{if .Error}}rejected{{else if .Allowed}}allowed{{else}}denied{{end}}</td><td>{{if .Error}}{{.Error}}{{else}}{{.Reason}}{{end}}</td></tr>
{{end}}</tbody>
</table>
</article>
{{end}}
<p>Actor and owner are labels supplied by whoever writes the scenario. Nothing here authenticates them, so a matching pair proves only that two strings are equal. The check is a policy illustration, not an authentication or authorization service, and not an implementation of a 1970 NCP.</p>
<p>Static saved Go output, not a live backend. Run the command line tool for custom input.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
