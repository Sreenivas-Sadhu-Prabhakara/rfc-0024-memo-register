package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	if register([]Service{{1, 8, 8}, {3, 32, 8}}) != nil {
		t.Fatal("valid")
	}
	for _, s := range [][]Service{{{2, 8, 8}}, {{1, 0, 8}}, {{1, 8, 8}, {1, 32, 8}}} {
		if register(s) == nil {
			t.Fatal(s)
		}
	}
}
