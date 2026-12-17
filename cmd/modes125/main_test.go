package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	m := Modes{"white", false}
	a, e := apply(m, "color", "red", false, true)
	if e != nil || a != m {
		t.Fatal(a, e)
	}
	a, e = apply(m, "dash", "on", true, true)
	if e != nil || !a.Dashed {
		t.Fatal(a, e)
	}
	a, e = apply(m, "dash", "bad", true, true)
	if e == nil || a != m {
		t.Fatal(a, e)
	}
}
