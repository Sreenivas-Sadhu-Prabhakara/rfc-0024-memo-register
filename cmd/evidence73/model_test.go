package main

import (
	"strings"
	"testing"
)

// The triage rule itself, including every case the pre-upgrade tests covered.
func TestDecision(t *testing.T) {
	for _, c := range []struct {
		necessary bool
		samples   int
		want      string
	}{
		{true, 0, decisionNecessity},
		{false, 0, decisionGather},
		{false, 10, decisionEvidence},
		{true, 10, decisionNecessity},
		{false, 1, decisionEvidence},
		{true, 1000000, decisionNecessity},
	} {
		got, err := decision(c.necessary, c.samples)
		if err != nil || got != c.want {
			t.Fatalf("decision(%t, %d) = %q, %v; want %q", c.necessary, c.samples, got, err, c.want)
		}
	}
	for _, samples := range []int{-1, -1000} {
		if got, err := decision(false, samples); err == nil {
			t.Fatalf("decision(false, %d) = %q; want an error", samples, got)
		}
		// Necessity must not smuggle an invalid count past the check.
		if got, err := decision(true, samples); err == nil {
			t.Fatalf("decision(true, %d) = %q; want an error", samples, got)
		}
	}
}

// The input this lab used to hardcode inside main() must still give the answer
// it printed before the upgrade, now that it arrives as scenario data.
func TestFormerlyHardcodedCaseStillGathersEvidence(t *testing.T) {
	got, err := decision(false, 0)
	if err != nil || got != "gather-operational-evidence" {
		t.Fatalf("decision(false, 0) = %q, %v; want \"gather-operational-evidence\"", got, err)
	}
	report, err := plan(Scenario{Cases: []Case{{Name: "shipped", Necessary: false, Samples: 0}}})
	if err != nil {
		t.Fatal(err)
	}
	row := report.Results[0]
	if row.Error != "" || row.Decision != "gather-operational-evidence" || !row.Delayed {
		t.Fatalf("plan lost the original answer: %+v", row)
	}
}

func TestPlanResults(t *testing.T) {
	for _, c := range []struct {
		necessary bool
		samples   int
		verdict   string
		delayed   bool
		reason    string
		rejected  bool
	}{
		{true, 0, decisionNecessity, false, "the change is dictated by necessity, so it is reviewed on that ground rather than delayed for usage", false},
		{false, 0, decisionGather, true, "no necessity is claimed and no operational observations exist yet, so the change is delayed until experience using the network supplies them", false},
		{false, 3, decisionEvidence, false, "no necessity is claimed, but 3 operational observation(s) have emerged from usage, so the change can be reviewed against them", false},
		{true, 7, decisionNecessity, false, "the change is dictated by necessity, so it is reviewed on that ground rather than delayed for usage", false},
		{false, -1, "", false, "rejected before the policy was applied", true},
	} {
		report, err := plan(Scenario{Cases: []Case{{"case", c.necessary, c.samples}}})
		if err != nil {
			t.Fatalf("plan(%t, %d): %v", c.necessary, c.samples, err)
		}
		if len(report.Results) != 1 {
			t.Fatalf("plan(%t, %d) returned %d results", c.necessary, c.samples, len(report.Results))
		}
		got := report.Results[0]
		if got.Name != "case" || got.Necessary != c.necessary || got.Samples != c.samples {
			t.Fatalf("input not echoed: %+v", got)
		}
		if got.Decision != c.verdict || got.Delayed != c.delayed || got.Reason != c.reason {
			t.Fatalf("plan(%t, %d) = %+v; want decision %q, delayed %t, reason %q", c.necessary, c.samples, got, c.verdict, c.delayed, c.reason)
		}
		if c.rejected != (got.Error != "") {
			t.Fatalf("plan(%t, %d) error field = %q; rejected %t", c.necessary, c.samples, got.Error, c.rejected)
		}
		if c.rejected && !strings.Contains(got.Error, "negative sample count") {
			t.Fatalf("rejection lost the rule's own error: %q", got.Error)
		}
	}
}

func TestPlanRunsEveryCaseIndependently(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{"necessary", true, 0},
		{"no evidence yet", false, 0},
		{"bad", false, -5},
		{"evidence from usage", false, 4},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{decisionNecessity, decisionGather, "", decisionEvidence}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, verdict := range want {
		if report.Results[i].Decision != verdict {
			t.Fatalf("result %d = %+v; want decision %q", i, report.Results[i], verdict)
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
		"untrimmed name":   {{Name: " change "}},
		"over-long name":   {{Name: strings.Repeat("x", 101)}},
		"duplicate names":  {{Name: "change"}, {Name: "change"}},
		"blank second row": {{Name: "change"}, {Name: ""}},
	} {
		if _, err := plan(Scenario{Cases: cases}); err == nil {
			t.Fatalf("accepted invalid scenario: %s", name)
		}
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100)}}}); err != nil {
		t.Fatalf("rejected a valid 100-byte name: %v", err)
	}
	if _, err := plan(Scenario{Cases: many[:20]}); err != nil {
		t.Fatalf("rejected the maximum of 20 cases: %v", err)
	}
}
