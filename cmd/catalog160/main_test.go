package main

import (
	"reflect"
	"testing"
)

func TestGaps(t *testing.T) {
	v, e := gaps(159, 161, []Entry{{159, "", true}, {160, "index", false}})
	if e != nil || !reflect.DeepEqual(v, []int{161}) {
		t.Fatal(v, e)
	}
	for _, es := range [][]Entry{{{159, "invented", true}}, {{160, "", false}}, {{160, "x", false}, {160, "x", false}}, {{162, "x", false}}} {
		if _, e = gaps(159, 161, es); e == nil {
			t.Fatal(es)
		}
	}
}
