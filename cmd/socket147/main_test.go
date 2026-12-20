package main

import (
	"testing"
)

func TestRoundtrip(t *testing.T) {
	for _, h := range []uint32{0, 255} {
		for _, u := range []uint32{0, 65535} {
			for p := uint32(0); p < 128; p++ {
				for d := uint32(0); d < 2; d++ {
					s := Socket{h, u, p, d}
					v, e := pack(s)
					if e != nil || unpack(v) != s || v&1 != d {
						t.Fatal(s, v, e)
					}
				}
			}
		}
	}
	for _, s := range []Socket{{256, 0, 0, 0}, {0, 65536, 0, 0}, {0, 0, 128, 0}, {0, 0, 0, 2}} {
		if _, e := pack(s); e == nil {
			t.Fatal(s)
		}
	}
	v, _ := pack(Socket{10, 0, 0, 1})
	if v != 0x0a000001 {
		t.Fatal(v)
	}
}
