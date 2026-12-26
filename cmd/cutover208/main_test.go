package main

import (
	"testing"
)

func TestAddressRoundTrip(t *testing.T) {
	for imp := 1; imp <= 63; imp++ {
		for h := 0; h < 4; h++ {
			a, e := address(imp, h)
			if e != nil || a&63 != imp || a>>6 != h {
				t.Fatal(imp, h, a, e)
			}
		}
	}
	for _, p := range [][2]int{{0, 0}, {64, 0}, {1, -1}, {1, 4}} {
		if _, e := address(p[0], p[1]); e == nil {
			t.Fatal(p)
		}
	}
}
func TestAtomicSwapBoundary(t *testing.T) {
	bs := []Binding{{"a", 5, 0, 0, 100}, {"b", 5, 1, 0, 100}, {"a", 5, 1, 100, 200}, {"b", 5, 0, 100, 200}}
	before, e := activeAt(bs, 99)
	after, e2 := activeAt(bs, 100)
	if e != nil || e2 != nil || before[0].Address != 5 || after[0].Address != 69 {
		t.Fatal(before, after, e, e2)
	}
	r, e := activeAt(bs, 200)
	if e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
}
func TestRejectOverlapAndInvalid(t *testing.T) {
	for _, bs := range [][]Binding{{{"a", 1, 0, 0, 10}, {"b", 1, 0, 9, 20}}, {{"a", 1, 0, 0, 10}, {"a", 2, 0, 9, 20}}, {{" ", 1, 0, 0, 10}}, {{"a", 1, 0, 1, 1}}, {{"a", 1, 0, -1, 2}}} {
		if _, e := activeAt(bs, 0); e == nil {
			t.Fatal(bs)
		}
	}
	if _, e := activeAt(nil, -1); e == nil {
		t.Fatal("time")
	}
}
