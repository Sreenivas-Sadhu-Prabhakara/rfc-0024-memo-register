package main

import "testing"

func TestModel(t *testing.T) {
	a, b, e := sockets([]byte{0, 0, 0, 2})
	if e != nil || a != 2 || b != 3 {
		t.Fatal(a, b, e)
	}
	for _, v := range [][]byte{nil, {0, 0, 0, 1}, {0, 0, 0, 0, 0}} {
		if _, _, e = sockets(v); e == nil {
			t.Fatal(v)
		}
	}
	a, b, e = sockets([]byte{255, 255, 255, 254})
	if e != nil || b != a+1 {
		t.Fatal(a, b, e)
	}
}
