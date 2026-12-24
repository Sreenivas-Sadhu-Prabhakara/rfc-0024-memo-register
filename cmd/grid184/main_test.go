package main

import (
	"reflect"
	"testing"
)

func TestGrid(t *testing.T) {
	g, e := create(3, 2, 4)
	if e != nil || g.Set(2, 1, 3) != nil || g.Cells[5] != 3 {
		t.Fatal(g, e)
	}
	for _, a := range [][3]int{{3, 0, 1}, {0, 2, 1}, {-1, 0, 1}, {0, 0, 4}, {0, 0, -1}} {
		before := append([]int{}, g.Cells...)
		if g.Set(a[0], a[1], a[2]) == nil || !reflect.DeepEqual(before, g.Cells) {
			t.Fatal(a)
		}
	}
	if _, e = create(65, 1, 2); e == nil {
		t.Fatal("bound")
	}
}
