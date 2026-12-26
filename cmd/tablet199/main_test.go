package main

import (
	"testing"
)

func TestWindowBoundaryAndCounts(t *testing.T) {
	r, e := filter([]Point{{10, 10}, {11, 11}, {13, 10}, {13, 11}}, 3)
	if e != nil || len(r.Points) != 2 || r.Points[1].RejectedBefore != 1 || r.TrailingRejected != 1 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestZeroAndEmpty(t *testing.T) {
	r, e := filter([]Point{{1, 1}, {1, 1}}, 0)
	if e != nil || len(r.Points) != 2 {
		t.Fatal(r, e)
	}
	r, e = filter(nil, 1)
	if e != nil || len(r.Points) != 0 {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, p := range [][]Point{{{0, 0}, {-1, 2}}, {{65536, 0}}, make([]Point, 4097)} {
		r, e := filter(p, 1)
		if e == nil || len(r.Points) != 0 {
			t.Fatal(r, e)
		}
	}
	for _, w := range []int{-1, 65536} {
		if _, e := filter(nil, w); e == nil {
			t.Fatal(w)
		}
	}
}
