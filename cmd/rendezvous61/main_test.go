package main

import "testing"

func TestModel(t *testing.T) {
	p := Pair{"s", "r"}
	v, e := transfer(p, p, []byte("ok"))
	if e != nil || string(v) != "ok" {
		t.Fatal(v, e)
	}
	if _, e = transfer(p, Pair{"x", "r"}, nil); e == nil {
		t.Fatal("mismatch")
	}
	if match(Pair{}, Pair{}) {
		t.Fatal("empty")
	}
}
