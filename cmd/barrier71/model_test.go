package main

import (
	"strings"
	"testing"
)

func one(t *testing.T, c Case) Result {
	t.Helper()
	report, err := plan(Scenario{Cases: []Case{c}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 1 {
		t.Fatalf("got %d results, want 1", len(report.Results))
	}
	return report.Results[0]
}

// TestFormerlyHardcodedSequence pins the case that used to be hardcoded in
// main(): a link whose sending host is waiting for a RFNM, driven through
// error, rfnm, ret, allocate. Its answer must not have changed.
func TestFormerlyHardcodedSequence(t *testing.T) {
	got := one(t, Case{Name: "shipped", Outstanding: true, Events: []string{"error", "rfnm", "ret", "allocate"}})
	if got.Error != "" || got.Rejected != 0 || !got.Reallocated {
		t.Fatalf("shipped sequence was not admitted in full: %+v", got)
	}
	if *got.Final != (Recovery{Draining: false, Outstanding: false, Returned: false}) {
		t.Fatalf("final state = %+v, want all three false", *got.Final)
	}
	want := []Recovery{
		{Draining: true, Outstanding: true},
		{Draining: true},
		{Draining: true, Returned: true},
		{},
	}
	for i, w := range want {
		if got.Steps[i].Recovery != w {
			t.Fatalf("step %d state = %+v, want %+v", i+1, got.Steps[i].Recovery, w)
		}
		if got.Steps[i].Error != "" {
			t.Fatalf("step %d refused: %s", i+1, got.Steps[i].Error)
		}
	}
}

// TestBarrierBoundary covers the step at which the barrier releases, the step
// immediately before it, and events offered out of order or repeated.
func TestBarrierBoundary(t *testing.T) {
	for _, tc := range []struct {
		name     string
		kase     Case
		refused  map[int]string // step index -> expected error
		final    Recovery
		realloc  bool
		rejected int
	}{
		{
			name:     "ALL refused before the RET, admitted after it",
			kase:     Case{Name: "boundary", Outstanding: true, Events: []string{"error", "rfnm", "allocate", "ret", "allocate"}},
			refused:  map[int]string{3: "barrier incomplete"},
			final:    Recovery{},
			realloc:  true,
			rejected: 1,
		},
		{
			name:     "RET refused while the RFNM is still outstanding",
			kase:     Case{Name: "early ret", Outstanding: true, Events: []string{"error", "ret"}},
			refused:  map[int]string{2: "not clear"},
			final:    Recovery{Draining: true, Outstanding: true},
			rejected: 1,
		},
		{
			name:     "no RFNM outstanding: the RET goes back at once",
			kase:     Case{Name: "immediate ret", Events: []string{"error", "ret", "allocate"}},
			final:    Recovery{},
			realloc:  true,
			rejected: 0,
		},
		{
			name:     "a repeated input error on a draining link",
			kase:     Case{Name: "repeat error", Events: []string{"error", "error"}},
			refused:  map[int]string{2: "already draining"},
			final:    Recovery{Draining: true},
			rejected: 1,
		},
		{
			name:     "a RFNM with nothing outstanding",
			kase:     Case{Name: "spurious rfnm", Events: []string{"error", "rfnm"}},
			refused:  map[int]string{2: "no outstanding message"},
			final:    Recovery{Draining: true},
			rejected: 1,
		},
		{
			name:     "RET and ALL before any input error",
			kase:     Case{Name: "no error yet", Events: []string{"ret", "allocate"}},
			refused:  map[int]string{1: "not clear", 2: "barrier incomplete"},
			final:    Recovery{},
			rejected: 2,
		},
		{
			name:     "an unknown event name",
			kase:     Case{Name: "unknown", Events: []string{"error", "gvb"}},
			refused:  map[int]string{2: "unknown event"},
			final:    Recovery{Draining: true},
			rejected: 1,
		},
		{
			name:     "a second ALL after the barrier has already released",
			kase:     Case{Name: "second all", Events: []string{"error", "ret", "allocate", "allocate"}},
			refused:  map[int]string{4: "barrier incomplete"},
			final:    Recovery{},
			realloc:  true,
			rejected: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := one(t, tc.kase)
			if got.Error != "" {
				t.Fatalf("case rejected: %s", got.Error)
			}
			if *got.Final != tc.final || got.Reallocated != tc.realloc || got.Rejected != tc.rejected {
				t.Fatalf("final %+v realloc %v rejected %d; want %+v %v %d", *got.Final, got.Reallocated, got.Rejected, tc.final, tc.realloc, tc.rejected)
			}
			for i, step := range got.Steps {
				want, refused := tc.refused[i+1]
				if (step.Error != "") != refused || step.Error != want && refused {
					t.Fatalf("step %d error = %q, want %q", i+1, step.Error, want)
				}
			}
		})
	}
}

// TestRefusedEventLeavesStateUntouched is the old test's core assertion: a
// refused event must not move the link's state at all.
func TestRefusedEventLeavesStateUntouched(t *testing.T) {
	got := one(t, Case{Name: "untouched", Outstanding: true, Events: []string{"error", "ret", "allocate", "rfnm"}})
	after := Recovery{Draining: true, Outstanding: true}
	if got.Steps[1].Recovery != after || got.Steps[2].Recovery != after {
		t.Fatalf("a refused event moved the state: %+v", got.Steps)
	}
	if got.Steps[3].Recovery != (Recovery{Draining: true}) {
		t.Fatalf("the RFNM did not clear the outstanding flag: %+v", got.Steps[3])
	}
}

func TestPerCaseRejectionsAreRecordedNotFatal(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kase  Case
		error string
	}{
		{"empty event list", Case{Name: "empty", Events: []string{}}, "no events"},
		{"nil event list", Case{Name: "nil"}, "no events"},
		{"far too many events", Case{Name: "flood", Events: make([]string, maxEvents+1)}, "exceeds the 50 event limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := one(t, tc.kase)
			if !strings.Contains(got.Error, tc.error) {
				t.Fatalf("error = %q, want it to mention %q", got.Error, tc.error)
			}
			if got.Final != nil || got.Steps != nil || got.Reallocated {
				t.Fatalf("a rejected case reported a state: %+v", got)
			}
		})
	}
	// A rejected case must not stop the cases around it.
	report, err := plan(Scenario{Cases: []Case{
		{Name: "bad", Events: nil},
		{Name: "good", Outstanding: true, Events: []string{"error", "rfnm", "ret", "allocate"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Results[0].Error == "" || report.Results[1].Error != "" || !report.Results[1].Reallocated {
		t.Fatalf("a per-case rejection leaked into its neighbour: %+v", report.Results)
	}
}

func TestScenarioRejections(t *testing.T) {
	good := Case{Name: "ok", Events: []string{"error"}}
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"empty case list", nil},
		{"no cases at all", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank case name", []Case{{Name: "", Events: []string{"error"}}}},
		{"whitespace case name", []Case{{Name: " ", Events: []string{"error"}}}},
		{"untrimmed case name", []Case{{Name: " link ", Events: []string{"error"}}}},
		{"over-long case name", []Case{{Name: strings.Repeat("x", 101), Events: []string{"error"}}}},
		{"duplicate case names", []Case{good, good}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
	if _, err := plan(Scenario{Cases: make([]Case, 20)}); err == nil {
		t.Fatal("20 cases should fail on the blank name, not the count")
	} else if !strings.Contains(err.Error(), "name") {
		t.Fatalf("20 cases rejected for the wrong reason: %v", err)
	}
}

func TestEveryEventHasAMeaning(t *testing.T) {
	got := one(t, Case{Name: "meanings", Outstanding: true, Events: []string{"error", "rfnm", "ret", "allocate"}})
	if refused := (Step{Event: "ret", Error: "not clear"}); !strings.Contains(refused.Meaning(), "not clear") {
		t.Fatalf("a refused step hides its reason: %q", refused.Meaning())
	}
	for _, step := range got.Steps {
		if step.Meaning() == "" {
			t.Fatalf("event %q has no plain-language meaning", step.Event)
		}
	}
}
