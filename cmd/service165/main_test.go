package main

import (
	"testing"
)

func TestServices(t *testing.T) {
	if validate([]Service{{1, 8, 8}, {3, 255, 1}}) != nil {
		t.Fatal("valid")
	}
	for _, ss := range [][]Service{{{2, 8, 8}}, {{1, 0, 8}}, {{1, 8, 256}}, {{1, 8, 8}, {1, 8, 8}}, {{1, 8, 8}, {1, 32, 32}}} {
		if validate(ss) == nil {
			t.Fatal(ss)
		}
	}
}
