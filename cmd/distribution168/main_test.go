package main

import (
	"reflect"
	"testing"
)

func TestPlan(t *testing.T) {
	rs := []Recipient{{"b", "B"}, {"a", "A"}, {"a", "C"}}
	v, e := plan("site", rs)
	if e != nil || !reflect.DeepEqual(v, []string{"a"}) {
		t.Fatal(v, e)
	}
	v, e = plan("NIC", rs)
	if e != nil || !reflect.DeepEqual(v, []string{"a", "b"}) {
		t.Fatal(v, e)
	}
	if _, e = plan("other", rs); e == nil {
		t.Fatal("origin")
	}
	if _, e = plan("site", []Recipient{{"x", "Z"}}); e == nil {
		t.Fatal("group")
	}
}
