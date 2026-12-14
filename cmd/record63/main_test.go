package main

import "testing"

func TestModel(t *testing.T) {
	n, b, e := inspect([]byte{4, 9, 65})
	if e != nil || n != "your-local" || string(b) != "A" {
		t.Fatal(n, b, e)
	}
	for _, v := range [][]byte{nil, {4}, {6}} {
		if _, _, e = inspect(v); e == nil {
			t.Fatal(v)
		}
	}
}
