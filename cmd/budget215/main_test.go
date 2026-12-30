package main

import (
	"math"
	"testing"
)

func TestFitsBoundary(t *testing.T) {
	r, e := budget(64, 4096, 32, 16)
	if e != nil || r.RequiredWords != 8192 || !r.Fits {
		t.Fatal(r, e)
	}
	r, e = budget(64, 4097, 32, 16)
	if e != nil || r.Fits {
		t.Fatal(r, e)
	}
}
func TestInvalidOverflow(t *testing.T) {
	for _, x := range [][4]int64{{65, 0, 0, 0}, {1, -1, 0, 0}, {1, 0, math.MaxInt64, 1}, {64, math.MaxInt64, 1, 1}} {
		if _, e := budget(x[0], x[1], x[2], x[3]); e == nil {
			t.Fatal(x)
		}
	}
	r, e := budget(0, 1, 0, 0)
	if e != nil || r.RequiredWords != 1 {
		t.Fatal(r, e)
	}
}
