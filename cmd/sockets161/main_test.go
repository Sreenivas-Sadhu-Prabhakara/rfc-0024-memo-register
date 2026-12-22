package main

import (
	"testing"
)

func TestSockets(t *testing.T) {
	for _, u := range []uint32{0, 2, 100, ^uint32(0) - 3} {
		v, e := allocate(u)
		if e != nil || v.Bootstrap == v.Receive || v.Receive&1 != 0 || v.Send&1 != 1 || v.Send-v.Bootstrap != 3 {
			t.Fatal(u, v, e)
		}
	}
	for _, u := range []uint32{1, ^uint32(0), ^uint32(0) - 1} {
		if _, e := allocate(u); e == nil {
			t.Fatal(u)
		}
	}
}
