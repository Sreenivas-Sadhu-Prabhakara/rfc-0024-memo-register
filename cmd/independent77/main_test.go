package main

import "testing"

func TestModel(t *testing.T) {
	for _, c := range []struct {
		e    Evidence
		want bool
	}{{Evidence{"a", "b", true}, true}, {Evidence{"a", "a", true}, false}, {Evidence{"a", "b", false}, false}} {
		v, e := audit(c.e)
		if e != nil || v != c.want {
			t.Fatal(c, v, e)
		}
	}
	if _, e := audit(Evidence{}); e == nil {
		t.Fatal("missing")
	}
}
