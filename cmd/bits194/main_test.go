package main

import (
	"strings"
	"testing"
)

func TestConcat(t *testing.T) {
	v, e := concat("101", "00")
	if e != nil || v != (Value{"B", 5, "10100"}) {
		t.Fatal(v, e)
	}
	v, e = concat("", "")
	if e != nil || v.Length != 0 {
		t.Fatal(v, e)
	}
	if _, e = concat("1x", "0"); e == nil {
		t.Fatal("invalid")
	}
	v, e = concat(strings.Repeat("1", 128), strings.Repeat("0", 128))
	if e != nil || v.Length != 256 {
		t.Fatal(e)
	}
	if _, e = concat(v.Bits, "1"); e == nil {
		t.Fatal("bound")
	}
}
