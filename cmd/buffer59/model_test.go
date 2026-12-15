package main

import (
	"fmt"
	"strings"
	"testing"
)

// TestFormerlyHardcodedCase pins the single snapshot the pre-upgrade command
// computed inside main(): compare(100, 50, 10, 80) == (40, 80). It must give
// the same answer now that it arrives through scenario.json.
func TestFormerlyHardcodedCase(t *testing.T) {
	fixed, shared, err := compare(100, 50, 10, 80)
	if err != nil || fixed != 40 || shared != 80 {
		t.Fatalf("compare(100, 50, 10, 80) = (%d, %d, %v), want (40, 80, nil)", fixed, shared, err)
	}
	r, err := plan(Scenario{Cases: []Case{{Name: "hardcoded", Capacity: 100, Reserved: 50, Used: 10, Demand: 80}}})
	if err != nil {
		t.Fatal(err)
	}
	got := r.Results[0]
	if got.FixedAdmitted != 40 || got.SharedAdmitted != 80 || got.Advantage != 40 || got.Error != "" {
		t.Fatalf("through the scenario input: %+v", got)
	}
	if got.ReservationFree != 40 || got.PoolFree != 90 || got.FixedDeferred != 40 || got.SharedDeferred != 0 {
		t.Fatalf("derived counts: %+v", got)
	}
}

func TestCompare(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		capacity, reserved, used, demand int
		fixed, shared                    int
	}{
		{"demand exceeds the reservation but fits the pool", 100, 50, 10, 80, 40, 80},
		{"idle console reservation covers the whole demand", 100, 10, 1, 4, 4, 4},
		{"exhausted reservation admits nothing while the pool is free", 100, 20, 20, 30, 0, 30},
		{"demand exceeds the pool too", 100, 50, 10, 200, 40, 90},
		{"reservation equal to capacity makes the schemes identical", 40, 40, 10, 50, 30, 30},
		{"zero demand admits nothing under either scheme", 100, 50, 10, 0, 0, 0},
		{"zero capacity admits nothing under either scheme", 0, 0, 0, 5, 0, 0},
		{"empty reservation in a full pool", 100, 0, 0, 7, 0, 7},
		{"demand exactly fills the remaining reservation", 100, 50, 10, 40, 40, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixed, shared, err := compare(tc.capacity, tc.reserved, tc.used, tc.demand)
			if err != nil {
				t.Fatal(err)
			}
			if fixed != tc.fixed || shared != tc.shared {
				t.Fatalf("got (%d, %d), want (%d, %d)", fixed, shared, tc.fixed, tc.shared)
			}
			if fixed > shared {
				t.Fatalf("fixed allocation %d admitted more than demand allocation %d", fixed, shared)
			}
		})
	}
}

// TestRejectedSnapshots keeps the over-reservation rejection the pre-upgrade
// test covered and names every other field-level rule.
func TestRejectedSnapshots(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		capacity, reserved, used, demand int
		want                             string
	}{
		{"reserved over capacity", 10, 11, 0, 1, "reserved 11 exceeds total capacity 10"},
		{"used over reserved", 100, 50, 60, 1, "used 60 exceeds the reservation 50"},
		{"negative capacity", -1, 0, 0, 0, "capacity, reserved, used and demand must not be negative"},
		{"negative reserved", 10, -1, 0, 0, "capacity, reserved, used and demand must not be negative"},
		{"negative used", 10, 5, -1, 0, "capacity, reserved, used and demand must not be negative"},
		{"negative demand", 10, 5, 0, -1, "capacity, reserved, used and demand must not be negative"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := compare(tc.capacity, tc.reserved, tc.used, tc.demand); err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			// A rejected case is recorded in place, not as a run failure.
			r, err := plan(Scenario{Cases: []Case{{Name: "c", Capacity: tc.capacity, Reserved: tc.reserved, Used: tc.used, Demand: tc.demand}}})
			if err != nil {
				t.Fatal(err)
			}
			got := r.Results[0]
			if got.Error != tc.want || got.FixedAdmitted != 0 || got.SharedAdmitted != 0 || got.Reason == "" {
				t.Fatalf("%+v", got)
			}
		})
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Capacity: 100, Reserved: 50, Used: 10, Demand: 80},
		{Name: "rejected", Capacity: 10, Reserved: 11},
		{Name: "third", Capacity: 100, Reserved: 10, Used: 1, Demand: 4},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Advantage != 40 || r.Results[0].Error != "" {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error == "" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A rejected case must not stop the ones after it.
	if r.Results[2].Error != "" || r.Results[2].FixedAdmitted != 4 || r.Results[2].Advantage != 0 {
		t.Fatalf("%+v", r.Results[2])
	}
	if !strings.Contains(r.Results[2].Reason, "ties up 9 unit(s)") {
		t.Fatalf("idle reservation not explained: %q", r.Results[2].Reason)
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"whitespace name", []Case{{Name: " "}}},
		{"untrimmed name", []Case{{Name: "x "}}},
		{"over-long name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate names", []Case{{Name: "x"}, {Name: "x"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: fmt.Sprintf("case %d", i), Capacity: 1, Reserved: 1, Demand: 1}
	}
	if _, err := plan(Scenario{Cases: twenty}); err != nil {
		t.Fatalf("20 cases must be accepted: %v", err)
	}
}
