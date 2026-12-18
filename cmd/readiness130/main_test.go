package main

import (
	"reflect"
	"testing"
)

func TestReadiness(t *testing.T) {
	v, e := ready([]Task{{"spec", true, nil}, {"build", false, []string{"spec"}}, {"test", false, []string{"build"}}, {"docs", false, nil}})
	if e != nil || !reflect.DeepEqual(v, []string{"build", "docs"}) {
		t.Fatal(v, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, v := range [][]Task{{{"a", false, []string{"missing"}}}, {{"a", false, []string{"b"}}, {"b", false, []string{"a"}}}, {{"a", false, nil}, {"a", true, nil}}, {{"", false, nil}}, {{"a", false, []string{"b", "b"}}, {"b", true, nil}}} {
		if _, e := ready(v); e == nil {
			t.Fatal(v)
		}
	}
}
