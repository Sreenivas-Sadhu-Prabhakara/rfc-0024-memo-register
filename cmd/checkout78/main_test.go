package main

import "testing"

func TestModel(t *testing.T) {
	for bits := 0; bits < 8; bits++ {
		v := summary(Evidence{bits&1 != 0, bits&2 != 0, bits&4 != 0})
		want := 0
		for k := 0; k < 3; k++ {
			if bits&(1<<k) == 0 {
				want++
			}
		}
		if len(v) != want {
			t.Fatal(bits, v)
		}
	}
}
