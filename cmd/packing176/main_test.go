package main

import (
	"testing"
)

func TestPacking(t *testing.T) {
	for w := int64(1); w <= 255; w++ {
		for n := int64(0); n < 512; n++ {
			v, e := packing(n, w)
			if e != nil || v.Filler < 0 || v.Filler >= w || v.Groups*w != n+v.Filler {
				t.Fatal(n, w, v, e)
			}
		}
	}
	for _, a := range [][2]int64{{-1, 8}, {1, 0}, {1, 256}, {1000000001, 8}} {
		if _, e := packing(a[0], a[1]); e == nil {
			t.Fatal(a)
		}
	}
}
