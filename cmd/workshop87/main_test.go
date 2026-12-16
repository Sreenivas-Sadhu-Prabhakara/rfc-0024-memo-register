package main

import "testing"

func TestModel(t *testing.T) {
	v, e := budget(960, 180, []int{120, 120})
	if e != nil || v != 540 {
		t.Fatal(v, e)
	}
	if _, e = budget(60, 30, []int{40}); e == nil {
		t.Fatal("overbooked")
	}
	if _, e = budget(60, 30, []int{0}); e == nil {
		t.Fatal("zero talk")
	}
}
