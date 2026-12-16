package main

import "testing"

func TestModel(t *testing.T) {
	v, e := next([]string{"a", "b", "c"}, "c")
	if e != nil || v != "a" {
		t.Fatal(v, e)
	}
	if _, e = next([]string{"a", "a"}, "a"); e == nil {
		t.Fatal("duplicate")
	}
	if _, e = next(nil, "a"); e == nil {
		t.Fatal("empty")
	}
}
