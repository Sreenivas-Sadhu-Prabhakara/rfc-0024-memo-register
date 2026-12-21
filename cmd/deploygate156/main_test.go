package main

import (
	"reflect"
	"testing"
)

func TestGate(t *testing.T) {
	v := inspect(Deployment{Hardware: true})
	if !reflect.DeepEqual(v, []string{"software unchecked", "installation incomplete"}) {
		t.Fatal(v)
	}
	if len(inspect(Deployment{true, true, true})) != 0 {
		t.Fatal("ready")
	}
	if len(inspect(Deployment{})) != 3 {
		t.Fatal("empty")
	}
}
