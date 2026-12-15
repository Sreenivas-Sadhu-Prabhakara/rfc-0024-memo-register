package main

import (
	"fmt"
	"strings"
	"testing"
)

func one(t *testing.T, messages ...Message) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Messages: messages}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func TestPriorityAndFIFO(t *testing.T) {
	for _, tc := range []struct {
		name  string
		in    []Message
		order []string
		queue []string
		// arrival is the offered position of each dispatched message.
		arrival   []int
		reordered int
		host      int
		control   int
		regular   int
	}{
		{
			name:      "interleaved arrivals",
			in:        []Message{{"r1", "regular"}, {"c1", "control"}, {"h1", "host"}, {"c2", "control"}, {"r2", "regular"}},
			order:     []string{"h1", "c1", "c2", "r1", "r2"},
			queue:     []string{"HIQ", "OCCQ", "OCCQ", "ORMQ", "ORMQ"},
			arrival:   []int{3, 2, 4, 1, 5},
			reordered: 3,
			host:      1, control: 2, regular: 2,
		},
		{
			name:      "already in priority order moves nothing",
			in:        []Message{{"h1", "host"}, {"c1", "control"}, {"r1", "regular"}},
			order:     []string{"h1", "c1", "r1"},
			queue:     []string{"HIQ", "OCCQ", "ORMQ"},
			arrival:   []int{1, 2, 3},
			reordered: 0,
			host:      1, control: 1, regular: 1,
		},
		{
			name:      "host arriving last leaves first",
			in:        []Message{{"c1", "control"}, {"r1", "regular"}, {"h1", "host"}},
			order:     []string{"h1", "c1", "r1"},
			queue:     []string{"HIQ", "OCCQ", "ORMQ"},
			arrival:   []int{3, 1, 2},
			reordered: 3,
			host:      1, control: 1, regular: 1,
		},
		{
			name:      "one class only keeps arrival order",
			in:        []Message{{"r1", "regular"}, {"r2", "regular"}, {"r3", "regular"}},
			order:     []string{"r1", "r2", "r3"},
			queue:     []string{"ORMQ", "ORMQ", "ORMQ"},
			arrival:   []int{1, 2, 3},
			reordered: 0,
			regular:   3,
		},
		{
			name:    "empty batch dispatches nothing",
			in:      []Message{},
			order:   []string{},
			queue:   []string{},
			arrival: []int{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, tc.in...)
			if r.Error != "" {
				t.Fatalf("unexpected rejection: %s", r.Error)
			}
			if r.Offered != len(tc.in) || r.Host != tc.host || r.Control != tc.control || r.Regular != tc.regular || r.Reordered != tc.reordered {
				t.Fatalf("counts: %+v", r)
			}
			if len(r.Dispatched) != len(tc.order) {
				t.Fatalf("dispatched %d, want %d", len(r.Dispatched), len(tc.order))
			}
			for i, d := range r.Dispatched {
				if d.Order != i+1 || d.ID != tc.order[i] || d.Queue != tc.queue[i] || d.Arrival != tc.arrival[i] {
					t.Fatalf("slot %d: %+v", i, d)
				}
			}
		})
	}
}

// TestRejectedBatches keeps every rejection the pre-upgrade tests covered.
func TestRejectedBatches(t *testing.T) {
	thousandAndOne := make([]Message, 1001)
	for i := range thousandAndOne {
		thousandAndOne[i] = Message{fmt.Sprintf("m%d", i), "regular"}
	}
	for _, tc := range []struct {
		name string
		in   []Message
		want string
	}{
		{"unknown class", []Message{{"x", "bad"}}, "unknown class"},
		{"empty class", []Message{{"x", ""}}, "unknown class"},
		{"empty ID", []Message{{"", "host"}}, "empty or duplicate ID"},
		{"duplicate ID across classes", []Message{{"x", "host"}, {"x", "control"}}, "empty or duplicate ID"},
		{"over 1000 messages", thousandAndOne, "maximum 1000 messages"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := schedule(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			// A rejected case is reported in place, not as a run failure.
			r := one(t, tc.in...)
			if r.Error != tc.want || len(r.Dispatched) != 0 {
				t.Fatalf("%+v", r)
			}
		})
	}
	if _, err := schedule(thousandAndOne[:1000]); err != nil {
		t.Fatalf("1000 messages must be accepted: %v", err)
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Messages: []Message{{"r", "regular"}, {"h", "host"}}},
		{Name: "second", Messages: []Message{{"bad", "nope"}}},
		{Name: "third", Messages: []Message{{"r", "regular"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Dispatched[0].ID != "h" || r.Results[0].Reordered != 2 {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "unknown class" {
		t.Fatalf("%+v", r.Results[1])
	}
	// The same ID in a later case must not collide with an earlier one.
	if r.Results[2].Error != "" || r.Results[2].Dispatched[0].ID != "r" {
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
