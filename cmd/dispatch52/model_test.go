package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func one(t *testing.T, roster, deliveries []string) Result {
	t.Helper()
	r, e := plan(Scenario{[]Case{{"case", roster, deliveries}}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

func TestAudit(t *testing.T) {
	for _, tc := range []struct {
		name       string
		roster     []string
		deliveries []string
		want       []string
	}{
		{"missing, duplicate and unexpected", []string{"a", "b"}, []string{"a", "a", "x"},
			[]string{"a: expected 1, got 2", "b: expected 1, got 0", "x: unexpected"}},
		{"exact single delivery", []string{"a"}, []string{"a"}, []string{}},
		{"exact set out of order", []string{"a", "b", "c"}, []string{"c", "a", "b"}, []string{}},
		{"nothing delivered at all", []string{"a", "b"}, nil,
			[]string{"a: expected 1, got 0", "b: expected 1, got 0"}},
		{"only unexpected recipients", []string{"a"}, []string{"a", "y", "y"},
			[]string{"y: unexpected"}},
		{"formerly hardcoded case", []string{"api", "cloud"}, []string{"api", "api", "extra"},
			[]string{"api: expected 1, got 2", "cloud: expected 1, got 0", "extra: unexpected"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := one(t, tc.roster, tc.deliveries)
			if !reflect.DeepEqual(got.Findings, tc.want) {
				t.Fatalf("findings = %q, want %q", got.Findings, tc.want)
			}
			if got.Reconciled != (len(tc.want) == 0) {
				t.Fatalf("reconciled = %v with findings %q", got.Reconciled, got.Findings)
			}
			if got.Expected != len(tc.roster) || got.Recorded != len(tc.deliveries) {
				t.Fatalf("counts = %d/%d, want %d/%d", got.Expected, got.Recorded, len(tc.roster), len(tc.deliveries))
			}
		})
	}
}

func TestCaseIndependenceAndOrder(t *testing.T) {
	r, e := plan(Scenario{[]Case{
		{"first", []string{"a"}, []string{"a", "a"}},
		{"second", []string{"a"}, []string{"a"}},
	}})
	if e != nil || len(r.Results) != 2 {
		t.Fatal(r, e)
	}
	if r.Results[0].Name != "first" || !reflect.DeepEqual(r.Results[0].Findings, []string{"a: expected 1, got 2"}) {
		t.Fatal(r.Results[0])
	}
	if r.Results[1].Name != "second" || !r.Results[1].Reconciled {
		t.Fatal("a finding leaked between cases", r.Results[1])
	}
}

func TestLimits(t *testing.T) {
	roster := make([]string, 200)
	deliveries := make([]string, 0, 1000)
	for i := range roster {
		roster[i] = fmt.Sprintf("recipient-%03d", i)
		deliveries = append(deliveries, roster[i])
	}
	got := one(t, roster, deliveries)
	if got.Expected != 200 || got.Recorded != 200 || !got.Reconciled {
		t.Fatal(got)
	}
}

func TestRejections(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Scenario
	}{
		{"no cases", Scenario{}},
		{"empty case list", Scenario{[]Case{}}},
		{"too many cases", Scenario{make([]Case, 21)}},
		{"blank case name", Scenario{[]Case{{"", []string{"a"}, nil}}}},
		{"padded case name", Scenario{[]Case{{" case ", []string{"a"}, nil}}}},
		{"oversized case name", Scenario{[]Case{{strings.Repeat("n", 101), []string{"a"}, nil}}}},
		{"duplicate case name", Scenario{[]Case{{"case", []string{"a"}, nil}, {"case", []string{"b"}, nil}}}},
		{"empty roster", Scenario{[]Case{{"case", nil, []string{"a"}}}}},
		{"oversized roster", Scenario{[]Case{{"case", make([]string, 201), nil}}}},
		{"too many deliveries", Scenario{[]Case{{"case", []string{"a"}, make([]string, 1001)}}}},
		{"duplicate roster entry", Scenario{[]Case{{"case", []string{"a", "a"}, nil}}}},
		{"blank roster entry", Scenario{[]Case{{"case", []string{"a", ""}, nil}}}},
		{"padded roster entry", Scenario{[]Case{{"case", []string{" a"}, nil}}}},
		{"oversized roster entry", Scenario{[]Case{{"case", []string{strings.Repeat("r", 101)}, nil}}}},
		{"blank delivery entry", Scenario{[]Case{{"case", []string{"a"}, []string{""}}}}},
		{"padded delivery entry", Scenario{[]Case{{"case", []string{"a"}, []string{"a "}}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if r, e := plan(tc.in); e == nil {
				t.Fatalf("accepted invalid input: %v", r)
			}
		})
	}
}
