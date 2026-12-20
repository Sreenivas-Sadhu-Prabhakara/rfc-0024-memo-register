package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestAudit(t *testing.T) {
	m := map[int]string{}
	for i := 0; i < 128; i++ {
		m[i] = fmt.Sprint(i)
	}
	v, e := audit(m)
	if e != nil || len(v) != 0 {
		t.Fatal(v, e)
	}
	delete(m, 42)
	v, e = audit(m)
	if e != nil || !reflect.DeepEqual(v, []int{42}) {
		t.Fatal(v, e)
	}
	m[42] = m[41]
	if _, e = audit(m); e == nil {
		t.Fatal("duplicate")
	}
	m[128] = "bad"
	if _, e = audit(m); e == nil {
		t.Fatal("range")
	}
}
