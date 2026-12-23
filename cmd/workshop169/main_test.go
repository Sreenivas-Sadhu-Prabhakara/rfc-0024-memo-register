package main

import (
	"fmt"
	"testing"
)

func TestCapacity(t *testing.T) {
	ps := []Participant{}
	for i := 0; i < 65; i++ {
		ps = append(ps, Participant{fmt.Sprint(i), "protocols"})
	}
	if validate(ps) != nil {
		t.Fatal("65 rejected")
	}
	if validate(append(ps, Participant{"extra", "systems"})) == nil {
		t.Fatal("66 accepted")
	}
	if validate([]Participant{{"a", "x"}, {"a", "y"}}) == nil || validate([]Participant{{"a", ""}}) == nil {
		t.Fatal("invalid entries")
	}
}
