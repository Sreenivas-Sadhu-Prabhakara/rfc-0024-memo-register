package main

import (
	"testing"
)

func TestAssembly(t *testing.T) {
	v, e := assemble([]Block{{"m", 11, false, true, "B"}, {"m", 10, true, false, "A"}})
	if e != nil || v != "AB" {
		t.Fatal(v, e)
	}
	for _, bs := range [][]Block{nil, {{"m", 1, true, false, "a"}, {"m", 3, false, true, "b"}}, {{"m", 1, true, false, "a"}, {"x", 2, false, true, "b"}}, {{"m", 1, true, false, "a"}, {"m", 1, false, true, "b"}}, {{"m", 1, false, true, "a"}}} {
		v, e = assemble(bs)
		if e == nil || v != "" {
			t.Fatal(bs, v, e)
		}
	}
	v, e = assemble([]Block{{"m", 42, true, true, "one"}})
	if e != nil || v != "one" {
		t.Fatal(v, e)
	}
}
