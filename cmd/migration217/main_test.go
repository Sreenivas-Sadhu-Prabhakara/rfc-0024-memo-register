package main

import (
	"testing"
)

func TestNewAndOld(t *testing.T) {
	for _, p := range []Profile{{"RJE", "new", 0x201, false, true}, {"RJOR", "new", 0x301, false, true}, {"RJE", "old", 0x200, true, false}} {
		r, e := migration(p)
		if e != nil || len(r) != 0 {
			t.Fatal(r, e)
		}
	}
	r, e := migration(Profile{"RJE", "new", 0x200, true, false})
	if e != nil || len(r) != 3 {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, p := range []Profile{{"x", "new", 1, false, true}, {"RJE", "x", 1, false, true}, {"RJE", "new", -1, false, true}} {
		if _, e := migration(p); e == nil {
			t.Fatal(p)
		}
	}
}
