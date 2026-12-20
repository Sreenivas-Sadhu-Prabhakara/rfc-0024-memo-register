package main

import (
	"reflect"
	"testing"
)

func TestMissing(t *testing.T) {
	v, e := missing([]int{137, 139, 114}, []int{137, 137})
	if e != nil || !reflect.DeepEqual(v, []int{139, 114}) {
		t.Fatal(v, e)
	}
	for _, a := range [][]int{{0}, {1, 1}, {-1}} {
		if _, e := missing(a, nil); e == nil {
			t.Fatal(a)
		}
	}
	if _, e := missing(nil, []int{0}); e == nil {
		t.Fatal("invalid read")
	}
}
