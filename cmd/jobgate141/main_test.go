package main

import (
	"testing"
)

func TestGate(t *testing.T) {
	j := Job{}
	if j.Start() == nil {
		t.Fatal("premature")
	}
	p := []string{"a"}
	_ = j.Supply(p)
	p[0] = "mutated"
	if j.Params[0] != "a" {
		t.Fatal("alias")
	}
	if j.Start() != nil || j.Start() == nil || j.Supply(nil) == nil {
		t.Fatal("transition")
	}
	k := Job{}
	_ = k.Supply(nil)
	if k.Start() != nil {
		t.Fatal("explicit empty")
	}
}
