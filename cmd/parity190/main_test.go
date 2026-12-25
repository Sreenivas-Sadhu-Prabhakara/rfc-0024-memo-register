package main

import (
	"math/bits"
	"testing"
)

func TestParity(t *testing.T) {
	for i := 0; i < 128; i++ {
		v, e := encode(byte(i))
		got, e2 := decode(v)
		if e != nil || e2 != nil || int(got) != i || bits.OnesCount8(v)%2 != 0 {
			t.Fatal(i, v, e, e2)
		}
		for bit := 0; bit < 8; bit++ {
			if _, e := decode(v ^ (1 << bit)); e == nil {
				t.Fatal("single bit undetected")
			}
		}
	}
	if _, e := encode(128); e == nil {
		t.Fatal("range")
	}
}
