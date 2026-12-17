package main

import (
	"strings"
	"testing"
)

func TestModel(t *testing.T) {
	for width := 1; width <= 64; width++ {
		s := strings.Repeat("01", 67)
		v, tail, e := rechunk(s, width)
		if e != nil || strings.Join(v, "")+tail != s || len(tail) >= width {
			t.Fatal(width, v, tail, e)
		}
	}
	if _, _, e := rechunk("102", 3); e == nil {
		t.Fatal("invalid bit")
	}
	if _, _, e := rechunk("0", 0); e == nil {
		t.Fatal("zero width")
	}
}
