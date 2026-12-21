package main

import (
	"testing"
)

func TestBoundary(t *testing.T) {
	for _, tc := range []struct{ x, w int64 }{{9, 9}, {10, 10}, {11, 10}} {
		v, e := evaluate(Piece{1, 0}, Piece{0, 10}, 10, tc.x)
		if e != nil || v != tc.w {
			t.Fatal(tc, v, e)
		}
	}
	if _, e := evaluate(Piece{1, 0}, Piece{0, 11}, 10, 10); e == nil {
		t.Fatal("discontinuity")
	}
	if _, e := evaluate(Piece{}, Piece{}, 0, 1000001); e == nil {
		t.Fatal("bound")
	}
}
