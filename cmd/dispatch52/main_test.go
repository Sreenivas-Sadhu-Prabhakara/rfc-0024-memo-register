package main

import (
	"reflect"
	"testing"
)

func TestAudit(t *testing.T) {
	r, e := audit([]string{"a", "b"}, []string{"a", "a", "x"})
	if e != nil || !reflect.DeepEqual(r, []string{"a: expected 1, got 2", "b: expected 1, got 0", "x: unexpected"}) {
		t.Fatal(r, e)
	}
	r, e = audit([]string{"a"}, []string{"a"})
	if e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
	if _, e = audit([]string{"a", "a"}, nil); e == nil {
		t.Fatal("duplicate roster")
	}
}
