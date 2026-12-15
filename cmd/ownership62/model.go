package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 62 revises Walden's interprocess communication study and distinguishes
// passing a port number from passing the port itself. Of the latter it says:
// "It is crucial that, once a process transfers a port to some other process,
// the first process no longer use the port." The note suggests a protected
// object system of capabilities as one mechanism that would enforce the rule,
// with only one capability for a port existing in the system at a time.
//
// This lab models that single-holder rule. The generation counter below is a
// modern educational stand-in for the capability: an attempt that names the
// wrong actor, or a generation the port has already left behind, is refused
// and changes nothing.

// Port is the symbolic port, held by exactly one process at a time.
type Port struct {
	Owner      string
	Generation uint64
}

// refusal names the guard that stops a handoff, or "" when it may proceed.
// Guard order matches the original single expression.
func (p *Port) refusal(actor, next string, g uint64) string {
	switch {
	case actor == "":
		return "the attempt names no acting process"
	case next == "":
		return "the attempt names no receiving process"
	case actor != p.Owner:
		return fmt.Sprintf("%q does not hold the port, %q does", actor, p.Owner)
	case g != p.Generation:
		return fmt.Sprintf("generation %d is stale, the port stands at generation %d", g, p.Generation)
	case g == ^uint64(0):
		return "the generation counter is exhausted and cannot advance"
	}
	return ""
}

// handoff is the preserved exercise: transfer the port only when the acting
// process still holds it at the generation it names.
func (p *Port) handoff(actor, next string, g uint64) error {
	if why := p.refusal(actor, next, g); why != "" {
		return fmt.Errorf("stale or unauthorized handoff: %s", why)
	}
	p.Owner = next
	p.Generation++
	return nil
}

// Handoff is one attempted transfer of a port.
type Handoff struct {
	Actor      string `json:"actor"`
	Next       string `json:"next"`
	Generation uint64 `json:"generation"`
}

// Case is one port and the ordered attempts made against it.
type Case struct {
	Name       string    `json:"name"`
	Owner      string    `json:"owner"`
	Generation uint64    `json:"generation"`
	Handoffs   []Handoff `json:"handoffs"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Step struct {
	Attempt         int    `json:"attempt"`
	Actor           string `json:"actor"`
	Next            string `json:"next"`
	Generation      uint64 `json:"generation"`
	Accepted        bool   `json:"accepted"`
	Reason          string `json:"reason"`
	OwnerAfter      string `json:"owner_after"`
	GenerationAfter uint64 `json:"generation_after"`
}

type Result struct {
	Name              string `json:"name"`
	InitialOwner      string `json:"initial_owner"`
	InitialGeneration uint64 `json:"initial_generation"`
	Steps             []Step `json:"steps"`
	Accepted          int    `json:"accepted"`
	Refused           int    `json:"refused"`
	FinalOwner        string `json:"final_owner"`
	FinalGeneration   uint64 `json:"final_generation"`
	Error             string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// validate checks one case's own fields. A blank actor or receiver is left
// alone: the handoff rule refuses those itself, and that refusal is the point.
func validate(c Case) error {
	switch {
	case c.Owner == "":
		return fmt.Errorf("a port must start out held by some process, but the owner is blank")
	case len(c.Owner) > 100:
		return fmt.Errorf("the owning process name is %d bytes, over the 100 byte limit", len(c.Owner))
	case len(c.Handoffs) < 1:
		return fmt.Errorf("a case needs at least one handoff attempt")
	case len(c.Handoffs) > 50:
		return fmt.Errorf("a case may make at most 50 handoff attempts, got %d", len(c.Handoffs))
	}
	for i, h := range c.Handoffs {
		if len(h.Actor) > 100 || len(h.Next) > 100 {
			return fmt.Errorf("handoff attempt %d names a process longer than 100 bytes", i+1)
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
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true
		row := Result{
			Name:              c.Name,
			InitialOwner:      c.Owner,
			InitialGeneration: c.Generation,
			Steps:             []Step{},
			FinalOwner:        c.Owner,
			FinalGeneration:   c.Generation,
		}
		if err := validate(c); err != nil {
			row.Error = err.Error()
			r.Results = append(r.Results, row)
			continue
		}
		p := Port{c.Owner, c.Generation}
		for j, h := range c.Handoffs {
			step := Step{Attempt: j + 1, Actor: h.Actor, Next: h.Next, Generation: h.Generation}
			if err := p.handoff(h.Actor, h.Next, h.Generation); err != nil {
				step.Reason = err.Error()
				row.Refused++
			} else {
				step.Accepted = true
				step.Reason = fmt.Sprintf("%q held the port at generation %d, so it passes to %q", h.Actor, h.Generation, h.Next)
				row.Accepted++
			}
			step.OwnerAfter, step.GenerationAfter = p.Owner, p.Generation
			row.Steps = append(row.Steps, step)
		}
		row.FinalOwner, row.FinalGeneration = p.Owner, p.Generation
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 62 &middot; Port ownership handoff and the stale holder</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 62 &middot; Port ownership handoff and the stale holder</h1>
<p>RFC 62, D. C. Walden's <em>A System for Interprocess Communication in a Resource Sharing Computer Network</em>, is dated 3 August 1970 and its own header says it supersedes NWG/RFC 61. It is the revised version of that earlier note, so this repository's RFC 61 lab, <code>cmd/rendezvous61</code>, models the document RFC 62 replaced; the two are the same study at two stages.</p>
<p>Walden builds resource sharing out of processes that talk through <em>ports</em>: a process does a SEND from one port and a RECEIVE into another, and a connection exists when a SEND port and a RECEIVE port have been matched up. The note is careful to separate two things that look alike. Passing a port <em>number</em> only tells another process which port to name. Passing the <em>port</em> moves the right to use it. Of that move RFC 62 says it is crucial that, once a process transfers a port to some other process, the first process no longer use the port. Walden's worked example is a teletype: the scanner-process keeps the SEND port while the RECEIVE port travels from the logger-process to the executive-process, and the numbers were safe to reuse only as long as they reached one copy of the executive at a time. He notes that a protected object system of capabilities, with only one capability for a port in existence at any moment, is one mechanism that would enforce the rule, and that without such a mechanism a port moves implicitly whenever processes merely use it at disjoint times.</p>
<p>This lab computes that single-holder rule. A port starts out held by a named process at a generation number, and each case makes an ordered series of handoff attempts against it. An attempt is accepted only when the acting process is the current holder and names the generation the port actually stands at; on acceptance the port moves and the generation advances by one. Anything else &mdash; a process that has already given the port away, a generation the port has left behind, a missing actor or receiver &mdash; is refused and changes nothing, which is how a stale holder is caught. The generation counter is a modern educational stand-in for Walden's capability, not something RFC 62 specifies.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>
{{else}}<p>Held at the start by {{.InitialOwner}} at generation {{.InitialGeneration}} &middot; Attempts accepted: {{.Accepted}} &middot; Refused: {{.Refused}} &middot; Held at the end by {{.FinalOwner}} at generation {{.FinalGeneration}}</p>
<table><thead><tr><th scope="col">Attempt</th><th scope="col">Acting process</th><th scope="col">Receiving process</th><th scope="col">Generation named</th><th scope="col">Accepted</th><th scope="col">Port after</th><th scope="col">Why</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Attempt}}</td><td>{{if .Actor}}{{.Actor}}{{else}}&mdash;{{end}}</td><td>{{if .Next}}{{.Next}}{{else}}&mdash;{{end}}</td><td>{{.Generation}}</td><td>{{if .Accepted}}yes{{else}}no{{end}}</td><td>{{.OwnerAfter}} at generation {{.GenerationAfter}}</td><td>{{.Reason}}</td></tr>
{{end}}</tbody></table>{{end}}</article>{{end}}
<p>A refused attempt leaves the port exactly where it was, so the row after a refusal shows the same holder and generation as the row before it. That is the property worth reading: the rule does not merely report a stale holder, it declines to act on one.</p>
<p>This models symbolic ownership only. It is not an IPC implementation: there are no SEND or RECEIVE system calls, no rendezvous of SEND and RECEIVE ports, no messages, no process-driven flow control, no well-known permanent ports, and no RECEIVE ANY. It has no capabilities, no authentication, no durable fencing and no distributed consensus, so it proves nothing about who really holds a port in a real network; the generation counter stands in for all of that. Cases are independent and the model is single-threaded. An educational model of a historical document, not standards compliance or a production protocol recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc62.txt">Official RFC 62</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
