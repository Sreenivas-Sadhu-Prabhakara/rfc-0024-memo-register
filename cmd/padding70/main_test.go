package main

import "testing"

func TestModel(t *testing.T) {
	for k := 0; k < 64; k++ {
		w := uint64(1) << k
		v, e := low(w)
		if e != nil || v != w {
			t.Fatal(k, v, e)
		}
	}
	for w := uint64(1); w < 65536; w++ {
		v, _ := low(w)
		if v == 0 || v&(v-1) != 0 || w&v == 0 || w%(v*2) != v {
			t.Fatal(w, v)
		}
	}
	if _, e := low(0); e == nil {
		t.Fatal("zero")
	}
}
