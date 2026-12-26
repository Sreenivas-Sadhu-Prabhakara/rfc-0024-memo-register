package main

import (
	"strings"
	"testing"
)

func TestOverlapAndAdjacent(t *testing.T) {
	r, e := conflicts([]Slot{{"a", 0, 60, []string{"z", "a"}}, {"b", 30, 90, []string{"a", "z"}}, {"c", 90, 120, []string{"a"}}})
	if e != nil || len(r) != 1 || strings.Join(r[0].Attendees, ",") != "a,z" {
		t.Fatal(r, e)
	}
}
func TestDifferentAttendees(t *testing.T) {
	r, e := conflicts([]Slot{{"a", 0, 60, []string{"a"}}, {"b", 0, 60, []string{"b"}}})
	if e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range [][]Slot{{{"a", 0, 0, nil}}, {{"a", -1, 2, nil}}, {{"a", 0, 2, nil}, {"a", 2, 3, nil}}, {{"a", 0, 2, []string{"x", "x"}}}, {{"a", 0, 2, []string{" "}}}, make([]Slot, 201)} {
		if _, e := conflicts(s); e == nil {
			t.Fatal(s)
		}
	}
}
