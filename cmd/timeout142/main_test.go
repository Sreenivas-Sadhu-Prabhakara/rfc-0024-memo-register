package main

import (
	"testing"
)

func TestLateClose(t *testing.T) {
	c := Connection{}
	_ = c.Begin()
	old := c.Generation
	if c.Begin() == nil {
		t.Fatal("double open")
	}
	if !c.Close(old) {
		t.Fatal("timeout")
	}
	_ = c.Begin()
	if c.Close(old) || !c.Open {
		t.Fatal("stale close")
	}
	if !c.Close(c.Generation) || c.Close(c.Generation) {
		t.Fatal("close")
	}
	c.Generation = ^uint64(0)
	if c.Begin() == nil {
		t.Fatal("wrap")
	}
}
