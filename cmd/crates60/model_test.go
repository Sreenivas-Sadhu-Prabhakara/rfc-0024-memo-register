package main

import (
	"strings"
	"testing"
)

// The exercise before this upgrade hardcoded one case inside main(): two
// crates at the local end, sent on and then delivered, printing
// {"Local":1,"Transit":0,"Remote":1}. The same input now arrives as data, and
// must still produce the same answer.
func TestFormerlyHardcodedCaseKeepsItsOriginalAnswer(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{{
		Name:      "original",
		Initial:   Pool{Local: 2},
		Transfers: []Transfer{{"local", "transit"}, {"transit", "remote"}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Results[0]
	if got.Final != (Pool{Local: 1, Transit: 0, Remote: 1}) {
		t.Fatalf("final pool = %+v; want {1 0 1}", got.Final)
	}
	if got.Capacity != 2 || got.Applied != 2 || !got.Conserved || got.Error != "" {
		t.Fatalf("result = %+v", got)
	}
}

// The preserved gate, including every move the pre-upgrade tests made.
func TestMoveGate(t *testing.T) {
	p := Pool{Local: 2}
	for _, m := range []Transfer{{"local", "transit"}, {"transit", "remote"}, {"remote", "transit"}, {"transit", "local"}} {
		if err := p.move(m.From, m.To); err != nil || p.Total() != 2 {
			t.Fatalf("move(%q, %q) = %v, pool %+v", m.From, m.To, err, p)
		}
	}
	if p != (Pool{Local: 2}) {
		t.Fatalf("round trip ended at %+v; want {2 0 0}", p)
	}
	for _, m := range []Transfer{
		{"remote", "local"},    // empty source
		{"transit", "transit"}, // same pool
		{"local", "archive"},   // unknown destination
		{"archive", "local"},   // unknown source
		{"", ""},               // missing names
	} {
		before := p
		if err := p.move(m.From, m.To); err == nil {
			t.Fatalf("move(%q, %q) was accepted", m.From, m.To)
		} else if err.Error() != "invalid transfer" {
			t.Fatalf("move(%q, %q) error = %q", m.From, m.To, err)
		}
		if p != before {
			t.Fatalf("move(%q, %q) mutated the pool on failure: %+v", m.From, m.To, p)
		}
	}
}

// Exhaustive conservation over every starting pool up to four crates per place
// and every ordered pair of pool names, as the pre-upgrade test did.
func TestConservation(t *testing.T) {
	names := []string{"local", "transit", "remote", "archive", ""}
	for a := 0; a <= 4; a++ {
		for b := 0; b <= 4; b++ {
			for c := 0; c <= 4; c++ {
				for _, from := range names {
					for _, to := range names {
						p := Pool{a, b, c}
						before := p
						err := p.move(from, to)
						if p.Total() != a+b+c {
							t.Fatalf("move(%q, %q) on %+v changed the total: %+v", from, to, before, p)
						}
						if p.Local < 0 || p.Transit < 0 || p.Remote < 0 {
							t.Fatalf("move(%q, %q) on %+v went negative: %+v", from, to, before, p)
						}
						if err != nil && p != before {
							t.Fatalf("move(%q, %q) mutated on failure: %+v", from, to, p)
						}
					}
				}
			}
		}
	}
}

func TestPlanResults(t *testing.T) {
	for _, c := range []struct {
		name      string
		initial   Pool
		transfers []Transfer
		final     Pool
		applied   int
		errSubstr string
	}{
		{"delivery", Pool{Local: 2}, []Transfer{{"local", "transit"}, {"transit", "remote"}}, Pool{1, 0, 1}, 2, ""},
		{"round trip", Pool{Local: 2}, []Transfer{{"local", "transit"}, {"transit", "remote"}, {"remote", "transit"}, {"transit", "local"}}, Pool{2, 0, 0}, 4, ""},
		{"no transfers", Pool{Local: 1, Remote: 2}, nil, Pool{1, 0, 2}, 0, ""},
		{"empty link", Pool{}, []Transfer{{"local", "transit"}}, Pool{}, 0, `transfer 1, "local" to "transit": invalid transfer`},
		{"stops at the refused transfer", Pool{Local: 1}, []Transfer{{"local", "transit"}, {"remote", "local"}, {"transit", "remote"}}, Pool{0, 1, 0}, 1, `transfer 2, "remote" to "local": invalid transfer`},
		{"same pool", Pool{Local: 1}, []Transfer{{"local", "local"}}, Pool{Local: 1}, 0, `transfer 1, "local" to "local": invalid transfer`},
		{"unknown pool", Pool{Local: 1}, []Transfer{{"local", "archive"}}, Pool{Local: 1}, 0, `transfer 1, "local" to "archive": invalid transfer`},
		{"negative start", Pool{Local: -1}, []Transfer{{"local", "transit"}}, Pool{Local: -1}, 0, "negative number of crates"},
		{"too many crates", Pool{Local: 100001}, nil, Pool{Local: 100001}, 0, "maximum 100000 crates"},
	} {
		report, err := plan(Scenario{Cases: []Case{{Name: c.name, Initial: c.initial, Transfers: c.transfers}}})
		if err != nil {
			t.Fatalf("%s: plan returned %v", c.name, err)
		}
		if len(report.Results) != 1 {
			t.Fatalf("%s: got %d results", c.name, len(report.Results))
		}
		got := report.Results[0]
		if got.Name != c.name || got.Initial != c.initial || got.Capacity != c.initial.Total() || got.Offered != len(c.transfers) {
			t.Fatalf("%s: input not echoed: %+v", c.name, got)
		}
		if got.Final != c.final || got.Applied != c.applied || len(got.Steps) != c.applied {
			t.Fatalf("%s: final %+v applied %d; want %+v, %d", c.name, got.Final, got.Applied, c.final, c.applied)
		}
		if !got.Conserved {
			t.Fatalf("%s: total not conserved: %+v", c.name, got)
		}
		if c.errSubstr == "" {
			if got.Error != "" {
				t.Fatalf("%s: unexpected error %q", c.name, got.Error)
			}
		} else if !strings.Contains(got.Error, c.errSubstr) {
			t.Fatalf("%s: error = %q; want it to contain %q", c.name, got.Error, c.errSubstr)
		}
		for i, s := range got.Steps {
			if s.Order != i+1 || s.Transfer != c.transfers[i] || s.After.Total() != c.initial.Total() {
				t.Fatalf("%s: step %d = %+v", c.name, i+1, s)
			}
		}
	}
}

func TestPlanRunsEveryCaseIndependently(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{"first", Pool{Local: 1}, []Transfer{{"local", "transit"}}},
		{"refused", Pool{}, []Transfer{{"local", "transit"}}},
		{"third", Pool{Remote: 2}, []Transfer{{"remote", "transit"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []Pool{{0, 1, 0}, {0, 0, 0}, {0, 1, 1}}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, final := range want {
		if report.Results[i].Final != final {
			t.Fatalf("result %d final = %+v; want %+v", i, report.Results[i].Final, final)
		}
	}
	if report.Results[1].Error == "" || report.Results[0].Error != "" || report.Results[2].Error != "" {
		t.Fatalf("a refused case did not stay local to itself: %+v", report.Results)
	}
}

// A malformed envelope fails the whole run.
func TestPlanRejectsBadScenarios(t *testing.T) {
	long := strings.Repeat("n", 101)
	for _, c := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"whitespace name", []Case{{Name: "   "}}},
		{"untrimmed name", []Case{{Name: " link "}}},
		{"over-long name", []Case{{Name: long}}},
		{"duplicate names", []Case{{Name: "link"}, {Name: "link"}}},
	} {
		if _, err := plan(Scenario{Cases: c.cases}); err == nil {
			t.Fatalf("%s was accepted", c.name)
		}
	}
	// 20 cases and a 100-byte name are the accepted boundaries.
	cases := make([]Case, 20)
	for i := range cases {
		cases[i] = Case{Name: strings.Repeat("n", 99) + string(rune('a'+i))}
	}
	if _, err := plan(Scenario{Cases: cases}); err != nil {
		t.Fatalf("20 cases with 100-byte names rejected: %v", err)
	}
}

func TestApplyTransferLimit(t *testing.T) {
	at := func(n int) ([]Step, Pool, error) {
		transfers := make([]Transfer, n)
		for i := range transfers {
			if i%2 == 0 {
				transfers[i] = Transfer{"local", "transit"}
			} else {
				transfers[i] = Transfer{"transit", "local"}
			}
		}
		return apply(Pool{Local: 1}, transfers)
	}
	if steps, _, err := at(200); err != nil || len(steps) != 200 {
		t.Fatalf("200 transfers rejected: %d steps, %v", len(steps), err)
	}
	if steps, _, err := at(201); err == nil {
		t.Fatalf("201 transfers accepted: %d steps", len(steps))
	}
}
