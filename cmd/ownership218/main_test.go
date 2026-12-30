package main

import (
	"testing"
)

func TestOwnership(t *testing.T) {
	c := Config{10, true}
	before := c
	if e := c.update("host", "status", 0); e == nil || c != before {
		t.Fatal(c, e)
	}
	if e := c.update("host", "interval", 20); e != nil || !c.Status {
		t.Fatal(c, e)
	}
	if e := c.update("ncc", "status", 0); e != nil || c.Status {
		t.Fatal(c, e)
	}
}
func TestInvalidAtomic(t *testing.T) {
	for _, x := range []struct {
		a, k string
		v    int
	}{{"x", "status", 0}, {"ncc", "status", 2}, {"host", "interval", 0}, {"ncc", "unknown", 1}} {
		c := Config{10, true}
		before := c
		if e := c.update(x.a, x.k, x.v); e == nil || c != before {
			t.Fatal(x, c, e)
		}
	}
}
