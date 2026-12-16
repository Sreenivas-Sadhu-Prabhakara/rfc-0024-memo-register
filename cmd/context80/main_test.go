package main

import "testing"

func TestModel(t *testing.T) {
	for _, ann := range []bool{false, true} {
		s := Session{Announced: ann}
		v, e := s.event("close")
		if e != nil || !s.Closed || (ann && v != "bootstrap-accepted") || (!ann && v != "refused") {
			t.Fatal(v, e)
		}
		if _, e = s.event("socket"); e == nil {
			t.Fatal("after close")
		}
	}
}
