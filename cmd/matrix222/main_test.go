package main

import (
	"testing"
)

func TestDirectional(t *testing.T) {
	r, e := missing([]string{"a", "b"}, []Pair{{"a", "b"}, {"a", "b"}})
	if e != nil || len(r) != 1 || r[0] != (Pair{"b", "a"}) {
		t.Fatal(r, e)
	}
}
func TestReject(t *testing.T) {
	if _, e := missing([]string{"a", "a"}, nil); e == nil {
		t.Fatal("duplicate")
	}
	for _, p := range []Pair{{"a", "a"}, {"a", "x"}} {
		if _, e := missing([]string{"a", "b"}, []Pair{p}); e == nil {
			t.Fatal(p)
		}
	}
	if _, e := missing(make([]string, 101), nil); e == nil {
		t.Fatal("limit")
	}
}
