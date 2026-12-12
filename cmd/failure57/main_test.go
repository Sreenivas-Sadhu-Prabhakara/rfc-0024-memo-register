package main

import "testing"

func TestFailure(t *testing.T) {
	for _, c := range []struct {
		v, c, a bool
		k       string
		r       bool
	}{{false, false, false, "protocol-error", false}, {true, false, false, "resource-overflow", true}, {true, true, false, "refused", false}, {true, true, true, "accepted", false}} {
		d := classify(c.v, c.c, c.a)
		if d.Kind != c.k || d.Retry != c.r {
			t.Fatal(c, d)
		}
	}
	for i := 0; i <= 6; i++ {
		n, e := backoff(i)
		if e != nil || n != 1<<i {
			t.Fatal(i, n, e)
		}
	}
	for _, i := range []int{-1, 7} {
		if _, e := backoff(i); e == nil {
			t.Fatal(i)
		}
	}
}
