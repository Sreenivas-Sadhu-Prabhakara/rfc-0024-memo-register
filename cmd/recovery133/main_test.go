package main

import (
	"testing"
)

func TestDecisionTable(t *testing.T) {
	for bits := 0; bits < 32; bits++ {
		f := Failure{bits&1 != 0, bits&2 != 0, bits&4 != 0, bits&8 != 0, bits&16 != 0}
		got := recovery(f)
		switch got {
		case "none":
			if f.Error {
				t.Fatal(f)
			}
		case "transaction-abort":
			if !f.Error || !f.Boundaries || !f.Duplex || !f.OneSide {
				t.Fatal(f)
			}
		case "resynchronize":
			if !f.Error || !f.CanFlush || (f.Boundaries && f.Duplex && f.OneSide) {
				t.Fatal(f)
			}
		case "reconnect":
			if !f.Error || f.CanFlush || (f.Boundaries && f.Duplex && f.OneSide) {
				t.Fatal(f)
			}
		default:
			t.Fatal(got)
		}
	}
}
