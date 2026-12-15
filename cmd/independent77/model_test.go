package main

import (
	"strings"
	"testing"
)

func one(t *testing.T, e Evidence) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Evidence: e}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestFormerlyHardcodedCase pins the input that used to be written into
// main(): Evidence{"team-a", "team-b", true} audited to true. Supplied
// through the new scenario input it must still audit to true.
func TestFormerlyHardcodedCase(t *testing.T) {
	e := Evidence{"team-a", "team-b", true}
	accepted, err := audit(e)
	if err != nil || !accepted {
		t.Fatalf("audit(%+v) = %v, %v; want true, nil", e, accepted, err)
	}
	row := one(t, e)
	if row.Error != "" || !row.Accepted || !row.Independent || !row.Passed {
		t.Fatalf("%+v", row)
	}
	if row.Verdict() != "Counted as independent test evidence" {
		t.Fatalf("verdict %q", row.Verdict())
	}
}

func TestAudit(t *testing.T) {
	for _, tc := range []struct {
		name        string
		in          Evidence
		accepted    bool
		independent bool
		verdict     string
	}{
		{
			name:        "distinct groups and a passing review",
			in:          Evidence{"a", "b", true},
			accepted:    true,
			independent: true,
			verdict:     "Counted as independent test evidence",
		},
		{
			name:    "self-review with a passing result is not independent",
			in:      Evidence{"a", "a", true},
			verdict: "Not counted: the same group built and reviewed",
		},
		{
			name:        "independent review that did not pass",
			in:          Evidence{"a", "b", false},
			independent: true,
			verdict:     "Not counted: the review is not recorded as passing",
		},
		{
			name:    "self-review that did not pass fails both halves",
			in:      Evidence{"a", "a", false},
			verdict: "Not counted: the same group built and reviewed",
		},
		{
			name:        "labels differing only by case are distinct groups",
			in:          Evidence{"RAND", "rand", true},
			accepted:    true,
			independent: true,
			verdict:     "Counted as independent test evidence",
		},
		{
			name:        "a 100 byte label is accepted",
			in:          Evidence{strings.Repeat("x", 100), "b", true},
			accepted:    true,
			independent: true,
			verdict:     "Counted as independent test evidence",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accepted, err := audit(tc.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if accepted != tc.accepted {
				t.Fatalf("audit = %v, want %v", accepted, tc.accepted)
			}
			row := one(t, tc.in)
			if row.Error != "" || row.Accepted != tc.accepted || row.Independent != tc.independent ||
				row.Passed != tc.in.Passed || row.Builder != tc.in.Builder || row.Reviewer != tc.in.Reviewer {
				t.Fatalf("%+v", row)
			}
			if row.Verdict() != tc.verdict {
				t.Fatalf("verdict %q, want %q", row.Verdict(), tc.verdict)
			}
		})
	}
}

// TestRefusedEntries keeps the rejection the pre-upgrade test covered, the
// empty Evidence, and adds the label bounds the register needs.
func TestRefusedEntries(t *testing.T) {
	const bounds = "group label must be trimmed and at most 100 bytes"
	for _, tc := range []struct {
		name string
		in   Evidence
		want string
	}{
		{"no identities at all", Evidence{}, "missing identity"},
		{"no builder", Evidence{"", "b", true}, "missing identity"},
		{"no reviewer", Evidence{"a", "", true}, "missing identity"},
		{"untrimmed builder", Evidence{" a", "b", true}, bounds},
		{"untrimmed reviewer", Evidence{"a", "b ", true}, bounds},
		{"overlong builder", Evidence{strings.Repeat("x", 101), "b", true}, bounds},
		{"overlong reviewer", Evidence{"a", strings.Repeat("x", 101), true}, bounds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accepted, err := audit(tc.in)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if accepted {
				t.Fatal("a refused entry must not be accepted")
			}
			// A refused entry is reported in place, not as a run failure.
			row := one(t, tc.in)
			if row.Error != tc.want || row.Accepted || row.Independent {
				t.Fatalf("%+v", row)
			}
		})
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Evidence: Evidence{"a", "b", true}},
		{Name: "second", Evidence: Evidence{"a", "", true}},
		{Name: "third", Evidence: Evidence{"a", "a", true}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if !r.Results[0].Accepted {
		t.Fatalf("%+v", r.Results[0])
	}
	// A refused entry must not stop the cases after it being audited.
	if r.Results[1].Error != "missing identity" {
		t.Fatalf("%+v", r.Results[1])
	}
	if r.Results[2].Error != "" || r.Results[2].Accepted || r.Results[2].Independent {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"untrimmed name", []Case{{Name: " x"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate names", []Case{{Name: "x"}, {Name: "x"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100), Evidence: Evidence{"a", "b", true}}}}); err != nil {
		t.Fatalf("a 100 byte case name must be accepted: %v", err)
	}
}
