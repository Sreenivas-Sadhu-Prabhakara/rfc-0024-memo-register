package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	for cap := 0; cap <= 32; cap++ {
		for off := 0; off <= cap; off++ {
			if n, e := window(cap, off, cap-off); e != nil || n != cap-off {
				t.Fatal(cap, off, n, e)
			}
			if _, e := window(cap, off, cap-off+1); e == nil {
				t.Fatal("overrun")
			}
		}
	}
	if _, e := window(8, -1, 1); e == nil {
		t.Fatal("negative offset")
	}
	if n, e := window(8, 0, -1); e != nil || n != 0 {
		t.Fatal("nonpositive no-op")
	}
}
