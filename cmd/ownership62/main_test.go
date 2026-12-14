package main

import "testing"

func TestModel(t *testing.T) {
	p := Port{"a", 0}
	if p.handoff("a", "b", 0) != nil {
		t.Fatal(p)
	}
	old := p
	if p.handoff("a", "c", 0) == nil || p != old {
		t.Fatal(p)
	}
	if p.handoff("b", "c", 1) != nil {
		t.Fatal(p)
	}
}
