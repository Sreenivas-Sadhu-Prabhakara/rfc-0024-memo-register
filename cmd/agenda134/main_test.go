package main

import (
	"reflect"
	"testing"
)

func TestAllocation(t *testing.T) {
	v, e := allocate([]Talk{{"a", 1}, {"b", 1}, {"c", 1}}, 2)
	if e != nil || !reflect.DeepEqual(v, []int{1, 1, 0}) {
		t.Fatal(v, e)
	}
	for b := 0; b <= 100; b++ {
		v, e = allocate([]Talk{{"a", 2}, {"b", 3}, {"c", 7}}, b)
		sum := 0
		for _, x := range v {
			sum += x
		}
		if e != nil || sum != b {
			t.Fatal(b, v, e)
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, v := range [][]Talk{nil, {{"a", 0}}, {{"a", 1}, {"a", 2}}, {{"", 1}}, {{"a", 10001}}} {
		if _, e := allocate(v, 5); e == nil {
			t.Fatal(v)
		}
	}
	if _, e := allocate([]Talk{{"a", 1}}, -1); e == nil {
		t.Fatal("negative budget")
	}
}
