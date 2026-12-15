package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Trace struct {
	Name                string   `json:"name"`
	Deadline            int      `json:"deadline_ticks"`
	MinimalDialog       bool     `json:"minimal_dialog,omitempty"`
	ConceptualAdmission bool     `json:"conceptual_admission,omitempty"`
	Events              []string `json:"events"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Step struct {
	Index    int    `json:"step"`
	Event    string `json:"event"`
	Before   string `json:"phase_before"`
	After    string `json:"phase_after"`
	Accepted bool   `json:"accepted"`
	Verdict  string `json:"verdict"`
	Reason   string `json:"reason"`
}
type Result struct {
	Name                   string `json:"name"`
	Deadline               int    `json:"deadline_ticks"`
	MinimalDialog          bool   `json:"minimal_dialog"`
	ConceptualAdmission    bool   `json:"conceptual_admission"`
	Steps                  []Step `json:"steps"`
	FinalPhase             string `json:"final_phase"`
	Outcome                string `json:"outcome"`
	Conforms               bool   `json:"conforms"`
	FirstViolation         *int   `json:"first_violation_step,omitempty"`
	Accepted               int    `json:"accepted_events"`
	Rejected               int    `json:"rejected_events"`
	TicksWaited            int    `json:"ticks_waited"`
	AcceptedWithinDeadline *bool  `json:"accepted_within_deadline,omitempty"`
	DialogExchanges        int    `json:"dialog_exchanges"`
}
type Report struct {
	Results []Result `json:"results"`
}

// The three phases RFC 98 names, plus the states a session reaches after them.
const (
	phaseConnection   = "connection"
	phaseDialog       = "dialog"
	phaseAdmission    = "admission"
	phaseLoggedIn     = "logged in"
	phaseLoggedOut    = "logged out"
	phaseAbandoned    = "abandoned"
	phaseDisconnected = "disconnected"
)

// Steps inside the connection phase, in the order RFC 98 restates from RFC 80.
const (
	awaitRequest   = "request"
	awaitRejection = "rejection"
	awaitDispatch  = "dispatch"
	awaitUser      = "user"
)

var events = []string{
	"contact-request", "contact-rejection", "logger-connection-requests",
	"user-accepts", "user-silent",
	"dialog-exchange", "dialog-success", "dialog-failure",
	"admission", "logout", "abort-serving", "abort-using",
}

func known(event string) bool {
	for _, e := range events {
		if e == event {
			return true
		}
	}
	return false
}

func (r Result) FirstViolationText() string {
	if r.FirstViolation == nil {
		return "none"
	}
	return fmt.Sprint(*r.FirstViolation)
}

func (r Result) DeadlineText() string {
	if r.AcceptedWithinDeadline == nil {
		return "the user never answered the connection requests"
	}
	if *r.AcceptedWithinDeadline {
		return "yes"
	}
	return "no, the logger abandoned the attempt"
}

type session struct {
	phase      string
	stage      string
	deadline   int
	ticks      int
	exchanges  int
	minimal    bool
	conceptual bool
	failed     bool
	answered   bool
	timedOut   bool
	outcome    string
}

// apply walks one known event, mutating the session and returning whether the
// event was accepted and why.
func (s *session) apply(event string) (bool, string) {
	switch s.phase {
	case phaseLoggedOut, phaseAbandoned, phaseDisconnected:
		return false, "the session has already ended (" + s.phase + ")"
	}
	switch event {
	case "abort-serving":
		s.phase = phaseAbandoned
		s.outcome = "abandoned at the serving host's volition"
		return true, "the serving host aborts: the logger abandons this login attempt"
	case "abort-using":
		s.phase = phaseDisconnected
		s.outcome = "disconnected at the using host's volition"
		return true, "the using host closes a connection; the serving host deletes the network connections and stops this user's activity"
	}
	switch s.phase {
	case phaseConnection:
		return s.connection(event)
	case phaseDialog:
		return s.dialog(event)
	case phaseAdmission:
		return s.admission(event)
	}
	return s.loggedIn(event)
}

func (s *session) connection(event string) (bool, string) {
	switch event {
	case "contact-request":
		if s.stage != awaitRequest {
			return false, "a request for connection has already reached the logger's contact socket"
		}
		s.stage = awaitRejection
		return true, "the using host's NCP sends a request for connection to the serving logger's contact socket"
	case "contact-rejection":
		if s.stage != awaitRejection {
			return false, "no request for connection is outstanding on the logger's contact socket"
		}
		s.stage = awaitDispatch
		return true, "the logger rejects the request to free its contact socket: the expected second step, not a failure"
	case "logger-connection-requests":
		if s.stage != awaitDispatch {
			return false, "the logger has not yet rejected a contact-socket request to free that socket"
		}
		s.stage = awaitUser
		return true, "the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests"
	case "user-silent":
		if s.stage != awaitUser {
			return false, "no connection requests are outstanding for the user to answer"
		}
		s.ticks++
		if s.ticks > s.deadline {
			s.phase = phaseAbandoned
			s.timedOut = true
			s.outcome = fmt.Sprintf("abandoned: the user did not respond within the %d-tick deadline", s.deadline)
			return true, fmt.Sprintf("tick %d of silence passes the %d-tick deadline; the requests are aborted and the logger abandons this login attempt", s.ticks, s.deadline)
		}
		return true, fmt.Sprintf("tick %d of silence; the logger keeps waiting, %d of %d ticks used", s.ticks, s.ticks, s.deadline)
	case "user-accepts":
		if s.stage != awaitUser {
			return false, "no connection requests are outstanding for the user to accept"
		}
		s.answered = true
		reason := fmt.Sprintf("the user accepts the connection requests after %d of %d ticks; the connection phase is over", s.ticks, s.deadline)
		if s.minimal {
			s.phase = phaseAdmission
			return true, reason + ", and this host declares its dialog phase minimal or non-existent, so the admission phase follows directly"
		}
		s.phase = phaseDialog
		return true, reason + " and the dialog phase can begin"
	case "dialog-exchange", "dialog-success", "dialog-failure":
		return false, "the dialog phase cannot begin before the connection phase completes"
	case "admission":
		return false, "admission cannot occur before the connection phase completes"
	}
	return false, "no user is logged in: the connection phase is still in progress"
}

func (s *session) dialog(event string) (bool, string) {
	switch event {
	case "dialog-exchange":
		if s.failed {
			return false, "the login dialog has already failed"
		}
		s.exchanges++
		return true, "a dialog exchange: the logger prompts and the user replies with a name, a project or a password"
	case "dialog-success":
		if s.failed {
			return false, "the login dialog has already failed"
		}
		s.phase = phaseAdmission
		return true, "the login dialog completes successfully; the user's right to use the system is verified"
	case "dialog-failure":
		if s.failed {
			return false, "the login dialog has already failed"
		}
		s.failed = true
		return true, "the login dialog fails: the user's right to use the system is not verified"
	case "admission":
		if s.failed {
			return false, "admission cannot occur without a successful login dialog, and this dialog failed"
		}
		return false, "admission cannot occur until the login dialog has completed successfully"
	case "logout":
		return false, "no user is logged in: the login dialog is still in progress"
	}
	return false, "the connection phase is already complete"
}

func (s *session) admission(event string) (bool, string) {
	switch event {
	case "admission":
		s.phase = phaseLoggedIn
		if s.conceptual {
			return true, "the user is admitted; at this host the switch from the logger to the command processor is totally conceptual"
		}
		return true, "the network typewriter connections are switched from the logger to an entity providing a command processor"
	case "dialog-exchange", "dialog-success", "dialog-failure":
		if s.minimal {
			return false, "this host declares its dialog phase minimal or non-existent, so there is no login dialog to conduct"
		}
		return false, "the login dialog is already complete"
	case "logout":
		return false, "no user is logged in: the admission switch has not been made"
	}
	return false, "the connection phase is already complete"
}

func (s *session) loggedIn(event string) (bool, string) {
	switch event {
	case "logout":
		s.phase = phaseLoggedOut
		s.outcome = "logged in, then the logged-in user logged out"
		return true, "a logged-in user logs out; the serving host deletes the network connections and stops this user's activity"
	case "admission":
		return false, "the user has already been admitted to a command processor"
	case "dialog-exchange", "dialog-success", "dialog-failure":
		if s.minimal {
			return false, "this host declares its dialog phase minimal or non-existent, so there is no login dialog to conduct"
		}
		return false, "the login dialog is already complete"
	}
	return false, "the connection phase is already complete"
}

// unfinished names the outcome of a trace that ended without a disconnection.
func unfinished(s session) string {
	switch s.phase {
	case phaseConnection:
		return "incomplete: the connection phase never completed"
	case phaseDialog:
		if s.failed {
			return "refused: the login dialog failed"
		}
		return "incomplete: the login dialog never completed"
	case phaseAdmission:
		return "incomplete: the user was never admitted to a command processor"
	}
	return "logged in: a command processor holds the user's console"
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
		if len(t.Events) < 1 {
			return Report{}, fmt.Errorf("trace %q has no events", t.Name)
		}
		if len(t.Events) > 200 {
			return Report{}, fmt.Errorf("trace %q has %d events, at most 200 are allowed", t.Name, len(t.Events))
		}
		if t.Deadline < 1 {
			return Report{}, fmt.Errorf("trace %q: response deadline must be at least one tick, got %d", t.Name, t.Deadline)
		}
		row := Result{Name: t.Name, Deadline: t.Deadline, MinimalDialog: t.MinimalDialog, ConceptualAdmission: t.ConceptualAdmission, Steps: []Step{}, Conforms: true}
		sess := session{phase: phaseConnection, stage: awaitRequest, deadline: t.Deadline, minimal: t.MinimalDialog, conceptual: t.ConceptualAdmission}
		for i, event := range t.Events {
			if !known(event) {
				return Report{}, fmt.Errorf("trace %q step %d: unknown event %q, expected one of %s", t.Name, i+1, event, strings.Join(events, ", "))
			}
			before := sess.phase
			accepted, reason := sess.apply(event)
			step := Step{Index: i + 1, Event: event, Before: before, After: sess.phase, Accepted: accepted, Verdict: "accepted", Reason: reason}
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
			}
			row.Steps = append(row.Steps, step)
		}
		row.FinalPhase, row.TicksWaited, row.DialogExchanges = sess.phase, sess.ticks, sess.exchanges
		if sess.answered || sess.timedOut {
			within := sess.answered
			row.AcceptedWithinDeadline = &within
		}
		if row.Outcome = sess.outcome; row.Outcome == "" {
			row.Outcome = unfinished(sess)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 98 · Three phases of a network login</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 98 · Three phases of a network login</h1>
<p>In February 1971 Edwin W. Meyer, Jr. and Thomas P. Skinner proposed a Logger Protocol: a way for a user sitting at a typewriter on one host to log in to another host over the network. The mechanism has two parts. The <strong>using host</strong> is the local machine the typewriter is plugged into; it channels and transforms what passes between the typewriter and the network connection. The <strong>serving host</strong> is the foreign machine providing the service; it adapts its existing logger and command system so they can be driven through the network instead of a local typewriter.</p>
<p>RFC 98 says a login through the network has <strong>three phases</strong>, in this order:</p>
<ol>
<li><strong>Connection.</strong> The user's console is connected to the serving logger through the network. This is, in the authors' words, the most important phase from the protocol viewpoint.</li>
<li><strong>Dialog.</strong> A sequence of exchanges between the user and the logger that identify the user and verify his right to use the system. <em>In some hosts this phase may be minimal or non-existent.</em></li>
<li><strong>Admission.</strong> After a successful login dialog, the user's network typewriter connections are switched from the logger to an entity providing a command processor. <em>In some hosts this switching may be totally conceptual.</em></li>
</ol>
<p>For the connection phase RFC 98 endorses the two-step process of RFC 80. First the user's NCP sends a request for connection addressed to the serving logger's <strong>contact socket</strong>; the logger <strong>rejects that request to free its contact socket</strong> — the rejection is the expected step, not a failure. Second, the logger chooses two sockets, connects them to the user's sockets and dispatches connection requests for them. If the user accepts within a reasonable period the connection phase is over and the dialog phase can begin; if the user does not respond, the requests are aborted and the logger abandons the login attempt. Disconnection arises either at the serving host's volition — the logger abandons an attempt, or a logged-in user logs out — or at the using host's volition.</p>
<p>This lab walks named event traces through those phases. Each row shows the phase before and after an event, whether the event was accepted or rejected, and why. The ordering is enforced: the dialog phase cannot begin before the connection phase completes, admission cannot occur without a successful dialog, and an event belonging to a later phase arriving early is a violation. The two options the RFC grants are honoured rather than flagged: a trace may declare its dialog phase minimal or non-existent, in which case the session passes straight from the connection phase to admission, and it may declare the admission switch totally conceptual. A &quot;reasonable period&quot; is counted in abstract ticks: each tick of user silence is one event, and the tick that passes the declared deadline is the moment the logger abandons the attempt.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Deadline: {{.Deadline}} tick(s) · Ticks waited: {{.TicksWaited}} · Accepted within deadline: {{.DeadlineText}} · Dialog declared minimal or absent: {{if .MinimalDialog}}yes{{else}}no{{end}} · Admission declared conceptual: {{if .ConceptualAdmission}}yes{{else}}no{{end}}</p>
<p>Final phase: {{.FinalPhase}} · Outcome: {{.Outcome}} · Conforms: {{if .Conforms}}yes{{else}}no{{end}} · First violation step: {{.FirstViolationText}} · Accepted: {{.Accepted}} · Rejected: {{.Rejected}} · Dialog exchanges: {{.DialogExchanges}}</p>
<table><thead><tr><th>Step</th><th>Event</th><th>Phase before</th><th>Phase after</th><th>Verdict</th><th>Reason</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Index}}</td><td>{{.Event}}</td><td>{{.Before}}</td><td>{{.After}}</td><td>{{.Verdict}}</td><td>{{.Reason}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>A trace that violates the phase ordering, times out or is aborted is a reported result, not a tool error. A rejected event leaves the phase unchanged. Only the phase structure RFC 98 states is modelled: there is no NCP, no socket or link arithmetic, no transaction blocks or ASCII character set, and no authentication — the content of the dialog is deliberately out of scope, because RFC 98 itself declines to specify what follows login. Phase names, the abstract tick and the inclusive deadline boundary are educational conventions, not historical compliance.</p>
<p>RFC 98 is a 1971 proposal with status UNKNOWN in the Legacy stream, and it was <strong>updated by RFC 123</strong>. It is a historical document, not a production protocol recommendation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc98.txt">Official RFC 98</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
