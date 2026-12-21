package main

import (
	"reflect"
	"testing"
)

func TestEvidence(t *testing.T) {
	if v := blockers(Evidence{true, true, true, true}); len(v) != 0 {
		t.Fatal(v)
	}
	v := blockers(Evidence{Hardware: true})
	if !reflect.DeepEqual(v, []string{"OS migration", "NCP integration", "testing"}) {
		t.Fatal(v)
	}
	for i := 0; i < 16; i++ {
		e := Evidence{i&1 != 0, i&2 != 0, i&4 != 0, i&8 != 0}
		want := 4
		for b := 0; b < 4; b++ {
			if i&(1<<b) != 0 {
				want--
			}
		}
		if len(blockers(e)) != want {
			t.Fatal(i)
		}
	}
}
