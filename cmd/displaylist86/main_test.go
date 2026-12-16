package main

import "testing"

func TestModel(t *testing.T) {
	if validate(Lists{0: {1, 1}, 1: {}}, 0) != nil {
		t.Fatal("shared leaf")
	}
	for _, v := range []Lists{{0: {0}}, {0: {1}}, {0: {1}, 1: {0}}} {
		if validate(v, 0) == nil {
			t.Fatal(v)
		}
	}
}
