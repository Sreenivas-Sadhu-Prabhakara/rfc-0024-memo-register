package main

import (
	"math"
	"testing"
)

func TestCredit(t *testing.T) {
	c := Credit{}
	if c.Send(1) == nil {
		t.Fatal("sent before grant")
	}
	c.Grant(128)
	if c.Send(129) == nil || c.Bits != 128 {
		t.Fatal(c)
	}
	if c.Send(128) != nil || c.Bits != 0 {
		t.Fatal(c)
	}
	c.Grant(math.MaxUint64)
	if c.Grant(1) == nil || c.Bits != math.MaxUint64 {
		t.Fatal(c)
	}
}
