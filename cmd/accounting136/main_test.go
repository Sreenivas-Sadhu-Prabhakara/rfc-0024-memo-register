package main

import (
	"math"
	"reflect"
	"testing"
)

func TestReconcile(t *testing.T) {
	v, e := reconcile([]Event{{"1", "a", 3}, {"2", "a", 4}, {"3", "b", 0}}, map[string]int64{"a": 7, "c": 2})
	want := []Difference{{"b", 0, 0, false}, {"c", 0, 2, true}}
	if e != nil || !reflect.DeepEqual(v, want) {
		t.Fatal(v, e)
	}
}
func TestReject(t *testing.T) {
	for _, es := range [][]Event{{{"1", "a", 1}, {"1", "a", 1}}, {{"1", "a", -1}}, {{"", "a", 1}}, {{"1", "", 1}}, {{"1", "a", math.MaxInt64}, {"2", "a", 1}}} {
		if v, e := reconcile(es, nil); e == nil || v != nil {
			t.Fatal(es, v, e)
		}
	}
	if _, e := reconcile(nil, map[string]int64{"x": -1}); e == nil {
		t.Fatal("negative declaration")
	}
}
