package main

import (
	"reflect"
	"testing"
)

func TestFailure(t *testing.T) {
	s := Spool{}
	if s.Acknowledge() == nil {
		t.Fatal("order")
	}
	_ = s.Begin("a")
	_ = s.Acknowledge()
	_ = s.Begin("b")
	if s.Begin("c") == nil {
		t.Fatal("parallel")
	}
	s.Fail()
	if s.Current != "" || !reflect.DeepEqual(s.Accepted, []string{"a"}) {
		t.Fatal(s)
	}
	if s.Begin("a") == nil || s.Begin("b") != nil {
		t.Fatal("retry identity")
	}
}
