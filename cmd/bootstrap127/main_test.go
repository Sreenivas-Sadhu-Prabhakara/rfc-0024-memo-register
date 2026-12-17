package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	if check([]string{"open", "allocate", "socket", "close"}) != nil {
		t.Fatal("valid")
	}
	for _, v := range [][]string{{"allocate", "open", "socket", "close"}, {"open", "close"}, {"open", "allocate", "socket", "close", "close"}} {
		if check(v) == nil {
			t.Fatal(v)
		}
	}
}
