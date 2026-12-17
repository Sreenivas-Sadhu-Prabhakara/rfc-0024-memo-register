package main

import (
	"testing"
)

func TestModel(t *testing.T) {
	o := Operation{}
	o.step("start")
	o.step("timeout")
	if !o.Pending || o.Code != 252 {
		t.Fatal(o)
	}
	if o.step("start") == nil {
		t.Fatal("duplicate")
	}
	if o.step("complete") != nil || o.Pending {
		t.Fatal(o)
	}
	old := o
	if o.step("timeout") == nil || o != old {
		t.Fatal("bad timeout")
	}
}
