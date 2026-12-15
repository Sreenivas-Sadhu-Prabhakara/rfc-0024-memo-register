package main

import (
	"fmt"
	"strings"
	"testing"
)

func one(t *testing.T, roster []string, del, add string) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Roster: roster, Delete: del, Add: add}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestHardcodedSampleStillHolds pins the input that the pre-upgrade main()
// carried in its source: replace(["team-a","team-b"], "team-a", "team-c") gave
// ["team-c","team-b"], and supplying it through scenario.json must still.
func TestHardcodedSampleStillHolds(t *testing.T) {
	roster := []string{"team-a", "team-b"}
	updated, err := replace(roster, "team-a", "team-c")
	if err != nil || len(updated) != 2 || updated[0] != "team-c" || updated[1] != "team-b" {
		t.Fatalf("got %v, %v", updated, err)
	}
	if roster[0] != "team-a" || roster[1] != "team-b" {
		t.Fatalf("caller's roster was mutated: %v", roster)
	}
	r := one(t, roster, "team-a", "team-c")
	if r.Error != "" || len(r.Updated) != 2 || r.Updated[0] != "team-c" || r.Updated[1] != "team-b" {
		t.Fatalf("%+v", r)
	}
}

func TestReplaceKeepsOrderAndInput(t *testing.T) {
	for _, tc := range []struct {
		name   string
		roster []string
		del    string
		add    string
		want   []string
	}{
		{"two entries, first replaced", []string{"team-a", "team-b"}, "team-a", "team-c", []string{"team-c", "team-b"}},
		{"two entries, second replaced", []string{"team-a", "team-b"}, "team-b", "team-c", []string{"team-a", "team-c"}},
		{"single entry", []string{"only"}, "only", "other", []string{"other"}},
		{"middle of five", []string{"a", "b", "c", "d", "e"}, "c", "z", []string{"a", "b", "z", "d", "e"}},
		{"last of five", []string{"a", "b", "c", "d", "e"}, "e", "z", []string{"a", "b", "c", "d", "z"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]string{}, tc.roster...)
			r := one(t, tc.roster, tc.del, tc.add)
			if r.Error != "" {
				t.Fatalf("unexpected refusal: %s", r.Error)
			}
			if r.Size != len(tc.roster) || len(r.Updated) != len(tc.want) {
				t.Fatalf("%+v", r)
			}
			changed := 0
			for i, got := range r.Updated {
				if got != tc.want[i] {
					t.Fatalf("position %d is %q, want %q", i+1, got, tc.want[i])
				}
				if got != before[i] {
					changed++
				}
			}
			if changed != 1 {
				t.Fatalf("%d positions changed, want exactly 1", changed)
			}
			for i, got := range tc.roster {
				if got != before[i] {
					t.Fatalf("caller's roster was mutated: %v", tc.roster)
				}
			}
			rows := r.Rows()
			if len(rows) != len(before) {
				t.Fatalf("%d rows, want %d", len(rows), len(before))
			}
			for i, row := range rows {
				if row.Position != i+1 || row.Before != before[i] || row.After != tc.want[i] || row.Changed != (before[i] != tc.want[i]) {
					t.Fatalf("row %d: %+v", i, row)
				}
			}
		})
	}
}

// TestRefusedEdits keeps every rejection the pre-upgrade test covered:
// a missing name, a name equal to its replacement, and an existing
// replacement, plus the remaining refusals replace defines.
func TestRefusedEdits(t *testing.T) {
	for _, tc := range []struct {
		name   string
		roster []string
		del    string
		add    string
		want   string
	}{
		{"missing old entry", []string{"a", "b"}, "x", "c", "missing old entry"},
		{"replacement already exists", []string{"a", "b"}, "a", "b", "replacement already exists"},
		{"old equals replacement", []string{"a", "b"}, "a", "a", "invalid replacement"},
		{"blank name to delete", []string{"a", "b"}, "", "c", "invalid replacement"},
		{"blank name to add", []string{"a", "b"}, "a", "", "invalid replacement"},
		{"duplicate old entry", []string{"a", "b", "a"}, "a", "c", "duplicate old entry"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := replace(tc.roster, tc.del, tc.add); err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			// A refused edit is reported in place, not as a run failure.
			r := one(t, tc.roster, tc.del, tc.add)
			if r.Error != tc.want || len(r.Updated) != 0 {
				t.Fatalf("%+v", r)
			}
			for _, row := range r.Rows() {
				if row.After != "" || row.Changed {
					t.Fatalf("refused edit produced an after column: %+v", row)
				}
			}
		})
	}
}

func TestRosterBoundsAreRefusedPerCase(t *testing.T) {
	long := make([]string, 201)
	for i := range long {
		long[i] = fmt.Sprintf("r%d", i)
	}
	for _, tc := range []struct {
		name   string
		roster []string
		want   string
	}{
		{"empty roster", []string{}, "roster must hold between 1 and 200 entries, got 0"},
		{"nil roster", nil, "roster must hold between 1 and 200 entries, got 0"},
		{"201 entries", long, "roster must hold between 1 and 200 entries, got 201"},
		{"blank entry", []string{"a", ""}, "roster entry 2 is blank, untrimmed or over 100 bytes"},
		{"untrimmed entry", []string{" a"}, "roster entry 1 is blank, untrimmed or over 100 bytes"},
		{"overlong entry", []string{strings.Repeat("x", 101)}, "roster entry 1 is blank, untrimmed or over 100 bytes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, tc.roster, "a", "c")
			if r.Error != tc.want {
				t.Fatalf("got %q, want %q", r.Error, tc.want)
			}
		})
	}
	// 200 entries is the largest accepted roster.
	if _, err := plan(Scenario{Cases: []Case{{Name: "case", Roster: long[:200], Delete: "r0", Add: "new"}}}); err != nil {
		t.Fatal(err)
	}
	if r := one(t, long[:200], "r0", "new"); r.Error != "" || r.Updated[0] != "new" || r.Updated[1] != "r1" {
		t.Fatalf("%+v", r.Error)
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Roster: []string{"a", "b"}, Delete: "a", Add: "c"},
		{Name: "second", Roster: []string{"a", "b"}, Delete: "x", Add: "c"},
		{Name: "third", Roster: []string{"a", "b"}, Delete: "b", Add: "c"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Error != "" || r.Results[0].Updated[0] != "c" {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "missing old entry" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A refusal in an earlier case must not disturb a later one.
	if r.Results[2].Error != "" || r.Results[2].Updated[1] != "c" {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"untrimmed name", []Case{{Name: " x"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate names", []Case{{Name: "x", Roster: []string{"a"}}, {Name: "x", Roster: []string{"a"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
}
