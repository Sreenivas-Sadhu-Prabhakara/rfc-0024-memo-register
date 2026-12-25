package main

import (
	"reflect"
	"testing"
)

func TestCapabilities(t *testing.T) {
	v, e := eligible([]string{"text", "pointing"}, []Terminal{{"basic", []string{"text"}}, {"rich", []string{"pointing", "text"}}})
	if e != nil || !reflect.DeepEqual(v, []string{"rich"}) {
		t.Fatal(v, e)
	}
	if _, e = eligible([]string{"x", "x"}, nil); e == nil {
		t.Fatal("requirement")
	}
	if _, e = eligible(nil, []Terminal{{"x", []string{"a", "a"}}}); e == nil {
		t.Fatal("capability")
	}
	if _, e = eligible(nil, []Terminal{{ID: "x"}, {ID: "x"}}); e == nil {
		t.Fatal("ID")
	}
}
