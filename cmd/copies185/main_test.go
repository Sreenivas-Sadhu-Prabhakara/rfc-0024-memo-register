package main

import (
	"testing"
)

func TestBudget(t *testing.T) {
	v, e := budget(100, 80, 20)
	if e != nil || v != (Budget{Needed: 100}) {
		t.Fatal(v, e)
	}
	v, _ = budget(90, 80, 20)
	if v.Shortage != 10 || v.Surplus != 0 {
		t.Fatal(v)
	}
	v, _ = budget(110, 80, 20)
	if v.Surplus != 10 {
		t.Fatal(v)
	}
	if _, e = budget(-1, 1, 1); e == nil {
		t.Fatal("negative")
	}
	if _, e = budget(1000001, 1, 1); e == nil {
		t.Fatal("bound")
	}
}
