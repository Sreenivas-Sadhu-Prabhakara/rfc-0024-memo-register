package main

import (
	"testing"
)

func TestCoordinates(t *testing.T) {
	for _, n := range []uint32{1, 2, 100, 65536} {
		last := uint32(0)
		for f := 0; f < 65536; f++ {
			v, e := pixel(uint16(f), n)
			if e != nil || v >= n || v < last {
				t.Fatal(f, n, v, e)
			}
			last = v
		}
		v, _ := pixel(32768, n)
		if v != n/2 {
			t.Fatal("half", n, v)
		}
	}
	if _, e := pixel(0, 0); e == nil {
		t.Fatal("zero")
	}
	if _, e := pixel(0, 65537); e == nil {
		t.Fatal("bound")
	}
}
