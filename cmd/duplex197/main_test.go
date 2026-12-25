package main

import (
	"testing"
)

func TestAtomic(t *testing.T) {
	r := Registry{"busy": true}
	if r.Reserve("free", "busy") == nil || r["free"] || len(r) != 1 {
		t.Fatal("partial reservation")
	}
	if r.Reserve("a", "b") != nil || !r["a"] || !r["b"] {
		t.Fatal(r)
	}
	for _, pair := range [][2]string{{"x", "x"}, {"", "y"}, {"a", "z"}} {
		n := len(r)
		if r.Reserve(pair[0], pair[1]) == nil || len(r) != n {
			t.Fatal(pair, r)
		}
	}
}
