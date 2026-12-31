package main

import (
	"testing"
)

func TestCapabilities(t *testing.T) {
	r, e := eligible([]Site{{"edge", false, false, false}, {"host", true, true, true}, {"partial", true, true, false}})
	if e != nil || len(r) != 1 || r[0] != "host" {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	if _, e := eligible([]Site{{ID: "x"}, {ID: "x"}}); e == nil {
		t.Fatal("duplicate")
	}
	if _, e := eligible([]Site{{ID: " "}}); e == nil {
		t.Fatal("blank")
	}
}
