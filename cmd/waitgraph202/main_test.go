package main

import (
	"strings"
	"testing"
)

func TestCycleWitness(t *testing.T) {
	r, e := cycle([]string{"a", "b", "c"}, []Edge{{"a", "b"}, {"b", "c"}, {"c", "a"}})
	if e != nil || strings.Join(r, ",") != "a,b,c,a" {
		t.Fatal(r, e)
	}
}
func TestAcyclicAndSelf(t *testing.T) {
	r, e := cycle([]string{"a", "b"}, []Edge{{"a", "b"}, {"a", "b"}})
	if e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
	r, e = cycle([]string{"a"}, []Edge{{"a", "a"}})
	if e != nil || len(r) != 2 {
		t.Fatal(r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, es := range [][]Edge{{{"a", "x"}}, {{"x", "a"}}} {
		if _, e := cycle([]string{"a"}, es); e == nil {
			t.Fatal(es)
		}
	}
	if _, e := cycle([]string{"a", "a"}, nil); e == nil {
		t.Fatal("duplicate")
	}
	if _, e := cycle([]string{" "}, nil); e == nil {
		t.Fatal("blank")
	}
	if _, e := cycle(make([]string, 257), nil); e == nil {
		t.Fatal("limit")
	}
}
