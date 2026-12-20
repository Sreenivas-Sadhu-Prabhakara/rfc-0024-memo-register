package main

import (
	"strings"
	"testing"
)

func TestPadding(t *testing.T) {
	p := strings.Repeat("10", 16)
	for n := 32; n <= 128; n++ {
		v, e := encode(p, n)
		if e != nil || len(v) != n {
			t.Fatal(n, e)
		}
		got, e := decode(v)
		if e != nil || got != p {
			t.Fatal(n, got, e)
		}
	}
	for _, s := range []string{"", strings.Repeat("0", 32) + "1", strings.Repeat("0", 31) + "x"} {
		if _, e := decode(s); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := encode(p, 31); e == nil {
		t.Fatal("short")
	}
}
