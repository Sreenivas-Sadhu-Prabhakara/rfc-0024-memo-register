package main

import "testing"

func TestModel(t *testing.T) {
	a, b, e := compare(100, 50, 10, 80)
	if e != nil || a != 40 || b != 80 {
		t.Fatal(a, b, e)
	}
	if _, _, e = compare(10, 11, 0, 1); e == nil {
		t.Fatal("overreservation")
	}
}
