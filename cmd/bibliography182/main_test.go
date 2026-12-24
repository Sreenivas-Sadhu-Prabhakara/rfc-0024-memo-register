package main

import (
	"testing"
)

func TestBibliography(t *testing.T) {
	a := Report{"a", "1", "study"}
	v, e := merge([]Report{{"b", "1", "other"}, a, a})
	if e != nil || len(v) != 2 || v[0] != a {
		t.Fatal(v, e)
	}
	if v, e = merge([]Report{a, {"a", "1", "different"}}); e == nil || v != nil {
		t.Fatal("conflict")
	}
	if _, e = merge([]Report{{"a", "", "x"}}); e == nil {
		t.Fatal("identity")
	}
}
