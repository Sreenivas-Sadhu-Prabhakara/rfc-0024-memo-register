package main

import (
	"testing"
)

func TestReuse(t *testing.T) {
	d := Directory{}
	a, e := d.Register("payments", 7)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.Register("other", 7); e == nil {
		t.Fatal("collision")
	}
	if e = d.Release(a); e != nil {
		t.Fatal(e)
	}
	b, _ := d.Register("payments", 7)
	if d.Resolve(a) || !d.Resolve(b) || a.Generation == b.Generation {
		t.Fatal("stale lookup accepted")
	}
	if d.Release(a) == nil || !d.Resolve(b) {
		t.Fatal("stale release mutated current")
	}
	if _, e = d.Register("", 8); e == nil {
		t.Fatal("empty name")
	}
}
func TestExhaustion(t *testing.T) {
	d := Directory{Next: ^uint64(0)}
	if _, e := d.Register("x", 0); e == nil || len(d.Entries) != 0 {
		t.Fatal("wrapped generation")
	}
}
