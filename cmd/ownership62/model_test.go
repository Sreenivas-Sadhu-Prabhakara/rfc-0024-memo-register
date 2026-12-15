package main

import (
	"strings"
	"testing"
)

// The handoff rule itself, including every case the original lab covered.
func TestHandoff(t *testing.T) {
	for _, c := range []struct {
		start      Port
		actor      string
		next       string
		generation uint64
		want       Port // the port after the attempt
		accepted   bool
	}{
		{Port{"a", 0}, "a", "b", 0, Port{"b", 1}, true},
		{Port{"b", 1}, "b", "c", 1, Port{"c", 2}, true},
		{Port{"b", 1}, "a", "c", 0, Port{"b", 1}, false},                            // stale holder and generation
		{Port{"a", 0}, "a", "c", 0, Port{"c", 1}, true},                             // a still holds it
		{Port{"a", 0}, "b", "c", 0, Port{"a", 0}, false},                            // never held it
		{Port{"a", 7}, "a", "b", 6, Port{"a", 7}, false},                            // generation left behind
		{Port{"a", 7}, "a", "b", 8, Port{"a", 7}, false},                            // generation not reached
		{Port{"a", 0}, "", "b", 0, Port{"a", 0}, false},                             // no actor
		{Port{"a", 0}, "a", "", 0, Port{"a", 0}, false},                             // no receiver
		{Port{"", 0}, "", "b", 0, Port{"", 0}, false},                               // an unheld port cannot be given away
		{Port{"a", ^uint64(0)}, "a", "b", ^uint64(0), Port{"a", ^uint64(0)}, false}, // counter exhausted
		{Port{"a", ^uint64(0) - 1}, "a", "b", ^uint64(0) - 1, Port{"b", ^uint64(0)}, true},
		{Port{"a", 0}, "a", "a", 0, Port{"a", 1}, true}, // a process may hand a port to itself
	} {
		p := c.start
		err := p.handoff(c.actor, c.next, c.generation)
		if (err == nil) != c.accepted {
			t.Fatalf("%+v.handoff(%q, %q, %d) error = %v; accepted %t", c.start, c.actor, c.next, c.generation, err, c.accepted)
		}
		if p != c.want {
			t.Fatalf("%+v.handoff(%q, %q, %d) left %+v; want %+v", c.start, c.actor, c.next, c.generation, p, c.want)
		}
		if err != nil && !strings.HasPrefix(err.Error(), "stale or unauthorized handoff: ") {
			t.Fatalf("refusal lost its message: %q", err)
		}
	}
}

// The case the lab used to hardcode in main() must still give its old answer.
func TestOriginalFixedExample(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{{
		Name:     "original",
		Owner:    "worker-a",
		Handoffs: []Handoff{{Actor: "worker-a", Next: "worker-b", Generation: 0}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Results[0]
	if got.FinalOwner != "worker-b" || got.FinalGeneration != 1 || got.Accepted != 1 || got.Refused != 0 || got.Error != "" {
		t.Fatalf("the original fixed example changed answer: %+v", got)
	}
}

func TestPlanStepsAndTotals(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{{
		Name:  "travelling port",
		Owner: "logger",
		Handoffs: []Handoff{
			{Actor: "logger", Next: "executive", Generation: 0},
			{Actor: "logger", Next: "fortran", Generation: 1},
			{Actor: "executive", Next: "fortran", Generation: 1},
			{Actor: "fortran", Next: "", Generation: 2},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Results[0]
	if got.InitialOwner != "logger" || got.InitialGeneration != 0 {
		t.Fatalf("input not echoed: %+v", got)
	}
	want := []struct {
		accepted bool
		owner    string
		gen      uint64
		reason   string
	}{
		{true, "executive", 1, `"logger" held the port at generation 0, so it passes to "executive"`},
		{false, "executive", 1, `stale or unauthorized handoff: "logger" does not hold the port, "executive" does`},
		{true, "fortran", 2, `"executive" held the port at generation 1, so it passes to "fortran"`},
		{false, "fortran", 2, "stale or unauthorized handoff: the attempt names no receiving process"},
	}
	if len(got.Steps) != len(want) {
		t.Fatalf("got %d steps, want %d", len(got.Steps), len(want))
	}
	for i, w := range want {
		step := got.Steps[i]
		if step.Attempt != i+1 || step.Accepted != w.accepted || step.OwnerAfter != w.owner || step.GenerationAfter != w.gen || step.Reason != w.reason {
			t.Fatalf("step %d = %+v; want accepted %t, %q at %d, reason %q", i+1, step, w.accepted, w.owner, w.gen, w.reason)
		}
	}
	if got.Accepted != 2 || got.Refused != 2 || got.FinalOwner != "fortran" || got.FinalGeneration != 2 {
		t.Fatalf("totals wrong: %+v", got)
	}
}

// A refused attempt must leave the port exactly where it was.
func TestRefusalChangesNothing(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{{
		Name:     "stale",
		Owner:    "a",
		Handoffs: []Handoff{{Actor: "b", Next: "c", Generation: 0}, {Actor: "a", Next: "c", Generation: 9}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Results[0]
	for _, step := range got.Steps {
		if step.Accepted || step.OwnerAfter != "a" || step.GenerationAfter != 0 {
			t.Fatalf("a refused attempt moved the port: %+v", step)
		}
	}
	if got.FinalOwner != "a" || got.FinalGeneration != 0 || got.Refused != 2 {
		t.Fatalf("port did not survive untouched: %+v", got)
	}
}

func TestPlanRunsEveryCaseIndependently(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{Name: "moves", Owner: "a", Handoffs: []Handoff{{Actor: "a", Next: "b", Generation: 0}}},
		{Name: "held by nobody", Handoffs: []Handoff{{Actor: "a", Next: "b", Generation: 0}}},
		{Name: "exhausted", Owner: "a", Generation: ^uint64(0), Handoffs: []Handoff{{Actor: "a", Next: "b", Generation: ^uint64(0)}}},
		{Name: "moves again", Owner: "a", Handoffs: []Handoff{{Actor: "a", Next: "b", Generation: 0}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		owner    string
		gen      uint64
		rejected bool
	}{
		{"b", 1, false},
		{"", 0, true},
		{"a", ^uint64(0), false},
		{"b", 1, false},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if got.FinalOwner != w.owner || got.FinalGeneration != w.gen || (got.Error != "") != w.rejected {
			t.Fatalf("result %d = %+v; want %q at %d, rejected %t", i, got, w.owner, w.gen, w.rejected)
		}
	}
	if report.Results[1].Steps == nil || len(report.Results[1].Steps) != 0 {
		t.Fatalf("a rejected case must report no steps, got %v", report.Results[1].Steps)
	}
}

// Field-level trouble is recorded on the case, not raised as a run failure.
func TestPlanRecordsCaseLevelRejections(t *testing.T) {
	many := make([]Handoff, 51)
	for i := range many {
		many[i] = Handoff{Actor: "a", Next: "b"}
	}
	for name, c := range map[string]Case{
		"blank owner":        {Name: "x", Handoffs: []Handoff{{Actor: "a", Next: "b"}}},
		"over-long owner":    {Name: "x", Owner: strings.Repeat("o", 101), Handoffs: []Handoff{{Actor: "a", Next: "b"}}},
		"no handoffs":        {Name: "x", Owner: "a"},
		"too many handoffs":  {Name: "x", Owner: "a", Handoffs: many},
		"over-long actor":    {Name: "x", Owner: "a", Handoffs: []Handoff{{Actor: strings.Repeat("a", 101), Next: "b"}}},
		"over-long receiver": {Name: "x", Owner: "a", Handoffs: []Handoff{{Actor: "a", Next: strings.Repeat("b", 101)}}},
	} {
		report, err := plan(Scenario{Cases: []Case{c}})
		if err != nil {
			t.Fatalf("%s failed the whole run instead of its own case: %v", name, err)
		}
		if report.Results[0].Error == "" {
			t.Fatalf("%s was accepted", name)
		}
	}
	ok := Case{Name: "x", Owner: strings.Repeat("o", 100), Handoffs: make([]Handoff, 50)}
	report, err := plan(Scenario{Cases: []Case{ok}})
	if err != nil || report.Results[0].Error != "" {
		t.Fatalf("rejected a case at the limits: %v / %q", err, report.Results[0].Error)
	}
}

// A malformed envelope fails the run.
func TestPlanRejectsInvalidScenarios(t *testing.T) {
	one := []Handoff{{Actor: "a", Next: "b"}}
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: string(rune('a' + i)), Owner: "a", Handoffs: one}
	}
	for name, cases := range map[string][]Case{
		"empty case list": nil,
		"no cases at all": {},
		"far too many":    many,
		"blank name":      {{Owner: "a", Handoffs: one}},
		"whitespace name": {{Name: "   ", Owner: "a", Handoffs: one}},
		"untrimmed name":  {{Name: " port ", Owner: "a", Handoffs: one}},
		"over-long name":  {{Name: strings.Repeat("x", 101), Owner: "a", Handoffs: one}},
		"duplicate names": {{Name: "port", Owner: "a", Handoffs: one}, {Name: "port", Owner: "b", Handoffs: one}},
		"bad second row":  {{Name: "port", Owner: "a", Handoffs: one}, {Name: "", Owner: "b", Handoffs: one}},
	} {
		if _, err := plan(Scenario{Cases: cases}); err == nil {
			t.Fatalf("accepted invalid scenario: %s", name)
		}
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100), Owner: "a", Handoffs: one}}}); err != nil {
		t.Fatalf("rejected a valid 100-byte case name: %v", err)
	}
	if _, err := plan(Scenario{Cases: many[:20]}); err != nil {
		t.Fatalf("rejected twenty cases: %v", err)
	}
}
