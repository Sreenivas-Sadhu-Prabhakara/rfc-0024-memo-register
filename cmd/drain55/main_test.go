package main

import "testing"

func TestDrain(t *testing.T) {
	for _, c := range []struct {
		q int
		o bool
		s string
	}{{1, false, "DATA-WAIT"}, {0, true, "DATA-WAIT"}, {1, true, "DATA-WAIT"}, {0, false, "CLS-WAIT"}} {
		s, e := closeState(c.q, c.o)
		if e != nil || s != c.s {
			t.Fatal(c, s, e)
		}
	}
	if _, e := closeState(-1, false); e == nil {
		t.Fatal("negative queue")
	}
}
