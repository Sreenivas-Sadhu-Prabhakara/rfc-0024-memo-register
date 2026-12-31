package main

import (
	"testing"
)

func TestInvariants(t *testing.T) {
	for b := int64(1); b <= 64; b++ {
		for n := int64(0); n < 1024; n++ {
			p, e := padding(n, b)
			if e != nil || p < 0 || p >= b || (n+p)%b != 0 {
				t.Fatal(n, b, p, e)
			}
		}
	}
}
func TestExtremeAndInvalid(t *testing.T) {
	p, e := padding(9223372036854775807, 8)
	if e != nil || p != 1 {
		t.Fatal(p, e)
	}
	for _, x := range [][2]int64{{-1, 8}, {1, 0}, {1, 4097}} {
		if _, e := padding(x[0], x[1]); e == nil {
			t.Fatal(x)
		}
	}
}
