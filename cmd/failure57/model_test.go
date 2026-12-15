package main

import (
	"strings"
	"testing"
)

func TestClassifyPrecedence(t *testing.T) {
	for _, c := range []struct {
		name                    string
		valid, capacity, accept bool
		kind                    string
		retry                   bool
	}{
		{"nothing is true", false, false, false, "protocol-error", false},
		{"malformed outranks overflow", false, true, true, "protocol-error", false},
		{"overflow outranks refusal", true, false, false, "resource-overflow", true},
		{"overflow with an accepting process", true, false, true, "resource-overflow", true},
		{"refused with resources to spare", true, true, false, "refused", false},
		{"everything in order", true, true, true, "accepted", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := classify(c.valid, c.capacity, c.accept)
			if got.Kind != c.kind || got.Retry != c.retry {
				t.Errorf("classify(%v,%v,%v) = %+v, want %s/%v", c.valid, c.capacity, c.accept, got, c.kind, c.retry)
			}
		})
	}
}

func TestBackoffBudget(t *testing.T) {
	for _, c := range []struct {
		attempt int
		delay   int
	}{{0, 1}, {1, 2}, {2, 4}, {3, 8}, {4, 16}, {5, 32}, {6, 64}} {
		delay, err := backoff(c.attempt)
		if err != nil || delay != c.delay {
			t.Errorf("backoff(%d) = %d, %v; want %d, nil", c.attempt, delay, err, c.delay)
		}
	}
	for _, attempt := range []int{-1, 7, 8, 100} {
		if delay, err := backoff(attempt); err == nil || delay != 0 {
			t.Errorf("backoff(%d) = %d, %v; want 0 and an error", attempt, delay, err)
		}
	}
}

func one(t *testing.T, c Case) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{c}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r.Results[0]
}

func TestPlanComputesEachOutcome(t *testing.T) {
	for _, c := range []struct {
		in    Case
		kind  string
		retry bool
		delay int // -1 when no delay is expected
		note  string
	}{
		// The case main() used to hardcode: classify(true, false, true).
		{Case{Name: "hardcoded", Valid: true, Capacity: false, Accepted: true}, "resource-overflow", true, 1, ""},
		{Case{Name: "third retry", Valid: true, Capacity: false, Accepted: true, Attempt: 3}, "resource-overflow", true, 8, ""},
		{Case{Name: "last of the budget", Valid: true, Capacity: false, Accepted: true, Attempt: 6}, "resource-overflow", true, 64, ""},
		{Case{Name: "budget spent", Valid: true, Capacity: false, Accepted: true, Attempt: 7}, "resource-overflow", true, -1, "retry budget exhausted"},
		{Case{Name: "broken ncp", Attempt: 3}, "protocol-error", false, -1, ""},
		{Case{Name: "refused", Valid: true, Capacity: true, Attempt: 3}, "refused", false, -1, ""},
		{Case{Name: "accepted", Valid: true, Capacity: true, Accepted: true, Attempt: 3}, "accepted", false, -1, ""},
	} {
		t.Run(c.in.Name, func(t *testing.T) {
			got := one(t, c.in)
			if got.Kind != c.kind || got.Retry != c.retry || got.Note != c.note {
				t.Errorf("got %s/%v note %q, want %s/%v note %q", got.Kind, got.Retry, got.Note, c.kind, c.retry, c.note)
			}
			switch {
			case c.delay < 0 && got.Delay != nil:
				t.Errorf("invented a delay of %d", *got.Delay)
			case c.delay >= 0 && (got.Delay == nil || *got.Delay != c.delay):
				t.Errorf("delay = %v, want %d", got.Delay, c.delay)
			}
			if got.Attempt != c.in.Attempt || got.Valid != c.in.Valid || got.Capacity != c.in.Capacity || got.Accepted != c.in.Accepted {
				t.Errorf("result does not echo its input: %+v", got)
			}
		})
	}
}

// A non-retryable outcome and an exhausted budget must not read as a zero delay.
func TestDelayText(t *testing.T) {
	delay := 16
	for _, c := range []struct {
		in   Result
		want string
	}{
		{Result{Delay: &delay}, "16"},
		{Result{Note: "retry budget exhausted"}, "retry budget exhausted"},
		{Result{}, "no retry"},
	} {
		if got := c.in.DelayText(); got != c.want {
			t.Errorf("DelayText() = %q, want %q", got, c.want)
		}
	}
}

func TestPlanRejectsBadScenarios(t *testing.T) {
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: strings.Repeat("x", i+1), Valid: true}
	}
	for _, c := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", []Case{}},
		{"nil cases", nil},
		{"too many cases", many},
		{"blank name", []Case{{Name: " "}}},
		{"empty name", []Case{{Name: ""}}},
		{"untrimmed name", []Case{{Name: " padded"}}},
		{"overlong name", []Case{{Name: strings.Repeat("n", 101)}}},
		{"duplicate names", []Case{{Name: "same"}, {Name: "same"}}},
		{"negative attempt", []Case{{Name: "a", Attempt: -1}}},
		{"attempt beyond the bound", []Case{{Name: "a", Attempt: 21}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: c.cases}); err == nil {
				t.Error("expected an error")
			}
		})
	}
	// An attempt inside the input bound but past the budget is an outcome, not a rejection.
	if got := one(t, Case{Name: "a", Valid: true, Attempt: 20}); got.Note != "retry budget exhausted" {
		t.Errorf("note = %q", got.Note)
	}
}

func TestPlanKeepsCasesIndependentAndOrdered(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Valid: true, Capacity: false, Accepted: true, Attempt: 2},
		{Name: "second", Valid: true, Capacity: true, Accepted: true},
	}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(r.Results) != 2 || r.Results[0].Name != "first" || r.Results[1].Name != "second" {
		t.Fatalf("results = %+v", r.Results)
	}
	if r.Results[0].Delay == nil || *r.Results[0].Delay != 4 || r.Results[1].Delay != nil {
		t.Errorf("one case leaked into the other: %+v", r.Results)
	}
}
