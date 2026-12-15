package main

import (
	"strings"
	"testing"
)

// The gate itself, including every combination the original lab covered.
func TestCloseState(t *testing.T) {
	for _, c := range []struct {
		queued      int
		outstanding bool
		state       string
	}{
		{1, false, stateDataWait},
		{0, true, stateDataWait},
		{1, true, stateDataWait},
		{0, false, stateCLSWait},
		{1000000, false, stateDataWait},
	} {
		state, err := closeState(c.queued, c.outstanding)
		if err != nil || state != c.state {
			t.Fatalf("closeState(%d, %t) = %q, %v; want %q", c.queued, c.outstanding, state, err, c.state)
		}
	}
	for _, queued := range []int{-1, -1000} {
		if state, err := closeState(queued, false); err == nil {
			t.Fatalf("closeState(%d, false) = %q; want an error", queued, state)
		}
	}
}

func TestPlanResults(t *testing.T) {
	for _, c := range []struct {
		queued      int
		outstanding bool
		state       string
		mayIssue    bool
		reason      string
		rejected    bool
	}{
		{1, false, stateDataWait, false, "buffer-empty fails: 1 message(s) still in the local send buffer, so the CLS is withheld", false},
		{0, true, stateDataWait, false, "RFNM-received fails: the RFNM for the last data message is outstanding, so the CLS is withheld", false},
		{2, true, stateDataWait, false, "buffer-empty fails: 2 message(s) still in the local send buffer; RFNM-received fails: the RFNM for the last data message is outstanding, so the CLS is withheld", false},
		{0, false, stateCLSWait, true, "buffer-empty and RFNM-received both hold, so the CLS is sent at once", false},
		{-1, false, "", false, "rejected before the gate was evaluated", true},
	} {
		report, err := plan(Scenario{Cases: []Case{{"case", c.queued, c.outstanding}}})
		if err != nil {
			t.Fatalf("plan(%d, %t): %v", c.queued, c.outstanding, err)
		}
		if len(report.Results) != 1 {
			t.Fatalf("plan(%d, %t) returned %d results", c.queued, c.outstanding, len(report.Results))
		}
		got := report.Results[0]
		if got.Name != "case" || got.Queued != c.queued || got.Outstanding != c.outstanding {
			t.Fatalf("input not echoed: %+v", got)
		}
		if got.State != c.state || got.CLSMayIssue != c.mayIssue || got.Reason != c.reason {
			t.Fatalf("plan(%d, %t) = %+v; want state %q, may issue %t, reason %q", c.queued, c.outstanding, got, c.state, c.mayIssue, c.reason)
		}
		if c.rejected != (got.Error != "") {
			t.Fatalf("plan(%d, %t) error field = %q; rejected %t", c.queued, c.outstanding, got.Error, c.rejected)
		}
		if c.rejected && !strings.Contains(got.Error, "negative queue") {
			t.Fatalf("rejection lost the gate's own error: %q", got.Error)
		}
	}
}

func TestPlanRunsEveryCaseIndependently(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{"draining", 2, true},
		{"clear", 0, false},
		{"bad", -5, false},
		{"awaiting rfnm", 0, true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{stateDataWait, stateCLSWait, "", stateDataWait}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, state := range want {
		if report.Results[i].State != state {
			t.Fatalf("result %d = %+v; want state %q", i, report.Results[i], state)
		}
	}
}

func TestPlanRejectsInvalidScenarios(t *testing.T) {
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: string(rune('a' + i))}
	}
	for name, cases := range map[string][]Case{
		"empty case list":  nil,
		"no cases at all":  {},
		"far too many":     many,
		"blank name":       {{Name: ""}},
		"whitespace name":  {{Name: "   "}},
		"untrimmed name":   {{Name: " socket "}},
		"over-long name":   {{Name: strings.Repeat("x", 101)}},
		"duplicate names":  {{Name: "socket"}, {Name: "socket"}},
		"blank second row": {{Name: "socket"}, {Name: ""}},
	} {
		if _, err := plan(Scenario{Cases: cases}); err == nil {
			t.Fatalf("accepted invalid scenario: %s", name)
		}
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100)}}}); err != nil {
		t.Fatalf("rejected a valid 100-byte name: %v", err)
	}
}
