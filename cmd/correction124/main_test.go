package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	v, e := apply("command: RTS (1.)", "RTS (1.)", "STR (1.)")
	if e != nil || v != "command: STR (1.)" {
		t.Fatal(v, e)
	}
	for _, s := range []string{"absent", "RTS RTS"} {
		if _, e = apply(s, "RTS", "STR"); e == nil {
			t.Fatal(s)
		}
	}
}
