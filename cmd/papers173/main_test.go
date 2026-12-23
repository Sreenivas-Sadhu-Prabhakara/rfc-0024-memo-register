package main

import (
	"reflect"
	"testing"
)

func TestCoverage(t *testing.T) {
	v, e := coverage([]string{"integration", "experiments"}, []Paper{{"p", []string{"integration"}}})
	if e != nil || !reflect.DeepEqual(v, []string{"experiments"}) {
		t.Fatal(v, e)
	}
	for _, ps := range [][]Paper{{{"", []string{"x"}}}, {{"p", nil}}, {{"p", []string{"x", "x"}}}, {{"p", []string{"x"}}, {"p", []string{"y"}}}} {
		if _, e = coverage(nil, ps); e == nil {
			t.Fatal(ps)
		}
	}
}
