package main

import (
	"testing"
)

func TestUniqueAmbiguous(t *testing.T) {
	r, e := resolve([]string{"SIN", "SORT", "STATE"}, "si")
	if e != nil || r != "SIN" {
		t.Fatal(r, e)
	}
	if _, e := resolve([]string{"SIN", "SORT"}, "s"); e == nil {
		t.Fatal("ambiguous")
	}
	if _, e := resolve([]string{"SIN"}, "z"); e == nil {
		t.Fatal("unknown")
	}
}
func TestInvalid(t *testing.T) {
	for _, q := range []string{"", "S1", "é"} {
		if _, e := resolve([]string{"SIN"}, q); e == nil {
			t.Fatal(q)
		}
	}
	if _, e := resolve([]string{"sin", "SIN"}, "si"); e == nil {
		t.Fatal("duplicate")
	}
	if _, e := resolve([]string{"SIN", "bad name"}, "si"); e == nil {
		t.Fatal("dictionary")
	}
}
