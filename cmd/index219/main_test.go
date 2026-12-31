package main

import (
	"fmt"
	"testing"
)

func TestIndexReplacement(t *testing.T) {
	s := newStore()
	s.put("b", "open")
	s.put("a", "open")
	if x := s.query("open"); len(x) != 2 || x[0] != "a" {
		t.Fatal(x)
	}
	s.put("a", "closed")
	if x := s.query("open"); len(x) != 1 || x[0] != "b" {
		t.Fatal(x)
	}
	if len(s.query("closed")) != 1 {
		t.Fatal(s)
	}
}
func TestRejectAtomic(t *testing.T) {
	s := newStore()
	s.put("x", "open")
	if e := s.put("x", " "); e == nil || s.Rows["x"] != "open" {
		t.Fatal(s, e)
	}
	for i := 0; i < 999; i++ {
		s.put(fmt.Sprint(i), "open")
	}
	if e := s.put("overflow", "open"); e == nil {
		t.Fatal("limit")
	}
	if e := s.put("x", "closed"); e != nil {
		t.Fatal(e)
	}
}
