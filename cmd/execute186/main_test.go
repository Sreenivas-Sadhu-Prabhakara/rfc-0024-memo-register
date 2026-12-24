package main

import (
	"testing"
)

func TestFailFast(t *testing.T) {
	v, e := execute(4, []bool{true, false, true, true})
	if e != nil || v != (Result{2, 1}) {
		t.Fatal(v, e)
	}
	for _, n := range []int{0, -1} {
		v, e = execute(n, []bool{true})
		if e != nil || v != (Result{1, -1}) {
			t.Fatal(n, v, e)
		}
	}
	if _, e = execute(3, []bool{true}); e == nil {
		t.Fatal("insufficient")
	}
	if _, e = execute(1001, nil); e == nil {
		t.Fatal("bound")
	}
}
