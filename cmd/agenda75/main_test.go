package main

import "testing"

func TestModel(t *testing.T) {
	v, e := missing([]string{"accounting", "documentation"})
	if e != nil || len(v) != 2 || v[0] != "messaging" {
		t.Fatal(v, e)
	}
	if _, e = missing([]string{"access", "access"}); e == nil {
		t.Fatal("duplicate")
	}
}
