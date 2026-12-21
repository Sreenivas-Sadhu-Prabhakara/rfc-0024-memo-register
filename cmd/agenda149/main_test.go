package main

import (
	"testing"
)

func TestMove(t *testing.T) {
	a := []Item{{"planning", "Monday"}, {"other", "Sunday"}}
	v, e := move(a, "planning", "Monday", "Tuesday")
	if e != nil || v[0].Session != "Tuesday" || a[0].Session != "Monday" || v[1] != a[1] {
		t.Fatal(v, e)
	}
	for _, x := range []struct {
		a          []Item
		topic, old string
	}{{a, "missing", "Monday"}, {a, "planning", "wrong"}, {append(a, a[0]), "planning", "Monday"}} {
		if v, e = move(x.a, x.topic, x.old, "Tuesday"); e == nil || v != nil {
			t.Fatal(x, v, e)
		}
	}
}
