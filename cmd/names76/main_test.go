package main

import "testing"

func TestModel(t *testing.T) {
	m := map[string]string{"bank": "endpoint-a"}
	v, e := resolve("bank", m)
	if e != nil || v != "endpoint-a" {
		t.Fatal(v, e)
	}
	for _, n := range []string{"", "other"} {
		if _, e = resolve(n, m); e == nil {
			t.Fatal(n)
		}
	}
}
