package main

import (
	"testing"
)

func TestGate(t *testing.T) {
	v, e := audit(Plan{true, true, nil})
	if e != nil || len(v) != 0 {
		t.Fatal(v, e)
	}
	v, e = audit(Plan{Consumers: []string{"batch"}})
	if e != nil || len(v) != 3 {
		t.Fatal(v, e)
	}
	for _, cs := range [][]string{{""}, {"a", "a"}} {
		if _, e = audit(Plan{Consumers: cs}); e == nil {
			t.Fatal("bad consumers")
		}
	}
}
