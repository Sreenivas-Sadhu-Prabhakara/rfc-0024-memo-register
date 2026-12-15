package main

import (
	"fmt"
	"strings"
	"testing"
)

func one(t *testing.T, topics ...string) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Topics: topics}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestFormerlyHardcodedCase pins the input that used to be compiled into
// main(): the notice's first two topics, with the other two reported missing.
func TestFormerlyHardcodedCase(t *testing.T) {
	gaps, err := missing([]string{"accounting", "documentation"})
	if err != nil {
		t.Fatal(err)
	}
	if len(gaps) != 2 || gaps[0] != "messaging" || gaps[1] != "access" {
		t.Fatalf("got %v, want [messaging access]", gaps)
	}
	// The same input supplied through the new Scenario must agree.
	r := one(t, "accounting", "documentation")
	if r.Error != "" || len(r.Missing) != 2 || r.Missing[0] != "messaging" || r.Missing[1] != "access" || len(r.Extra) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCoverageAndGaps(t *testing.T) {
	for _, tc := range []struct {
		name    string
		in      []string
		gaps    []string
		extra   []string
		covered []bool
	}{
		{
			name:    "the notice's first two topics",
			in:      []string{"accounting", "documentation"},
			gaps:    []string{"messaging", "access"},
			extra:   []string{},
			covered: []bool{true, true, false, false},
		},
		{
			name:    "empty agenda omits all four",
			in:      []string{},
			gaps:    []string{"accounting", "documentation", "messaging", "access"},
			extra:   []string{},
			covered: []bool{false, false, false, false},
		},
		{
			name:    "all four covered",
			in:      []string{"access", "messaging", "documentation", "accounting"},
			gaps:    []string{},
			extra:   []string{},
			covered: []bool{true, true, true, true},
		},
		{
			name:    "topics raised beyond the four are allowed",
			in:      []string{"accounting", "documentation", "messaging", "access", "hotel room size"},
			gaps:    []string{},
			extra:   []string{"hotel room size"},
			covered: []bool{true, true, true, true},
		},
		{
			name:    "an extra topic does not substitute for a missing one",
			in:      []string{"accounting", "subsidiary meetings"},
			gaps:    []string{"documentation", "messaging", "access"},
			extra:   []string{"subsidiary meetings"},
			covered: []bool{true, false, false, false},
		},
		{
			name:    "gaps keep the order the notice lists them in",
			in:      []string{"messaging"},
			gaps:    []string{"accounting", "documentation", "access"},
			extra:   []string{},
			covered: []bool{false, false, true, false},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gaps, err := missing(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(gaps, ",") != strings.Join(tc.gaps, ",") {
				t.Fatalf("missing() = %v, want %v", gaps, tc.gaps)
			}
			r := one(t, tc.in...)
			if r.Error != "" {
				t.Fatalf("unexpected rejection: %s", r.Error)
			}
			if strings.Join(r.Missing, ",") != strings.Join(tc.gaps, ",") {
				t.Fatalf("Missing = %v, want %v", r.Missing, tc.gaps)
			}
			if strings.Join(r.Extra, ",") != strings.Join(tc.extra, ",") {
				t.Fatalf("Extra = %v, want %v", r.Extra, tc.extra)
			}
			if len(r.Coverage) != 4 {
				t.Fatalf("want 4 coverage rows, got %d", len(r.Coverage))
			}
			for i, c := range r.Coverage {
				if c.Label != agenda[i].Label || c.Topic != agenda[i].Topic || c.Description != agenda[i].Description {
					t.Fatalf("coverage row %d: %+v", i, c)
				}
				if c.Covered != tc.covered[i] {
					t.Fatalf("coverage row %d covered = %v, want %v", i, c.Covered, tc.covered[i])
				}
			}
		})
	}
}

// TestRejectedAgendas keeps every rejection the pre-upgrade test covered.
func TestRejectedAgendas(t *testing.T) {
	hundredAndOne := make([]string, 101)
	for i := range hundredAndOne {
		hundredAndOne[i] = fmt.Sprintf("topic-%d", i)
	}
	for _, tc := range []struct {
		name, want string
		in         []string
	}{
		{name: "duplicate topic", want: "empty or duplicate topic", in: []string{"access", "access"}},
		{name: "empty topic", want: "empty or duplicate topic", in: []string{"accounting", ""}},
		{name: "duplicate extra topic", want: "empty or duplicate topic", in: []string{"budget", "budget"}},
		{name: "overlong topic", want: "topic longer than 100 bytes", in: []string{strings.Repeat("x", 101)}},
		{name: "more than 100 topics", want: "maximum 100 topics", in: hundredAndOne},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := missing(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			// A rejected agenda is reported in place, not as a run failure.
			r := one(t, tc.in...)
			if r.Error != tc.want || len(r.Coverage) != 0 || len(r.Missing) != 0 || len(r.Extra) != 0 {
				t.Fatalf("%+v", r)
			}
		})
	}
	if _, err := missing(hundredAndOne[:100]); err != nil {
		t.Fatalf("100 topics must be accepted: %v", err)
	}
	if _, err := missing([]string{strings.Repeat("x", 100)}); err != nil {
		t.Fatalf("a 100-byte topic must be accepted: %v", err)
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Topics: []string{"accounting"}},
		{Name: "second", Topics: []string{"access", "access"}},
		{Name: "third", Topics: []string{"accounting"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Error != "" || len(r.Results[0].Missing) != 3 {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "empty or duplicate topic" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A rejected case must not leak state into the next one.
	if r.Results[2].Error != "" || len(r.Results[2].Missing) != 3 {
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
}
