package main

import (
	"bytes"
	"testing"
)

func TestTransparent(t *testing.T) {
	p := []byte{}
	for i := 0; i < 256; i++ {
		p = append(p, byte(i))
	}
	for _, v := range [][]byte{nil, p, bytes.Repeat([]byte{0x90}, 4096)} {
		f, e := encode(v)
		if e != nil {
			t.Fatal(e)
		}
		got, e := decode(f)
		if e != nil || !bytes.Equal(got, v) {
			t.Fatal(e)
		}
	}
	for _, f := range [][]byte{{0xb1, 0x90}, {0xb1, 0x90, 4}, {0xb1, 0x90, 3, 0}, {0xb0, 0x90, 3}, {0xb1, 1}} {
		if _, e := decode(f); e == nil {
			t.Fatal(f)
		}
	}
	if _, e := encode(make([]byte, 4097)); e == nil {
		t.Fatal("bound")
	}
}
