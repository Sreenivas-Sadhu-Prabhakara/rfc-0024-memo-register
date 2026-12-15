package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Trace struct {
	Name     string   `json:"name"`
	Commands []string `json:"commands"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Step struct {
	Index    int    `json:"step"`
	Command  string `json:"command"`
	Before   string `json:"state_before"`
	After    string `json:"state_after"`
	Accepted bool   `json:"accepted"`
	Verdict  string `json:"verdict"`
	Reason   string `json:"reason"`
}
type Result struct {
	Name           string `json:"name"`
	Ordering       string `json:"ordering"`
	Steps          []Step `json:"steps"`
	Conforms       bool   `json:"conforms"`
	FirstViolation *int   `json:"first_violation_step,omitempty"`
	Accepted       int    `json:"accepted_commands"`
	Rejected       int    `json:"rejected_commands"`
}
type Report struct {
	Results []Result `json:"results"`
}

const (
	closed    = "closed"
	requested = "requested"
	open      = "open"
)

var commands = []string{"RTS", "STR", "ALL", "CLS"}

func (r Result) FirstViolationText() string {
	if r.FirstViolation == nil {
		return "none"
	}
	return fmt.Sprint(*r.FirstViolation)
}

func known(command string) bool {
	for _, c := range commands {
		if c == command {
			return true
		}
	}
	return false
}

// walk applies one known command, returning the next state, the pending request
// half (RTS or STR awaiting its complement), whether it was accepted, and why.
func walk(state, pending, command string) (string, string, bool, string) {
	switch command {
	case "RTS", "STR":
		switch state {
		case closed:
			return requested, command, true, command + " requests a connection on a closed connection"
		case requested:
			if command != pending {
				return open, "", true, command + " completes the " + pending + " request; the connection is now open"
			}
			return state, pending, false, "duplicate " + command + " on a connection already requested by " + pending
		default:
			return state, pending, false, command + " on a connection that is already open"
		}
	case "ALL":
		if state == open {
			return state, pending, true, "ALL allocates on an open connection, as Protocol Document 1 requires"
		}
		return state, pending, false, "ALL on a " + state + " connection violates Protocol Document 1, which allows ALL only on an open connection (RFC 79)"
	}
	if state == closed {
		return state, pending, false, "CLS on a connection that was never requested"
	}
	return closed, "", true, "CLS closes the " + state + " connection"
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Traces) < 1 {
		return r, fmt.Errorf("expected at least one trace")
	}
	if len(s.Traces) > 20 {
		return r, fmt.Errorf("expected at most 20 traces, got %d", len(s.Traces))
	}
	for _, t := range s.Traces {
		if strings.TrimSpace(t.Name) == "" {
			return Report{}, fmt.Errorf("trace name must not be blank")
		}
		if len(t.Commands) < 1 {
			return Report{}, fmt.Errorf("trace %q has no commands", t.Name)
		}
		row := Result{Name: t.Name, Steps: []Step{}, Conforms: true}
		state, pending := closed, ""
		allSeen, allRejected, rfc66 := 0, 0, false
		for i, command := range t.Commands {
			if !known(command) {
				return Report{}, fmt.Errorf("trace %q step %d: unknown command %q, expected one of %s", t.Name, i+1, command, strings.Join(commands, ", "))
			}
			next, nextPending, accepted, reason := walk(state, pending, command)
			step := Step{Index: i + 1, Command: command, Before: state, After: next, Accepted: accepted, Verdict: "accepted", Reason: reason}
			if command == "ALL" {
				allSeen++
			}
			if accepted {
				row.Accepted++
			} else {
				step.Verdict = "rejected"
				row.Rejected++
				row.Conforms = false
				if row.FirstViolation == nil {
					index := step.Index
					row.FirstViolation = &index
				}
				if command == "ALL" {
					allRejected++
					if i > 0 && (t.Commands[i-1] == "RTS" || t.Commands[i-1] == "STR") {
						rfc66 = true
					}
				}
			}
			state, pending = next, nextPending
			row.Steps = append(row.Steps, step)
		}
		row.Ordering = "other"
		switch {
		case rfc66:
			row.Ordering = "RFC 66 ordering"
		case allSeen > 0 && allRejected == 0:
			row.Ordering = "Document 1 ordering"
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 79 · Allocate before open</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 79 · Allocate before open</h1>
<p>RFC 79 reports a conflict between two 1970 documents. The logger protocol of RFC 66 proposes that an ALL (allocate) command be sent <em>immediately following</em> an RTS or STR request for connection. Protocol Document 1 says an ALL command can be given only for a connection that is already <em>open</em>. The two cannot both be followed.</p>
<p>RFC 79 argues the logger protocol should change, not the NCP protocol: not having to handle an ALL before a connection is established is a simplifying restriction an NCP implementation may rely on, and the Multics NCP was built that way. This lab walks command traces through a small connection state machine — closed, requested, open — and marks each command accepted or rejected. An ALL on a connection that is not yet open is reported as a violation of Protocol Document 1 rather than quietly tolerated.</p>
<p>A connection request (RTS or STR) moves a closed connection to requested; its complement (STR after RTS, RTS after STR) opens it; CLS closes a requested or open connection. A rejected command does not change the state. Each trace is classified as <strong>RFC 66 ordering</strong> (the ALL arrives straight after the request, which is what RFC 79 flags), <strong>Document 1 ordering</strong> (every ALL is sent on an open connection), or <strong>other</strong>.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Ordering: {{.Ordering}} · Conforms: {{if .Conforms}}yes{{else}}no{{end}} · First violation step: {{.FirstViolationText}} · Accepted: {{.Accepted}} · Rejected: {{.Rejected}}</p>
<table><thead><tr><th>Step</th><th>Command</th><th>State before</th><th>State after</th><th>Verdict</th><th>Reason</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Index}}</td><td>{{.Command}}</td><td>{{.Before}}</td><td>{{.After}}</td><td>{{.Verdict}}</td><td>{{.Reason}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>Only the subset of the NCP that RFC 79 discusses is modelled: RTS, STR, ALL and CLS on a single connection. The full Protocol Document 1 state machine — socket and link numbers, host-host leader formats, INS/INR, ECO, RST, GVB/RET flow control, duplicate and error handling — is not implemented. Request-complement pairing and the three-state model are educational conventions, not historical compliance.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc79.txt">Official RFC 79</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
