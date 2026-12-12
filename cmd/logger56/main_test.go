package main

import (
	"strings"
	"testing"
)

func TestTrace(t *testing.T) {
	s, e := trace(2, 4)
	if e != nil || len(s) != 6 || !strings.Contains(s[2], "5 -> local:2") || !strings.Contains(s[3], "3 -> remote:4") {
		t.Fatal(s, e)
	}
	for _, n := range []uint32{0, 1, 3, ^uint32(0)} {
		if _, e := trace(n, 4); e == nil {
			t.Fatal(n)
		}
	}
	if _, e := trace(2, 3); e == nil {
		t.Fatal("odd remote")
	}
}
