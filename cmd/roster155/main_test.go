package main

import (
	"reflect"
	"testing"
)

func TestDiff(t *testing.T) {
	v, e := diff([]Person{{"a", "liaison"}, {"b", "agent"}}, []Person{{"a", "agent"}, {"c", "liaison"}})
	if e != nil || !reflect.DeepEqual(v, Diff{[]string{"c"}, []string{"b"}, []string{"a"}}) {
		t.Fatal(v, e)
	}
	for _, ps := range [][]Person{{{"", "a"}}, {{"a", ""}}, {{"a", "r"}, {"a", "r"}}} {
		if _, e := diff(nil, ps); e == nil {
			t.Fatal(ps)
		}
	}
}
