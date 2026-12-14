package main

import "testing"

func TestModel(t *testing.T) {
	for _, c := range []struct {
		day   int
		hosts []bool
		want  bool
	}{{6, []bool{true}, false}, {7, []bool{true}, true}, {8, []bool{true, false}, false}, {8, nil, false}} {
		v, e := ready(0, c.day, c.hosts)
		if e != nil || v != c.want {
			t.Fatal(c, v, e)
		}
	}
	if _, e := ready(5, 4, nil); e == nil {
		t.Fatal("backward")
	}
}
