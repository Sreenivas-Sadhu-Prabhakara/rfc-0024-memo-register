package main

import (
	"reflect"
	"testing"
)

func TestInventory(t *testing.T) {
	v, e := compatible([]Endpoint{{"a", nil, []string{"vector"}}, {"b", []string{"vector"}, nil}}, "vector")
	if e != nil || !reflect.DeepEqual(v, []string{"b"}) {
		t.Fatal(v, e)
	}
	if _, e = compatible([]Endpoint{{"a", []string{"v"}, []string{"v"}}}, "v"); e == nil {
		t.Fatal("contradiction")
	}
	if _, e = compatible([]Endpoint{{ID: "a"}, {ID: "a"}}, "v"); e == nil {
		t.Fatal("duplicate")
	}
}
