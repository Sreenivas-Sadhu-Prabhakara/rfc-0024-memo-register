package main

import (
	"testing"
)

func TestEveryByte(t *testing.T) {
	for i := 0; i < 256; i++ {
		r := decode(byte(i))
		if i < 128 {
			if r.All || int(r.Numerator) != i || r.Denominator != 128 {
				t.Fatal(i, r)
			}
		} else if !r.All || r.Numerator != 0 || r.Denominator != 0 {
			t.Fatal(i, r)
		}
	}
}
