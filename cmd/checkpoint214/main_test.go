package main

import (
	"testing"
)

func TestScopeAndCounts(t *testing.T) {
	r, e := summarize("1971-08-21", "reset only", []Check{{"a", "verified", ""}, {"b", "comment", "partial"}})
	if e != nil || r.Counts["verified"] != 1 || r.ContinuousAvailability != "unproven" {
		t.Fatal(r, e)
	}
}
func TestReject(t *testing.T) {
	for _, cs := range [][]Check{{{"x", "comment", ""}}, {{"x", "pass", ""}}, {{"x", "verified", ""}, {"x", "unverified", ""}}} {
		if _, e := summarize("1971-08-21", "scope", cs); e == nil {
			t.Fatal(cs)
		}
	}
	if _, e := summarize("bad", "scope", nil); e == nil {
		t.Fatal("date")
	}
	if _, e := summarize("1971-08-21", " ", nil); e == nil {
		t.Fatal("scope")
	}
}
