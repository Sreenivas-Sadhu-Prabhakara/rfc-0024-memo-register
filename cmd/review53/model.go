package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Case struct {
	Name      string `json:"name"`
	Now       int    `json:"now"`
	Deadline  int    `json:"deadline"`
	Criticism bool   `json:"criticism"`
	Accepted  bool   `json:"accepted"`
	Approved  bool   `json:"approved"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Result struct {
	Case
	Outcome string `json:"outcome,omitempty"`
	Error   string `json:"error,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

func decide(now, deadline int, criticism, accepted, approved bool) (string, error) {
	if deadline < 0 || now < 0 {
		return "", fmt.Errorf("invalid time: now and deadline must not be negative")
	}
	if now <= deadline {
		return "review", nil
	}
	if criticism {
		return "stopped", nil
	}
	if !accepted {
		return "undecided", nil
	}
	if !approved {
		return "awaiting-authority", nil
	}
	return "publish", nil
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Cases) < 1 || len(s.Cases) > 50 {
		return Report{}, fmt.Errorf("expected 1..50 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case names must be unique, trimmed and 1..100 bytes")
		}
		names[c.Name] = true
		row := Result{Case: c}
		outcome, err := decide(c.Now, c.Deadline, c.Criticism, c.Accepted, c.Approved)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Outcome = outcome
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 53 &middot; Official protocol review gate</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 53 &middot; Official protocol review gate</h1>
<p>RFC 53 records the rules Larry Roberts, Barry Wessler, Cordell Green, Jon Postel and Steve Crocker agreed in June 1970 for establishing and modifying the official Host-Host protocol. A change is distributed as an RFC, networkers respond with approval or criticism, and every proposal carries a cutoff date. After the cutoff one of two situations prevails: either the network community has substantially accepted the proposal, or substantial criticism has been generated, in which case the process stops and nothing changes. An accepted proposal goes to the ARPA office, where Barry Wessler or his successor approves or disapproves the whole of it, and only then is the new official protocol sent out.</p>
<p>This lab turns that sequence into a decision function. Each case supplies a clock reading, the cutoff, and three reviewer-supplied facts, and the lab reports which stage of RFC 53 the proposal is in:</p>
<ul>
<li><code>review</code> &mdash; the clock has not passed the cutoff, so comment is still open (item 3).</li>
<li><code>stopped</code> &mdash; substantial criticism was generated, so the process stops and the official protocol is unchanged (item 4).</li>
<li><code>undecided</code> &mdash; the cutoff passed without substantial acceptance, so neither branch of item 4 has been reached.</li>
<li><code>awaiting-authority</code> &mdash; accepted by the community and forwarded, but the ARPA office has not approved it (item 5).</li>
<li><code>publish</code> &mdash; approved, so the new protocol is sent out (item 6).</li>
</ul>
<p>At the exact cutoff review remains open: the document says &ldquo;after the cutoff date&rdquo;, so equality is still inside the comment window.</p>
<table>
<thead><tr><th scope="col">Case</th><th scope="col">Clock</th><th scope="col">Cutoff</th><th scope="col">Substantial criticism</th><th scope="col">Substantially accepted</th><th scope="col">ARPA approved</th><th scope="col">Outcome</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.Now}}</td><td>{{.Deadline}}</td><td>{{if .Criticism}}yes{{else}}no{{end}}</td><td>{{if .Accepted}}yes{{else}}no{{end}}</td><td>{{if .Approved}}yes{{else}}no{{end}}</td><td>{{if .Error}}<strong>rejected:</strong> {{.Error}}{{else}}<code>{{.Outcome}}</code>{{end}}</td></tr>
{{end}}</tbody>
</table>
<p>Acceptance and criticism are booleans supplied by a reviewer; the lab cannot measure community consensus, count responses or weigh them. The clock and the cutoff are plain integers in the same unspecified unit, with no timezone or calendar interpretation. A negative reading is rejected rather than guessed at. This is an educational model of a governance process described in a historical document, not standards compliance and not a production change-management recommendation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc53.txt">Official RFC 53</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
