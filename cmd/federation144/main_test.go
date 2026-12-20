package main

import (
	"testing"
)

func TestMerge(t *testing.T) {
	v, e := merge([]Record{{"a", "z", "1"}, {"b", "z", "1"}, {"a", "a", "2"}})
	if e != nil || len(v) != 2 || v[0].Key != "a" {
		t.Fatal(v, e)
	}
	for _, rs := range [][]Record{{{"a", "x", "1"}, {"b", "x", "2"}}, {{"a", "x", "1"}, {"a", "x", "1"}}, {{"", "x", "1"}}} {
		v, e = merge(rs)
		if e == nil || v != nil {
			t.Fatal(rs, v, e)
		}
	}
}
