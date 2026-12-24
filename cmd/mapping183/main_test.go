package main

import (
	"bytes"
	"testing"
)

func TestSubset(t *testing.T) {
	s := "^[]{}"
	v, e := encode(s)
	if e != nil || !bytes.Equal(v, []byte{0x71, 0xad, 0xbd, 0x8b, 0x9b}) {
		t.Fatal(v, e)
	}
	got, e := decode(v)
	if e != nil || got != s {
		t.Fatal(got, e)
	}
	if v, e = encode("[A"); e == nil || v != nil {
		t.Fatal("partial encoding")
	}
	if got, e = decode([]byte{0xad, 0}); e == nil || got != "" {
		t.Fatal("partial decoding")
	}
}
