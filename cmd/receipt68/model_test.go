package main

import (
	"strings"
	"testing"
)

// run1 traces one event sequence through plan, the way the CLI does, and
// returns the single result.
func run1(t *testing.T, seq ...string) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Events: seq}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestFormerlyHardcodedSequence pins the one case that main() used to hold in
// source: send, repeat, cease. Supplied through the new input it must still
// end with no message retained, the connection paused and two attempts spent.
func TestFormerlyHardcodedSequence(t *testing.T) {
	got := run1(t, "send", "repeat", "cease")
	if got.Final != (State{Pending: false, Paused: true, Attempts: 2}) {
		t.Fatalf("final state %+v, want {false true 2}", got.Final)
	}
	if got.Accepted != 3 || got.Refused != 0 || got.Error != "" {
		t.Fatalf("%+v", got)
	}
	for i, want := range []State{{Pending: true, Attempts: 1}, {Pending: true, Attempts: 2}, {Paused: true, Attempts: 2}} {
		if got.Steps[i].State != want {
			t.Fatalf("step %d state %+v, want %+v", i+1, got.Steps[i].State, want)
		}
	}
}

func TestSequences(t *testing.T) {
	for _, tc := range []struct {
		name            string
		events          []string
		final           State
		accepted        int
		refusals        map[int]string
		finalStatusWord string
	}{
		{
			name: "pause then resume with CONTINUE", // was TestLifecycle's tail
			// A send while paused is refused and leaves the state alone.
			events:          []string{"send", "repeat", "cease", "send", "continue"},
			final:           State{Attempts: 2},
			accepted:        4,
			refusals:        map[int]string{4: "cannot send"},
			finalStatusWord: "idle",
		},
		{
			name:            "retry budget exhausted", // was TestBudget
			events:          []string{"send", "timeout", "repeat", "timeout"},
			final:           State{Pending: true, Attempts: 3},
			accepted:        3,
			refusals:        map[int]string{4: "retry budget exhausted"},
			finalStatusWord: "awaiting",
		},
		{
			name:            "a CEASE with nothing outstanding is not a legal move",
			events:          []string{"cease"},
			final:           State{},
			accepted:        0,
			refusals:        map[int]string{1: "unexpected acknowledgment"},
			finalStatusWord: "idle",
		},
		{
			name:            "repeat with nothing retained",
			events:          []string{"repeat"},
			refusals:        map[int]string{1: "nothing retained"},
			finalStatusWord: "idle",
		},
		{
			name:            "timeout with nothing retained",
			events:          []string{"timeout"},
			refusals:        map[int]string{1: "nothing retained"},
			finalStatusWord: "idle",
		},
		{
			name:            "an acknowledgment nobody asked for",
			events:          []string{"continue"},
			refusals:        map[int]string{1: "unexpected acknowledgment"},
			finalStatusWord: "idle",
		},
		{
			name:            "CONTINUE releases a paused connection",
			events:          []string{"send", "cease", "continue"},
			final:           State{Attempts: 1},
			accepted:        3,
			finalStatusWord: "idle",
		},
		{
			name:            "budget is spent by sends as well as repeats",
			events:          []string{"send", "continue", "send", "continue", "send", "repeat"},
			final:           State{Pending: true, Attempts: 3},
			accepted:        5,
			refusals:        map[int]string{6: "retry budget exhausted"},
			finalStatusWord: "awaiting",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := run1(t, tc.events...)
			if got.Final != tc.final {
				t.Fatalf("final state %+v, want %+v", got.Final, tc.final)
			}
			if got.Accepted != tc.accepted || got.Refused != len(tc.refusals) {
				t.Fatalf("accepted %d refused %d, want %d and %d", got.Accepted, got.Refused, tc.accepted, len(tc.refusals))
			}
			if len(got.Steps) != len(tc.events) {
				t.Fatalf("%d steps for %d events", len(got.Steps), len(tc.events))
			}
			for i, step := range got.Steps {
				want, refused := tc.refusals[i+1]
				if step.Accepted == refused {
					t.Fatalf("step %d accepted=%v", i+1, step.Accepted)
				}
				if step.Refusal != want {
					t.Fatalf("step %d refusal %q, want %q", i+1, step.Refusal, want)
				}
				// A refused event must leave the state exactly as the previous
				// step left it.
				if refused && i > 0 && step.State != got.Steps[i-1].State {
					t.Fatalf("step %d mutated state on refusal: %+v", i+1, step.State)
				}
				if refused && i == 0 && step.State != (State{}) {
					t.Fatalf("step 1 mutated state on refusal: %+v", step.State)
				}
			}
			if !strings.Contains(got.Final.Status(), tc.finalStatusWord) {
				t.Fatalf("status %q lacks %q", got.Final.Status(), tc.finalStatusWord)
			}
		})
	}
}

// TestApplyRejectsUnknownEventWithoutMutating keeps the original lab's
// assertion that an unrecognised event errors and changes nothing.
func TestApplyRejectsUnknownEventWithoutMutating(t *testing.T) {
	s := State{}
	if err := s.Apply("bogus"); err == nil || err.Error() != "unknown event" {
		t.Fatalf("Apply(bogus) = %v", err)
	}
	if s != (State{}) {
		t.Fatalf("mutated state: %+v", s)
	}
}

func TestCaseRejections(t *testing.T) {
	long := make([]string, maxEvents+1)
	for i := range long {
		long[i] = "timeout"
	}
	for _, tc := range []struct {
		name   string
		events []string
		want   string
	}{
		{"no events", nil, "lists no events"},
		{"too many events", long, "exceeds the 50 event limit"},
		{"unknown event", []string{"send", "resume"}, `step 2 names "resume"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := run1(t, tc.events...)
			if !strings.Contains(got.Error, tc.want) {
				t.Fatalf("error %q lacks %q", got.Error, tc.want)
			}
			if len(got.Steps) != 0 || got.Final != (State{}) || got.Accepted != 0 || got.Refused != 0 {
				t.Fatalf("rejected case still reported work: %+v", got)
			}
		})
	}
	// The event limit itself must still run.
	if got := run1(t, long[:maxEvents]...); got.Error != "" || len(got.Steps) != maxEvents {
		t.Fatalf("refused a case at the limit: %+v", got.Error)
	}
}

func TestScenarioEnvelopeRejections(t *testing.T) {
	ok := Case{Name: "case", Events: []string{"send"}}
	for _, tc := range []struct {
		name  string
		cases []Case
		want  string
	}{
		{"empty case list", nil, "between 1 and 20 cases, got 0"},
		{"too many cases", make([]Case, 21), "between 1 and 20 cases, got 21"},
		{"blank name", []Case{{Name: "", Events: []string{"send"}}}, "blank, untrimmed or over-long name"},
		{"untrimmed name", []Case{{Name: " case", Events: []string{"send"}}}, "blank, untrimmed or over-long name"},
		{"over-long name", []Case{{Name: strings.Repeat("x", 101), Events: []string{"send"}}}, "blank, untrimmed or over-long name"},
		{"duplicate name", []Case{ok, ok}, `repeats the name "case"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := plan(Scenario{Cases: tc.cases})
			if err == nil {
				t.Fatal("accepted an invalid scenario")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q lacks %q", err, tc.want)
			}
		})
	}
}

// TestCasesAreIndependent checks that one case's connection does not leak into
// the next, so the same sequence may appear more than once in a scenario.
func TestCasesAreIndependent(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Events: []string{"send", "cease"}},
		{Name: "second", Events: []string{"send", "continue"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Results[0].Final != (State{Paused: true, Attempts: 1}) || r.Results[1].Final != (State{Attempts: 1}) {
		t.Fatalf("%+v", r.Results)
	}
}

func TestLegendCoversEveryModelledEvent(t *testing.T) {
	for _, e := range events {
		if label(e.Event) != e.Label {
			t.Fatalf("label(%q) = %q", e.Event, label(e.Event))
		}
		s := State{Pending: true}
		if err := s.Apply(e.Event); err != nil && err == errUnknownEvent {
			t.Fatalf("legend lists %q but the machine does not model it", e.Event)
		}
	}
	if len(events) != 5 {
		t.Fatalf("legend lists %d events, want 5", len(events))
	}
}
