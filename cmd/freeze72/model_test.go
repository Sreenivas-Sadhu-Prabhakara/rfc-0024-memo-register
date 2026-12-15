package main

import (
	"fmt"
	"strings"
	"testing"
)

func one(t *testing.T, kind string, frozen bool) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Kind: kind, Frozen: frozen}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestEfficiencyOnlyChangeUnderFreezeDefers pins the case the pre-upgrade lab
// hardcoded in main: triage("efficiency", true) answered "defer", and it must
// still answer "defer" now that the same case arrives as input.
func TestEfficiencyOnlyChangeUnderFreezeDefers(t *testing.T) {
	got, err := triage("efficiency", true)
	if err != nil || got != "defer" {
		t.Fatalf("triage(efficiency, frozen) = %q, %v; want defer", got, err)
	}
	if r := one(t, "efficiency", true); r.Disposition != "defer" || r.Error != "" {
		t.Fatalf("through the scenario input: %+v", r)
	}
}

func TestTriage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   string
		frozen bool
		want   string
	}{
		{"efficiency deferred under the freeze", "efficiency", true, "defer"},
		{"ease deferred under the freeze", "ease", true, "defer"},
		{"efficiency reviewed once the freeze lifts", "efficiency", false, "review"},
		{"ease reviewed once the freeze lifts", "ease", false, "review"},
		{"major design problem is the exception", "major-design", true, "review-exception"},
		{"major design problem outside the freeze", "major-design", false, "review-exception"},
		{"extension stays invited", "extension", true, "review-extension"},
		{"extension outside the freeze", "extension", false, "review-extension"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := triage(tc.kind, tc.frozen)
			if err != nil || got != tc.want {
				t.Fatalf("triage(%q, %v) = %q, %v; want %q", tc.kind, tc.frozen, got, err, tc.want)
			}
			r := one(t, tc.kind, tc.frozen)
			if r.Disposition != tc.want || r.Error != "" || r.Kind != tc.kind || r.Frozen != tc.frozen {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// TestRejectedChangeTypes keeps the rejection the pre-upgrade test covered.
func TestRejectedChangeTypes(t *testing.T) {
	for _, tc := range []struct{ name, kind string }{
		{"a type RFC 72 does not name", "unknown"},
		{"a blank type", ""},
		{"a near miss on a known type", "efficiency "},
		{"a type differing only in case", "Efficiency"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, frozen := range []bool{true, false} {
				if _, err := triage(tc.kind, frozen); err == nil || err.Error() != "unknown change type" {
					t.Fatalf("triage(%q, %v) = %v; want unknown change type", tc.kind, frozen, err)
				}
				// A refused type is reported in place, not as a run failure.
				r := one(t, tc.kind, frozen)
				if r.Error != "unknown change type" || r.Disposition != "" {
					t.Fatalf("%+v", r)
				}
			}
		})
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Kind: "efficiency", Frozen: true},
		{Name: "second", Kind: "nonsense", Frozen: true},
		{Name: "third", Kind: "efficiency", Frozen: false},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Disposition != "defer" || r.Results[0].Error != "" {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "unknown change type" || r.Results[1].Disposition != "" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A refused case must not change how a later case is triaged.
	if r.Results[2].Disposition != "review" || r.Results[2].Error != "" {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: "", Kind: "efficiency"}}},
		{"untrimmed name", []Case{{Name: " x", Kind: "efficiency"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101), Kind: "efficiency"}}},
		{"duplicate names", []Case{{Name: "x", Kind: "efficiency"}, {Name: "x", Kind: "ease"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: fmt.Sprintf("case %d", i), Kind: "extension"}
	}
	if _, err := plan(Scenario{Cases: twenty}); err != nil {
		t.Fatalf("20 cases must be accepted: %v", err)
	}
}
