package main

import "testing"

func TestModel(t *testing.T) {
	v, e := rewrite("abba", []Rule{{"ab", "X"}, {"a", "A"}, {"b", "B"}})
	if e != nil || v != "XBA" {
		t.Fatal(v, e)
	}
	if _, e = rewrite("z", []Rule{{"a", "b"}}); e == nil {
		t.Fatal("unmatched")
	}
	if _, e = rewrite("a", []Rule{{"", "x"}}); e == nil {
		t.Fatal("empty")
	}
}
