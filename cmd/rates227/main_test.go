package main

import (
	"testing"
)

func TestPublishedArithmetic(t *testing.T) {
	r, e := goodput(375, 80, 30000)
	if e != nil || r != "8000" {
		t.Fatal(r, e)
	}
	r, e = goodput(509, 80, 20000)
	if e != nil || r != "16288" {
		t.Fatal(r, e)
	}
}
func TestFractionAndLarge(t *testing.T) {
	r, e := goodput(1, 1, 3)
	if e != nil || r != "8000/3" {
		t.Fatal(r, e)
	}
	if _, e := goodput(1000000000, 1000000000, 1); e != nil {
		t.Fatal(e)
	}
	for _, x := range [][3]int64{{0, 1, 1}, {1, -1, 1}, {1, 1, 0}} {
		if _, e := goodput(x[0], x[1], x[2]); e == nil {
			t.Fatal(x)
		}
	}
}
