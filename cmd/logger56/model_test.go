package main

import (
	"strings"
	"testing"
)

func one(t *testing.T, n, m uint32) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", SendSocket: n, ReceiveSocket: m}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func actions(r Result) []string {
	out := make([]string, 0, len(r.Steps))
	for _, s := range r.Steps {
		out = append(out, s.Action)
	}
	return out
}

// The exact lifecycle the lab produced when 2N=2 and 2M=4 were hardcoded in
// main. These strings must not change.
var hardcoded = []string{
	"bootstrap 3 -> remote:0",
	"accept then close bootstrap",
	"callback 5 -> local:2",
	"forward 3 -> remote:4",
	"activate handlers",
	"close both data links",
}

func TestTraceStages(t *testing.T) {
	for _, c := range []struct {
		name  string
		n, m  uint32
		steps []string
	}{
		{"formerly hardcoded pairing", 2, 4, hardcoded},
		{"smallest legal pairing", 2, 2, []string{
			"bootstrap 3 -> remote:0", "accept then close bootstrap",
			"callback 3 -> local:2", "forward 3 -> remote:2",
			"activate handlers", "close both data links"}},
		{"wide socket numbers", 100, 256, []string{
			"bootstrap 101 -> remote:0", "accept then close bootstrap",
			"callback 257 -> local:100", "forward 101 -> remote:256",
			"activate handlers", "close both data links"}},
		{"largest even sockets", 4294967294, 4294967294, []string{
			"bootstrap 4294967295 -> remote:0", "accept then close bootstrap",
			"callback 4294967295 -> local:4294967294", "forward 4294967295 -> remote:4294967294",
			"activate handlers", "close both data links"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := trace(c.n, c.m)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 6 {
				t.Fatalf("got %d stages, want 6: %v", len(got), got)
			}
			for i := range c.steps {
				if got[i] != c.steps[i] {
					t.Fatalf("stage %d = %q, want %q", i+1, got[i], c.steps[i])
				}
			}
		})
	}
}

func TestTraceRejectsIllegalSockets(t *testing.T) {
	for _, c := range []struct{ n, m uint32 }{
		{0, 4}, {1, 4}, {3, 4}, {^uint32(0), 4},
		{2, 0}, {2, 1}, {2, 3}, {2, ^uint32(0)},
		{0, 0}, {1, 1},
	} {
		got, err := trace(c.n, c.m)
		if err == nil {
			t.Fatalf("trace(%d, %d) accepted an illegal pairing: %v", c.n, c.m, got)
		}
		if got != nil {
			t.Fatalf("trace(%d, %d) returned stages alongside its error", c.n, c.m)
		}
		if !strings.Contains(err.Error(), "must both be even") {
			t.Fatalf("trace(%d, %d) error is unclear: %v", c.n, c.m, err)
		}
	}
}

// A rejected pairing is reported, not fatal, so the page can show it.
func TestRejectedPairingIsReportedPerCase(t *testing.T) {
	r := one(t, 3, 4)
	if r.Error == "" || len(r.Steps) != 0 {
		t.Fatalf("expected a recorded rejection with no stages, got %+v", r)
	}
	if r.SendSocket != 3 || r.ReceiveSocket != 4 {
		t.Fatalf("rejected case lost its sockets: %+v", r)
	}
	ok := one(t, 2, 4)
	if ok.Error != "" || len(ok.Steps) != 6 || ok.Steps[0].Number != 1 || ok.Steps[5].Number != 6 {
		t.Fatalf("accepted case numbered wrongly: %+v", ok)
	}
	for i, want := range hardcoded {
		if ok.Steps[i].Action != want {
			t.Fatalf("stage %d = %q, want %q", i+1, ok.Steps[i].Action, want)
		}
	}
}

func TestCasesAreIndependent(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "good", SendSocket: 2, ReceiveSocket: 4},
		{Name: "bad", SendSocket: 1, ReceiveSocket: 4},
		{Name: "good again", SendSocket: 6, ReceiveSocket: 8},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("got %d results, want 3", len(r.Results))
	}
	if got := actions(r.Results[0]); strings.Join(got, "|") != strings.Join(hardcoded, "|") {
		t.Fatalf("first case changed: %v", got)
	}
	if r.Results[1].Error == "" || len(r.Results[1].Steps) != 0 {
		t.Fatalf("middle case should be rejected: %+v", r.Results[1])
	}
	if r.Results[2].Error != "" || r.Results[2].Steps[2].Action != "callback 9 -> local:6" {
		t.Fatalf("a rejection leaked into the next case: %+v", r.Results[2])
	}
}

func TestPlanRejectsInvalidScenarios(t *testing.T) {
	long := strings.Repeat("n", 101)
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: string(rune('a' + i)), SendSocket: 2, ReceiveSocket: 4}
	}
	for _, c := range []struct {
		name  string
		cases []Case
		want  string
	}{
		{"no cases", nil, "between 1 and 20"},
		{"empty case list", []Case{}, "between 1 and 20"},
		{"far too many cases", many, "between 1 and 20"},
		{"blank name", []Case{{Name: "", SendSocket: 2, ReceiveSocket: 4}}, "name of 1 to 100 bytes"},
		{"whitespace name", []Case{{Name: " ", SendSocket: 2, ReceiveSocket: 4}}, "name of 1 to 100 bytes"},
		{"untrimmed name", []Case{{Name: " x", SendSocket: 2, ReceiveSocket: 4}}, "name of 1 to 100 bytes"},
		{"overlong name", []Case{{Name: long, SendSocket: 2, ReceiveSocket: 4}}, "name of 1 to 100 bytes"},
		{"duplicate names", []Case{
			{Name: "same", SendSocket: 2, ReceiveSocket: 4},
			{Name: "same", SendSocket: 6, ReceiveSocket: 8},
		}, "duplicate case name"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(Scenario{Cases: c.cases})
			if err == nil {
				t.Fatalf("accepted an invalid scenario: %+v", r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not mention %q", err, c.want)
			}
			if len(r.Results) != 0 {
				t.Fatalf("returned a partial report with its error: %+v", r)
			}
		})
	}
}

func TestTwentyCasesAccepted(t *testing.T) {
	cases := make([]Case, 20)
	for i := range cases {
		cases[i] = Case{Name: string(rune('a' + i)), SendSocket: uint32(2 * (i + 1)), ReceiveSocket: 4}
	}
	r, err := plan(Scenario{Cases: cases})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 20 || r.Results[19].Steps[2].Action != "callback 5 -> local:40" {
		t.Fatalf("twentieth case wrong: %+v", r.Results[19])
	}
}
