package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	v, e := missing([]string{"vector", "color"}, []string{"vector"})
	if e != nil || len(v) != 1 || v[0] != "color" {
		t.Fatal(v, e)
	}
	if _, e = missing([]string{"x", "x"}, nil); e == nil {
		t.Fatal("duplicate")
	}
}
