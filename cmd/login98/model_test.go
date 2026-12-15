package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(t *testing.T, tr Trace) Result {
	t.Helper()
	if tr.Name == "" {
		tr.Name = "case"
	}
	r, e := plan(Scenario{[]Trace{tr}})
	if e != nil {
		t.Fatal(e)
	}
	if len(r.Results) != 1 {
		t.Fatalf("got %d results", len(r.Results))
	}
	return r.Results[0]
}

func clean(deadline int, events ...string) Trace {
	return Trace{Name: "case", Deadline: deadline, Events: events}
}

func TestWalkPhases(t *testing.T) {
	for _, c := range []struct {
		name      string
		trace     Trace
		phases    string // phase after each step, "|" separated
		verdicts  string // "a" accepted, "r" rejected
		final     string
		outcome   string
		first     int    // 0 means no violation
		ticks     int    // ticks of silence counted
		within    string // "yes", "no", or "" for never answered
		exchanges int
	}{
		{
			name:      "clean login walks connection, dialog and admission",
			trace:     clean(2, "contact-request", "contact-rejection", "logger-connection-requests", "user-silent", "user-accepts", "dialog-exchange", "dialog-exchange", "dialog-success", "admission", "logout"),
			phases:    "connection|connection|connection|connection|dialog|dialog|dialog|admission|logged in|logged out",
			verdicts:  "aaaaaaaaaa",
			final:     "logged out",
			outcome:   "logged in, then the logged-in user logged out",
			ticks:     1,
			within:    "yes",
			exchanges: 2,
		},
		{
			name:     "dialog exchange before the connection phase completes",
			trace:    clean(2, "contact-request", "contact-rejection", "dialog-exchange", "logger-connection-requests", "user-accepts", "dialog-success", "admission"),
			phases:   "connection|connection|connection|connection|dialog|admission|logged in",
			verdicts: "aaraaaa",
			final:    "logged in",
			outcome:  "logged in: a command processor holds the user's console",
			first:    3,
			within:   "yes",
		},
		{
			name:     "admission before the dialog has succeeded",
			trace:    clean(1, "contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "admission"),
			phases:   "connection|connection|connection|dialog|dialog",
			verdicts: "aaaar",
			final:    "dialog",
			outcome:  "incomplete: the login dialog never completed",
			first:    5,
			within:   "yes",
		},
		{
			name:      "admission after a failed dialog, then the serving host aborts",
			trace:     clean(3, "contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-exchange", "dialog-failure", "admission", "abort-serving"),
			phases:    "connection|connection|connection|dialog|dialog|dialog|dialog|abandoned",
			verdicts:  "aaaaaara",
			final:     "abandoned",
			outcome:   "abandoned at the serving host's volition",
			first:     7,
			within:    "yes",
			exchanges: 1,
		},
		{
			name:     "declared minimal dialog goes straight to admission",
			trace:    Trace{Name: "case", Deadline: 1, MinimalDialog: true, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "admission", "logout"}},
			phases:   "connection|connection|connection|admission|logged in|logged out",
			verdicts: "aaaaaa",
			final:    "logged out",
			outcome:  "logged in, then the logged-in user logged out",
			within:   "yes",
		},
		{
			name:     "conceptual admission is accepted",
			trace:    Trace{Name: "case", Deadline: 1, ConceptualAdmission: true, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-success", "admission"}},
			phases:   "connection|connection|connection|dialog|admission|logged in",
			verdicts: "aaaaaa",
			final:    "logged in",
			outcome:  "logged in: a command processor holds the user's console",
			within:   "yes",
		},
		{
			name:     "acceptance exactly at the deadline is within it",
			trace:    clean(2, "contact-request", "contact-rejection", "logger-connection-requests", "user-silent", "user-silent", "user-accepts"),
			phases:   "connection|connection|connection|connection|connection|dialog",
			verdicts: "aaaaaa",
			final:    "dialog",
			outcome:  "incomplete: the login dialog never completed",
			ticks:    2,
			within:   "yes",
		},
		{
			name:     "one tick late: the logger abandons the attempt",
			trace:    clean(2, "contact-request", "contact-rejection", "logger-connection-requests", "user-silent", "user-silent", "user-silent", "user-accepts"),
			phases:   "connection|connection|connection|connection|connection|abandoned|abandoned",
			verdicts: "aaaaaar",
			final:    "abandoned",
			outcome:  "abandoned: the user did not respond within the 2-tick deadline",
			first:    7,
			ticks:    3,
			within:   "no",
		},
		{
			name:      "the using host aborts",
			trace:     clean(2, "contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-exchange", "abort-using"),
			phases:    "connection|connection|connection|dialog|dialog|disconnected",
			verdicts:  "aaaaaa",
			final:     "disconnected",
			outcome:   "disconnected at the using host's volition",
			within:    "yes",
			exchanges: 1,
		},
		{
			name:     "the connection phase never starts",
			trace:    clean(2, "user-accepts", "logout"),
			phases:   "connection|connection",
			verdicts: "rr",
			final:    "connection",
			outcome:  "incomplete: the connection phase never completed",
			first:    1,
		},
	} {
		r := one(t, c.trace)
		phases := strings.Split(c.phases, "|")
		if len(r.Steps) != len(c.trace.Events) || len(phases) != len(c.trace.Events) || len(c.verdicts) != len(c.trace.Events) {
			t.Fatalf("%s: %d steps for %d events", c.name, len(r.Steps), len(c.trace.Events))
		}
		verdicts := ""
		for i, s := range r.Steps {
			want := phaseConnection
			if i > 0 {
				want = phases[i-1]
			}
			if s.Index != i+1 || s.Event != c.trace.Events[i] || s.Before != want || s.After != phases[i] {
				t.Fatalf("%s: step %+v, want phase %s -> %s", c.name, s, want, phases[i])
			}
			if s.Accepted != (s.Verdict == "accepted") || s.Reason == "" {
				t.Fatalf("%s: verdict/reason %+v", c.name, s)
			}
			verdicts += map[bool]string{true: "a", false: "r"}[s.Accepted]
		}
		if verdicts != c.verdicts {
			t.Fatalf("%s: verdicts %q, want %q", c.name, verdicts, c.verdicts)
		}
		if r.FinalPhase != c.final || r.Outcome != c.outcome {
			t.Fatalf("%s: final %q outcome %q", c.name, r.FinalPhase, r.Outcome)
		}
		if r.TicksWaited != c.ticks || r.DialogExchanges != c.exchanges {
			t.Fatalf("%s: ticks %d exchanges %d", c.name, r.TicksWaited, r.DialogExchanges)
		}
		if r.Conforms != (c.first == 0) || r.Rejected != strings.Count(c.verdicts, "r") || r.Accepted != strings.Count(c.verdicts, "a") {
			t.Fatalf("%s: %+v", c.name, r)
		}
		if c.first == 0 {
			if r.FirstViolation != nil || r.FirstViolationText() != "none" {
				t.Fatalf("%s: unexpected first violation %v", c.name, r.FirstViolation)
			}
		} else if r.FirstViolation == nil || *r.FirstViolation != c.first {
			t.Fatalf("%s: first violation %v, want %d", c.name, r.FirstViolation, c.first)
		}
		switch c.within {
		case "":
			if r.AcceptedWithinDeadline != nil || r.DeadlineText() != "the user never answered the connection requests" {
				t.Fatalf("%s: within-deadline %v", c.name, r.AcceptedWithinDeadline)
			}
		case "yes":
			if r.AcceptedWithinDeadline == nil || !*r.AcceptedWithinDeadline || r.DeadlineText() != "yes" {
				t.Fatalf("%s: within-deadline %v", c.name, r.AcceptedWithinDeadline)
			}
		default:
			if r.AcceptedWithinDeadline == nil || *r.AcceptedWithinDeadline || r.DeadlineText() != "no, the logger abandoned the attempt" {
				t.Fatalf("%s: within-deadline %v", c.name, r.AcceptedWithinDeadline)
			}
		}
	}
}

// The deadline boundary is inclusive: silence up to and including the deadline
// keeps the logger waiting; the next tick abandons the attempt.
func TestDeadlineBoundary(t *testing.T) {
	for deadline := 1; deadline <= 3; deadline++ {
		events := []string{"contact-request", "contact-rejection", "logger-connection-requests"}
		for i := 0; i < deadline; i++ {
			events = append(events, "user-silent")
		}
		onTime := one(t, clean(deadline, append(append([]string{}, events...), "user-accepts")...))
		if !onTime.Conforms || onTime.FinalPhase != phaseDialog || onTime.TicksWaited != deadline {
			t.Fatalf("deadline %d on time: %+v", deadline, onTime)
		}
		late := one(t, clean(deadline, append(append([]string{}, events...), "user-silent", "user-accepts")...))
		if late.FinalPhase != phaseAbandoned || late.TicksWaited != deadline+1 {
			t.Fatalf("deadline %d late: %+v", deadline, late)
		}
		abandon := late.Steps[len(late.Steps)-2]
		if !abandon.Accepted || abandon.After != phaseAbandoned || !strings.Contains(abandon.Reason, "the logger abandons this login attempt") {
			t.Fatalf("deadline %d abandonment step: %+v", deadline, abandon)
		}
		ended := late.Steps[len(late.Steps)-1]
		if ended.Accepted || ended.Reason != "the session has already ended (abandoned)" {
			t.Fatalf("deadline %d accept after abandonment: %+v", deadline, ended)
		}
	}
}

func TestContactRejectionIsTheFreeingStep(t *testing.T) {
	r := one(t, clean(1, "contact-request", "contact-rejection", "logger-connection-requests"))
	if !r.Conforms {
		t.Fatalf("freeing rejection flagged as a failure: %+v", r)
	}
	if reason := r.Steps[1].Reason; !strings.Contains(reason, "free its contact socket") || !strings.Contains(reason, "not a failure") {
		t.Fatal(reason)
	}
	early := one(t, clean(1, "contact-request", "logger-connection-requests"))
	if early.Conforms || !strings.Contains(early.Steps[1].Reason, "has not yet rejected a contact-socket request") {
		t.Fatalf("%+v", early.Steps[1])
	}
	stray := one(t, clean(1, "contact-rejection"))
	if stray.Conforms || !strings.Contains(stray.Steps[0].Reason, "no request for connection is outstanding") {
		t.Fatalf("%+v", stray.Steps[0])
	}
}

func TestDeclaredOptionsAreHonoured(t *testing.T) {
	minimal := one(t, Trace{Deadline: 1, MinimalDialog: true, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-exchange"}})
	if !strings.Contains(minimal.Steps[3].Reason, "minimal or non-existent") || minimal.Steps[3].After != phaseAdmission {
		t.Fatalf("%+v", minimal.Steps[3])
	}
	if minimal.Steps[4].Accepted || !strings.Contains(minimal.Steps[4].Reason, "no login dialog to conduct") {
		t.Fatalf("%+v", minimal.Steps[4])
	}
	conceptual := one(t, Trace{Deadline: 1, ConceptualAdmission: true, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-success", "admission"}})
	if !conceptual.Conforms || !strings.Contains(conceptual.Steps[5].Reason, "totally conceptual") {
		t.Fatalf("%+v", conceptual.Steps[5])
	}
	real := one(t, clean(1, "contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-success", "admission"))
	if !real.Conforms || !strings.Contains(real.Steps[5].Reason, "command processor") {
		t.Fatalf("%+v", real.Steps[5])
	}
}

func TestAdmissionNeedsASuccessfulDialog(t *testing.T) {
	failed := one(t, clean(1, "contact-request", "contact-rejection", "logger-connection-requests", "user-accepts", "dialog-failure", "admission"))
	if failed.Conforms || *failed.FirstViolation != 6 {
		t.Fatalf("%+v", failed)
	}
	if reason := failed.Steps[5].Reason; !strings.Contains(reason, "without a successful login dialog") || !strings.Contains(reason, "this dialog failed") {
		t.Fatal(reason)
	}
	if only := one(t, clean(1, "dialog-success", "admission")); only.Steps[1].Reason != "admission cannot occur before the connection phase completes" {
		t.Fatal(only.Steps[1].Reason)
	}
}

func TestMaximumBounds(t *testing.T) {
	events := []string{"contact-request", "contact-rejection", "logger-connection-requests"}
	for len(events) < 200 {
		events = append(events, "user-silent")
	}
	full := one(t, clean(200, events...))
	if !full.Conforms || len(full.Steps) != 200 || full.TicksWaited != 197 {
		t.Fatalf("%d steps, %d ticks, conforms %v", len(full.Steps), full.TicksWaited, full.Conforms)
	}
	traces := make([]Trace, 20)
	for i := range traces {
		traces[i] = clean(1, "contact-request")
	}
	r, e := plan(Scenario{traces})
	if e != nil || len(r.Results) != 20 {
		t.Fatal(e, len(r.Results))
	}
}

func TestInvalidScenarios(t *testing.T) {
	events := []string{"contact-request", "contact-rejection", "logger-connection-requests"}
	for len(events) < 201 {
		events = append(events, "user-silent")
	}
	for _, c := range []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{"no traces", Scenario{}, "expected at least one trace"},
		{"too many traces", Scenario{make([]Trace, 21)}, "expected at most 20 traces, got 21"},
		{"no events", Scenario{[]Trace{{Name: "case", Deadline: 1}}}, `trace "case" has no events`},
		{"empty name", Scenario{[]Trace{{Deadline: 1, Events: []string{"contact-request"}}}}, "trace name must not be blank"},
		{"blank name", Scenario{[]Trace{{Name: "   ", Deadline: 1, Events: []string{"contact-request"}}}}, "trace name must not be blank"},
		{"unknown event", Scenario{[]Trace{clean(1, "contact-request", "NOP")}},
			`trace "case" step 2: unknown event "NOP", expected one of contact-request, contact-rejection, logger-connection-requests, user-accepts, user-silent, dialog-exchange, dialog-success, dialog-failure, admission, logout, abort-serving, abort-using`},
		{"zero deadline", Scenario{[]Trace{{Name: "case", Events: []string{"contact-request"}}}}, `trace "case": response deadline must be at least one tick, got 0`},
		{"negative deadline", Scenario{[]Trace{clean(-1, "contact-request")}}, "response deadline must be at least one tick, got -1"},
		{"too many events", Scenario{[]Trace{clean(1, events...)}}, `trace "case" has 201 events, at most 200 are allowed`},
	} {
		r, e := plan(c.scenario)
		if e == nil {
			t.Fatalf("%s: accepted %+v", c.name, r)
		}
		if !strings.Contains(e.Error(), c.want) {
			t.Fatalf("%s: %v, want %q", c.name, e, c.want)
		}
	}
}

func TestIndependentTraces(t *testing.T) {
	r, e := plan(Scenario{[]Trace{
		{Name: "first", Deadline: 1, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-silent", "user-silent"}},
		{Name: "second", Deadline: 1, Events: []string{"contact-request", "contact-rejection", "logger-connection-requests", "user-silent", "user-accepts"}},
	}})
	if e != nil || len(r.Results) != 2 {
		t.Fatal(r, e)
	}
	if r.Results[0].FinalPhase != phaseAbandoned || r.Results[1].FinalPhase != phaseDialog {
		t.Fatal("state leaked between traces", r)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("traces.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 5 {
		t.Fatal(e, len(r.Results))
	}
	for i, w := range []struct {
		final    string
		conforms bool
		rejected int
	}{
		{"logged out", true, 0},
		{"logged in", false, 1},
		{"abandoned", false, 1},
		{"logged out", true, 0},
		{"abandoned", false, 1},
	} {
		if v := r.Results[i]; v.FinalPhase != w.final || v.Conforms != w.conforms || v.Rejected != w.rejected {
			t.Fatalf("%+v", v)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "First violation step: 3") {
		t.Fatal("HTML summary", e)
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537),
		`{"traces":[{"name":"x","deadline_ticks":1,"events":["NOP"]}]}`} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatalf("accepted invalid input %.30q", v)
		}
	}
	raw, _ := json.Marshal(Scenario{[]Trace{{Name: "<script>alert(1)</script>", Deadline: 1, Events: []string{"contact-request"}}}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>alert") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg accepted")
	}
}
