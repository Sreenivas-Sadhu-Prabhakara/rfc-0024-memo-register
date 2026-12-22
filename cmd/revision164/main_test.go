package main

import (
	"testing"
)

func TestLatest(t *testing.T) {
	v, e := latest([]Revision{{"b", 1, "May"}, {"a", 1, "June"}, {"b", 2, "July"}})
	if e != nil || len(v) != 2 || v[0].Task != "a" || v[1].Value != "July" {
		t.Fatal(v, e)
	}
	for _, rs := range [][]Revision{{{"x", 2, "a"}, {"x", 1, "b"}}, {{"x", 1, "a"}, {"x", 1, "b"}}, {{"", 1, "a"}}} {
		if v, e = latest(rs); e == nil || v != nil {
			t.Fatal(rs, v, e)
		}
	}
}
