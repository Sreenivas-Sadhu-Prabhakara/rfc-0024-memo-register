package main

import (
	"testing"
)

func TestEdges(t *testing.T) {
	bs := []Button{{"a", 0, 0, 10, 10}, {"b", 10, 0, 20, 10}}
	r, e := hit(bs, 10, 0)
	if e != nil || r != "b" {
		t.Fatal(r, e)
	}
	r, e = hit(bs, 20, 0)
	if e != nil || r != "" {
		t.Fatal(r, e)
	}
}
func TestRejectLayout(t *testing.T) {
	for _, bs := range [][]Button{{{"a", 0, 0, 10, 10}, {"b", 9, 0, 20, 10}}, {{"a", 0, 0, 0, 10}}, {{"a", 0, 0, 10, 10}, {"a", 20, 0, 30, 10}}} {
		if _, e := hit(bs, 0, 0); e == nil {
			t.Fatal(bs)
		}
	}
	if _, e := hit(nil, 1000, 0); e == nil {
		t.Fatal("point")
	}
}
