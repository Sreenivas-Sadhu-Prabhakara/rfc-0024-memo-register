package main

import "testing"

func TestDecisions(t *testing.T) {
	for _, c := range []struct {
		n       int
		c, a, p bool
		want    string
	}{{10, false, true, true, "review"}, {11, true, true, true, "stopped"}, {11, false, false, true, "undecided"}, {11, false, true, false, "awaiting-authority"}, {11, false, true, true, "publish"}} {
		s, e := decide(c.n, 10, c.c, c.a, c.p)
		if e != nil || s != c.want {
			t.Fatal(c, s, e)
		}
	}
	if _, e := decide(-1, 10, false, false, false); e == nil {
		t.Fatal("negative")
	}
}
