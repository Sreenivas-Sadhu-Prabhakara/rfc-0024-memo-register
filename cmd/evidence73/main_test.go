package main

import "testing"

func TestModel(t *testing.T) {
	for _, c := range []struct {
		n    bool
		s    int
		want string
	}{{true, 0, "review-necessity"}, {false, 0, "gather-operational-evidence"}, {false, 10, "review-with-evidence"}} {
		v, e := decision(c.n, c.s)
		if e != nil || v != c.want {
			t.Fatal(c, v, e)
		}
	}
	if _, e := decision(false, -1); e == nil {
		t.Fatal("negative")
	}
}
