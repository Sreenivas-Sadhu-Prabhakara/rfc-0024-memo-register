package main

import (
	"testing"
)

func TestMismatch(t *testing.T) {
	r, e := lint([]Event{{"1971-10-14", "Wednesday"}, {"1971-10-10", "Sunday"}})
	if e != nil || len(r) != 1 {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, x := range []Event{{"1971-02-30", "Monday"}, {"1971-01-01", "Bad"}} {
		if _, e := lint([]Event{x}); e == nil {
			t.Fatal(x)
		}
	}
}
