package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// The case that main() used to hardcode, kept as a regression anchor.
var hardcoded = Case{"One user, two worker instances", Endpoint{"alice", "worker-1"}, Endpoint{"alice", "worker-2"}, []string{"user", "instance"}}

func TestMatchScopes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		a, b    Endpoint
		scope   string
		want    bool
		wantErr string
	}{
		{"user scope ignores the instance tag", Endpoint{"a", "1"}, Endpoint{"a", "2"}, "user", true, ""},
		{"instance scope separates the instances", Endpoint{"a", "1"}, Endpoint{"a", "2"}, "instance", false, ""},
		{"identical endpoints match in instance scope", Endpoint{"a", "1"}, Endpoint{"a", "1"}, "instance", true, ""},
		{"cross-user never matches in instance scope", Endpoint{"a", "1"}, Endpoint{"b", "1"}, "instance", false, ""},
		{"cross-user never matches in user scope", Endpoint{"a", "1"}, Endpoint{"b", "1"}, "user", false, ""},
		{"missing instance is rejected, not wildcarded", Endpoint{"a", ""}, Endpoint{"a", ""}, "instance", false, "instance required"},
		{"one missing instance is enough to reject", Endpoint{"a", "1"}, Endpoint{"a", ""}, "instance", false, "instance required"},
		{"unknown scope is rejected", Endpoint{"a", "1"}, Endpoint{"a", "1"}, "bad", false, "scope must be user or instance"},
		{"blank user is rejected before any scope", Endpoint{"", "1"}, Endpoint{"a", "1"}, "user", false, "user required"},
		{"blank peer user is rejected too", Endpoint{"a", "1"}, Endpoint{"", "1"}, "instance", false, "user required"},
	} {
		got, err := match(tc.a, tc.b, tc.scope)
		if tc.wantErr != "" {
			if err == nil || err.Error() != tc.wantErr {
				t.Fatalf("%s: want error %q, got %v", tc.name, tc.wantErr, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("%s: want %v, got %v (%v)", tc.name, tc.want, got, err)
		}
	}
}

func TestPlanPreservesHardcodedAnswer(t *testing.T) {
	report, err := plan(Scenario{[]Case{hardcoded}})
	if err != nil {
		t.Fatal(err)
	}
	row := report.Results[0]
	if row.Error != "" || len(row.Verdicts) != 2 {
		t.Fatalf("want two clean verdicts, got %+v", row)
	}
	// Original hardcoded output was {"same_user":true,"same_instance":false}.
	if row.Verdicts[0] != (Verdict{"user", true}) || row.Verdicts[1] != (Verdict{"instance", false}) {
		t.Fatalf("hardcoded answer changed: %+v", row.Verdicts)
	}
	if row.A.Text() != "alice / worker-1" || row.Verdicts[0].Text() != "same" || row.Verdicts[1].Text() != "different" {
		t.Fatalf("display text: %+v", row)
	}
}

func TestPlanCases(t *testing.T) {
	for _, tc := range []struct {
		c        Case
		verdicts []Verdict
		wantErr  string
	}{
		{hardcoded, []Verdict{{"user", true}, {"instance", false}}, ""},
		{Case{"same", Endpoint{"alice", "worker-1"}, Endpoint{"alice", "worker-1"}, []string{"user", "instance"}}, []Verdict{{"user", true}, {"instance", true}}, ""},
		{Case{"shared tag", Endpoint{"alice", "worker-1"}, Endpoint{"bob", "worker-1"}, []string{"instance", "user"}}, []Verdict{{"instance", false}, {"user", false}}, ""},
		{Case{"user only", Endpoint{"alice", ""}, Endpoint{"alice", ""}, []string{"user"}}, []Verdict{{"user", true}}, ""},
		{Case{"untagged", Endpoint{"alice", "worker-1"}, Endpoint{"alice", ""}, []string{"user", "instance"}}, []Verdict{{"user", true}}, `scope "instance": instance required`},
		{Case{"bad scope", Endpoint{"alice", "worker-1"}, Endpoint{"alice", "worker-1"}, []string{"group"}}, []Verdict{}, `scope "group": scope must be user or instance`},
		{Case{"no user", Endpoint{"", ""}, Endpoint{"alice", "worker-1"}, []string{"user"}}, []Verdict{}, `scope "user": user required`},
	} {
		report, err := plan(Scenario{[]Case{tc.c}})
		if err != nil {
			t.Fatalf("%s: %v", tc.c.Name, err)
		}
		row := report.Results[0]
		if row.Error != tc.wantErr {
			t.Fatalf("%s: want error %q, got %q", tc.c.Name, tc.wantErr, row.Error)
		}
		if len(row.Verdicts) != len(tc.verdicts) {
			t.Fatalf("%s: want %d verdicts, got %+v", tc.c.Name, len(tc.verdicts), row.Verdicts)
		}
		for i, want := range tc.verdicts {
			if row.Verdicts[i] != want {
				t.Fatalf("%s: verdict %d want %+v, got %+v", tc.c.Name, i, want, row.Verdicts[i])
			}
		}
	}
}

func TestPlanCaseIndependence(t *testing.T) {
	report, err := plan(Scenario{[]Case{
		{"rejected first", Endpoint{"alice", ""}, Endpoint{"alice", ""}, []string{"instance"}},
		{"clean second", Endpoint{"alice", "w1"}, Endpoint{"alice", "w1"}, []string{"instance"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Results[0].Error == "" || report.Results[1].Error != "" || report.Results[1].Verdicts[0] != (Verdict{"instance", true}) {
		t.Fatalf("a rejected case leaked into the next: %+v", report.Results)
	}
}

func TestPlanRejectsInvalidScenario(t *testing.T) {
	long := strings.Repeat("x", 101)
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"empty case list", nil},
		{"empty case slice", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank case name", []Case{{"", hardcoded.A, hardcoded.B, []string{"user"}}}},
		{"untrimmed case name", []Case{{" padded", hardcoded.A, hardcoded.B, []string{"user"}}}},
		{"overlong case name", []Case{{long, hardcoded.A, hardcoded.B, []string{"user"}}}},
		{"duplicate case names", []Case{hardcoded, hardcoded}},
		{"no scopes", []Case{{"c", hardcoded.A, hardcoded.B, nil}}},
		{"too many scopes", []Case{{"c", hardcoded.A, hardcoded.B, []string{"user", "instance", "user"}}}},
		{"duplicate scope", []Case{{"c", hardcoded.A, hardcoded.B, []string{"user", "user"}}}},
		{"overlong user", []Case{{"c", Endpoint{long, "w1"}, hardcoded.B, []string{"user"}}}},
		{"overlong instance", []Case{{"c", Endpoint{"alice", long}, hardcoded.B, []string{"user"}}}},
		{"overlong peer user", []Case{{"c", hardcoded.A, Endpoint{long, "w1"}, []string{"user"}}}},
		{"overlong peer instance", []Case{{"c", hardcoded.A, Endpoint{"alice", long}, []string{"user"}}}},
	} {
		if _, err := plan(Scenario{tc.cases}); err == nil {
			t.Fatalf("accepted invalid scenario: %s", tc.name)
		}
	}
}

func TestReportJSONShape(t *testing.T) {
	report, err := plan(Scenario{[]Case{hardcoded}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(raw); !strings.Contains(got, `"verdicts":[{"scope":"user","match":true},{"scope":"instance","match":false}]`) || strings.Contains(got, `"error"`) {
		t.Fatalf("unexpected JSON: %s", got)
	}
}
