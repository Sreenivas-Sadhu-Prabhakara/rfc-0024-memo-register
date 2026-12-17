package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	for op := 0; op < 4; op++ {
		h, e := parse([]byte{byte(op), 1, 2})
		if e != nil || h.Opcode != byte(op) || (op != 0 && h.Bits != 258) || (op == 0 && h.Bits != 0) {
			t.Fatal(h, e)
		}
	}
	for _, b := range [][]byte{nil, {1, 0}, {4, 0, 0}, {1, 0, 0, 0}} {
		if _, e := parse(b); e == nil {
			t.Fatal(b)
		}
	}
}
