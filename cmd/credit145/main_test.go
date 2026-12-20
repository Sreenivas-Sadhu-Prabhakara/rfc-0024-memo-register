package main

import (
	"testing"
)

func TestCredit(t *testing.T) {
	for _, n := range []int{-1, 0, 33} {
		b := Budget{1, 32}
		if b.Consume(n) == nil || b != (Budget{1, 32}) {
			t.Fatal(n, b)
		}
	}
	b := Budget{1, 32}
	if b.Consume(32) != nil || b != (Budget{0, 0}) || b.Consume(1) == nil {
		t.Fatal(b)
	}
}
