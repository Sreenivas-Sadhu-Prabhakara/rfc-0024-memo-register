package main

import (
	"strings"
	"testing"
)

func TestModel(t *testing.T) {
	a, e := canonical("file number 1")
	b, _ := canonical("FILE NUMBER 1")
	if e != nil || a != b {
		t.Fatal(a, b, e)
	}
	for _, s := range []string{"", strings.Repeat("x", 37), "a/b", "José"} {
		if _, e := canonical(s); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := canonical(strings.Repeat("a", 36)); e != nil {
		t.Fatal(e)
	}
}
