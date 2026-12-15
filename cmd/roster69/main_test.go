package main

import "testing"

func TestModel(t *testing.T) {
	s := []string{"a", "b"}
	v, e := replace(s, "a", "c")
	if e != nil || v[0] != "c" || s[0] != "a" {
		t.Fatal(v, e)
	}
	for _, x := range [][2]string{{"x", "c"}, {"a", "b"}, {"a", "a"}} {
		if _, e = replace(s, x[0], x[1]); e == nil {
			t.Fatal(x)
		}
	}
}
