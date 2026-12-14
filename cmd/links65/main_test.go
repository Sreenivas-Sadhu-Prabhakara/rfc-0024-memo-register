package main

import "testing"

func TestModel(t *testing.T) {
	s := make([]string, 2)
	a, _ := allocate(s, "a")
	b, _ := allocate(s, "b")
	if a != 0 || b != 1 {
		t.Fatal(s)
	}
	if _, e := allocate(s, "c"); e == nil {
		t.Fatal("overflow")
	}
	s[0] = ""
	if a, e := allocate(s, "c"); e != nil || a != 0 {
		t.Fatal(a, e)
	}
}
