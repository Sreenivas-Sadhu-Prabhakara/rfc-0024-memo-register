package main

import (
	"math"
	"testing"
)

func TestUnits(t *testing.T) {
	a, _ := micros("old", 5)
	b, _ := micros("new", 5)
	if a != 500 || b != 4000 {
		t.Fatal(a, b)
	}
}
func TestBounds(t *testing.T) {
	for _, v := range []string{"old", "new"} {
		if _, e := micros(v, math.MaxInt64); e == nil {
			t.Fatal(v)
		}
		if x, e := micros(v, 0); e != nil || x != 0 {
			t.Fatal(x, e)
		}
	}
	if _, e := micros("bad", 1); e == nil {
		t.Fatal("version")
	}
	if _, e := micros("new", -1); e == nil {
		t.Fatal("negative")
	}
}
