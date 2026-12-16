package main

import "testing"

func TestModel(t *testing.T) {
	v, e := audit([]Reference{{"A", ""}, {"A", "https://example.test"}})
	if e != nil || len(v) != 2 {
		t.Fatal(v, e)
	}
	if _, e = audit([]Reference{{}}); e == nil {
		t.Fatal("missing title")
	}
}
