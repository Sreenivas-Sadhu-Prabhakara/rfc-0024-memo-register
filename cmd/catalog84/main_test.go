package main

import "testing"

func TestModel(t *testing.T) {
	v, e := gaps(4, []int{1, 3, 4})
	if e != nil || len(v) != 1 || v[0] != 2 {
		t.Fatal(v, e)
	}
	for _, v := range [][]int{{1, 1}, {0}, {5}} {
		if _, e = gaps(4, v); e == nil {
			t.Fatal(v)
		}
	}
}
