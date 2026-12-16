package main

import "testing"

func TestModel(t *testing.T) {
	if allow(false, 32) == nil || allow(true, -1) == nil || allow(true, 32) != nil {
		t.Fatal("allocation gate")
	}
}
