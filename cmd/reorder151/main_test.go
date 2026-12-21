package main

import (
	"testing"
)

func TestOrders(t *testing.T) {
	for _, order := range [][]string{{"DATA", "INIT"}, {"INIT", "DATA"}} {
		s := State{}
		if s.Apply(order[0]) != nil || s.Ready() {
			t.Fatal(s)
		}
		if s.Apply(order[1]) != nil || !s.Ready() {
			t.Fatal(s)
		}
		old := s
		if s.Apply(order[0]) == nil || s != old || s.Apply("bad") == nil || s != old {
			t.Fatal("invalid mutation")
		}
	}
}
