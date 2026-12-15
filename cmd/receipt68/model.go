package main

import (
	"errors"
	"fmt"
	"html/template"
	"strings"
)

// RFC 68 is Michel Elie's note of 31 August 1970 on the buffer allocation
// commands. Elie's objection is that the Request for Next Message is sent back
// "after the message has been reconstituted and the first packet transmitted
// to the host", so "nothing insures that the whole message has been accepted
// and correctly received by the host". He proposes that the RFNM instead be
// initiated by the receiving host, as an acknowledgment of correct reception,
// taking one of three forms:
//
//	ACK (CONTINUE)  the message was received; keep sending
//	ACK (CEASE)     no more space on this connection; stop
//	NAK (REPEAT)    send that message again
//
// Elie writes that "repetition would also be initiated in case of no reply",
// that CEASE "corresponds to the WABT of classic transmission procedures", and
// that "transmission could be resumed by an ACK (CONTINUE) or a RESUME from
// the receiving end".
//
// This lab is the state machine for one connection carrying one outstanding
// symbolic message: whether a message is retained awaiting acknowledgment,
// whether the connection is paused, and how many send attempts the session has
// spent against a budget. It replays a named sequence of events against that
// machine and reports which the machine accepted, which it refused and why.

// maxAttempts caps the send attempts one session may spend. RFC 68 names no
// retry limit; this budget is a modern addition, kept from the original lab.
const maxAttempts = 3

// errUnknownEvent marks an event name the machine does not model at all, as
// opposed to a legitimate protocol refusal of a known event.
var errUnknownEvent = errors.New("unknown event")

// State is one connection: Pending means a message is retained awaiting an
// acknowledgment, Paused means ACK (CEASE) stopped the connection, and
// Attempts counts send attempts spent against the budget.
type State struct {
	Pending  bool `json:"pending"`
	Paused   bool `json:"paused"`
	Attempts int  `json:"attempts"`
}

// Apply is the preserved exercise. On refusal it returns an error and leaves
// the state untouched; every branch tests before it mutates.
func (s *State) Apply(event string) error {
	switch event {
	case "send":
		if s.Pending || s.Paused {
			return fmt.Errorf("cannot send")
		}
		s.Pending = true
		s.Attempts++
	case "continue":
		if !s.Pending && !s.Paused {
			return fmt.Errorf("unexpected acknowledgment")
		}
		s.Pending = false
		s.Paused = false
	case "cease":
		if !s.Pending {
			return fmt.Errorf("unexpected acknowledgment")
		}
		s.Pending = false
		s.Paused = true
	case "repeat", "timeout":
		if !s.Pending {
			return fmt.Errorf("nothing retained")
		}
		if s.Attempts >= maxAttempts {
			return fmt.Errorf("retry budget exhausted")
		}
		s.Attempts++
	default:
		return errUnknownEvent
	}
	return nil
}

// Legend is one modelled event and the RFC 68 wording it stands for.
type Legend struct{ Event, Label, Meaning string }

// events lists the five events the machine models. It is also the legend
// printed on the report.
var events = []Legend{
	{"send", "message sent", "the sending host transmits a message and retains it until the receiving host answers"},
	{"continue", "ACK (CONTINUE)", "the message was accepted and space remains, so the connection carries on"},
	{"cease", "ACK (CEASE)", "no more space on this connection: the WABT of classic transmission procedures"},
	{"repeat", "NAK (REPEAT)", "the message arrived damaged, so the sending host transmits it again"},
	{"timeout", "no reply", "nothing came back, which RFC 68 says also initiates repetition"},
}

func label(event string) string {
	for _, e := range events {
		if e.Event == event {
			return e.Label
		}
	}
	return event
}

// maxEvents bounds one case's event list; the 64 KiB input cap already bounds
// the whole document.
const maxEvents = 50

// Step is one event offered to the machine, with the state it left behind.
type Step struct {
	Step     int    `json:"step"`
	Event    string `json:"event"`
	Label    string `json:"label"`
	Accepted bool   `json:"accepted"`
	Refusal  string `json:"refusal,omitempty"`
	State
}

// Case is one named event sequence replayed against a fresh connection.
type Case struct {
	Name   string   `json:"name"`
	Events []string `json:"events"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name     string   `json:"name"`
	Events   []string `json:"events"`
	Steps    []Step   `json:"steps"`
	Accepted int      `json:"accepted"`
	Refused  int      `json:"refused"`
	Final    State    `json:"final"`
	Error    string   `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// Legend feeds the report's event table; it is not part of the JSON output.
func (Report) Legend() []Legend { return events }

// trace replays one event sequence against a fresh connection.
func trace(seq []string) ([]Step, State, error) {
	if len(seq) == 0 {
		return nil, State{}, fmt.Errorf("the case lists no events")
	}
	if len(seq) > maxEvents {
		return nil, State{}, fmt.Errorf("a case of %d events exceeds the %d event limit", len(seq), maxEvents)
	}
	var s State
	steps := []Step{}
	for i, e := range seq {
		err := s.Apply(e)
		if errors.Is(err, errUnknownEvent) {
			return nil, State{}, fmt.Errorf("step %d names %q, which is not one of the five events this lab models", i+1, e)
		}
		step := Step{Step: i + 1, Event: e, Label: label(e), Accepted: err == nil, State: s}
		if err != nil {
			step.Refusal = err.Error()
		}
		steps = append(steps, step)
	}
	return steps, s, nil
}

// Status reads a connection state as a phrase for the report.
func (s State) Status() string {
	switch {
	case s.Pending:
		return "awaiting acknowledgment"
	case s.Paused:
		return "paused, awaiting CONTINUE or RESUME"
	default:
		return "idle, free to send"
	}
}

func (r Result) EventText() string {
	if len(r.Events) == 0 {
		return "(none)"
	}
	return strings.Join(r.Events, " → ")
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
		row := Result{Name: c.Name, Events: c.Events, Steps: []Step{}}
		if row.Events == nil {
			row.Events = []string{}
		}
		// A case the tracer refuses is reported in place rather than failing
		// the run, so the committed sample can show a rejection.
		steps, final, err := trace(c.Events)
		if err != nil {
			row.Error = fmt.Sprintf("the case was not run: %v", err)
		} else {
			row.Steps, row.Final = steps, final
			for _, st := range steps {
				if st.Accepted {
					row.Accepted++
				} else {
					row.Refused++
				}
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 68 &middot; Receipt acknowledgment state machine</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 68 &middot; Receipt acknowledgment state machine</h1>
<p>Michel Elie wrote on 31 August 1970 that the buffer allocation scheme then in the protocol was "rather complicated because it necessitates two parallel mechanisms", and that it was not obvious both were necessary. His specific objection was about the Request for Next Message. The RFNM is sent back from the receiving Imp once the message has been reconstituted and its first packet handed to the host, so, in Elie's words, "nothing insures that the whole message has been accepted and correctly received by the host". The host is free to stop accepting data for any length of time, while the link has already been unblocked, so another message may arrive and congest the Imp's memory.</p>
<p>Elie's proposal is that the acknowledgment be initiated by the receiving host instead, as a statement about correct reception, in one of three forms: <code>ACK (CONTINUE)</code> when the message arrived and space remains, <code>ACK (CEASE)</code> when no space is left, and <code>NAK (REPEAT)</code> when the message needs sending again. He notes that repetition would also be initiated when no reply comes at all, that CEASE corresponds to the WABT of classic transmission procedures, and that transmission could be resumed by a later CONTINUE or by a RESUME from the receiving end. This folds the memory allocation mechanism into the acknowledgment, so the user process "only sees a varying global transmission speed of its data on a connection".</p>
<p>This lab is the state machine for one connection carrying one outstanding symbolic message. It tracks three things: whether a message is retained awaiting an acknowledgment, whether the connection is paused by a CEASE, and how many send attempts the session has spent against a budget of three. Each named case below replays an event sequence against a fresh connection and reports which events the machine accepted and which it refused.</p>
<table><thead><tr><th scope="col">Event</th><th scope="col">RFC 68 form</th><th scope="col">Meaning</th></tr></thead><tbody>
{{range .Legend}}<tr><td><code>{{.Event}}</code></td><td>{{.Label}}</td><td>{{.Meaning}}</td></tr>
{{end}}</tbody></table>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Events: <code>{{.EventText}}</code></p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{end}}
{{if .Steps}}<p>Accepted: {{.Accepted}} &middot; Refused: {{.Refused}} &middot; Attempts spent: {{.Final.Attempts}} of 3 &middot; Final state: {{.Final.Status}}</p>
<table>
<thead><tr><th scope="col">Step</th><th scope="col">Event</th><th scope="col">RFC 68 form</th><th scope="col">Accepted</th><th scope="col">Message retained</th><th scope="col">Paused</th><th scope="col">Attempts</th></tr></thead>
<tbody>
{{range .Steps}}<tr><td>{{.Step}}</td><td><code>{{.Event}}</code></td><td>{{.Label}}</td><td>{{if .Accepted}}yes{{else}}no &mdash; {{.Refusal}}{{end}}</td><td>{{if .Pending}}yes{{else}}no{{end}}</td><td>{{if .Paused}}yes{{else}}no{{end}}</td><td>{{.Attempts}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>A refused event changes nothing: the row after a refusal carries the same state as the row before it, which is how the machine shows that a CEASE with nothing outstanding, or a repeat past the budget, is simply not a legal move. The attempt budget of three is a modern addition and not RFC 68's: the note sets no retry limit, and says only that repetition is initiated on a NAK or on no reply.</p>
<p>The message here is a symbol, not bytes. The lab retains no payload, computes no check sum, suppresses no duplicates, performs no real retransmission and commits nothing. That matters because the check sum is half of Elie's argument &mdash; he cites DELO 69 for adding error detection redundancy, and warns that an undetected altered bit could have important consequences "if the text is used to update a centralized data base". This machine models only the acknowledgment control flow, not the detection that would justify a REPEAT. One connection, one outstanding message, no RESUME command, no Imp, no link blocking and no parallel allocation mechanism to compare against. It is an educational reading of a 1970 discussion note, not a protocol implementation or standards compliance.</p>
<p>Static saved Go output, not a live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc68.txt">Official RFC 68</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
