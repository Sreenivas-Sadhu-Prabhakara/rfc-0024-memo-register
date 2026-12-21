package main

import (
	"testing"
)

func TestAdmission(t *testing.T) {
	g := Gate{Limit: 2, Allowed: map[string]bool{"pilot": true}}
	a, e := g.Open("pilot")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := g.Open("pilot")
	if a == b {
		t.Fatal("duplicate ID")
	}
	if _, e = g.Open("pilot"); e == nil {
		t.Fatal("capacity")
	}
	if g.Close(a) != nil || g.Close(a) == nil {
		t.Fatal("close")
	}
	if _, e = g.Open("outsider"); e == nil {
		t.Fatal("site")
	}
	c, e := g.Open("pilot")
	if e != nil || c <= b {
		t.Fatal(c, e)
	}
}
