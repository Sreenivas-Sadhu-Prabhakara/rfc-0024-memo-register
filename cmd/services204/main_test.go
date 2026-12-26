package main

import (
	"testing"
)

func TestNamespaceAndCopy(t *testing.T) {
	in := []Service{{"z", "b", "reserved", 2}, {"a", "a", "assigned", 2}}
	r, e := registry(in)
	if e != nil || r[0].Namespace != "a" || in[0].Namespace != "z" {
		t.Fatal(r, e)
	}
}
func TestCollisions(t *testing.T) {
	for _, r := range [][]Service{{{"a", "x", "assigned", 1}, {"a", "y", "reserved", 1}}, {{"a", "x", "assigned", 1}, {"a", "x", "assigned", 2}}} {
		if _, e := registry(r); e == nil {
			t.Fatal(r)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, r := range []Service{{"", "x", "assigned", 1}, {"a", " ", "assigned", 1}, {"a", "x", "proposed", 1}, {"a", "x", "assigned", 0}, {"a", "x", "reserved", 65536}} {
		if _, e := registry([]Service{r}); e == nil {
			t.Fatal(r)
		}
	}
}
