package main

import (
	"testing"
)

func TestLayout(t *testing.T) {
	for p := uint32(0); p < 256; p++ {
		for tag := uint32(0); tag < 128; tag++ {
			for d := uint32(0); d < 2; d++ {
				s := Socket{p, tag, d}
				v, e := pack(s)
				got, e2 := unpack(v)
				if e != nil || e2 != nil || got != s {
					t.Fatal(s, v, e, e2)
				}
			}
		}
	}
	if _, e := pack(Socket{256, 0, 0}); e == nil {
		t.Fatal("program")
	}
	if _, e := pack(Socket{0, 128, 0}); e == nil {
		t.Fatal("tag")
	}
	if _, e := pack(Socket{0, 0, 2}); e == nil {
		t.Fatal("direction")
	}
	if _, e := unpack(65536); e == nil {
		t.Fatal("upper bits")
	}
}
