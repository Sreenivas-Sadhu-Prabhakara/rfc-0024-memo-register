package main

import (
	"testing"
)

func TestCanonical(t *testing.T) {
	r, e := normalize([]Host{{"z", 2}, {"a1", 1}})
	if e != nil || r[0].Name != "A1" {
		t.Fatal(r, e)
	}
}
func TestReject(t *testing.T) {
	for _, in := range [][]Host{{{"a", 1}, {"A", 2}}, {{"a", 1}, {"b", 1}}, {{"toolong", 1}}, {{"a-", 1}}, {{"a", 256}}} {
		if _, e := normalize(in); e == nil {
			t.Fatal(in)
		}
	}
}
