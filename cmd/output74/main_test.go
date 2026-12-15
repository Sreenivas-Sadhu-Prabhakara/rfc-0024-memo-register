package main

import "testing"

func TestModel(t *testing.T) {
	for m := 0; m < 256; m++ {
		for c := 1; c <= 3; c++ {
			v, e := enabled(byte(m), c)
			if e != nil || v != (m&(128>>(c-1)) == 0) {
				t.Fatal(m, c, v, e)
			}
		}
	}
	for _, c := range []int{0, 4} {
		if _, e := enabled(0, c); e == nil {
			t.Fatal(c)
		}
	}
}
