package main

import "testing"

func TestModel(t *testing.T) {
	for _, k := range []string{"efficiency", "ease"} {
		v, _ := triage(k, true)
		if v != "defer" {
			t.Fatal(v)
		}
	}
	v, _ := triage("major-design", true)
	if v != "review-exception" {
		t.Fatal(v)
	}
	if _, e := triage("unknown", true); e == nil {
		t.Fatal("unknown")
	}
}
