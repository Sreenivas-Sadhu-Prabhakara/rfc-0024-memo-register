package main

import (
	"testing"
)

func TestNamespace(t *testing.T) {
	r := Registry{}
	a, b := Key{1, 7}, Key{2, 7}
	if r.Claim(a, "a") != nil || r.Claim(b, "b") != nil {
		t.Fatal(r)
	}
	if r.Claim(a, "c") == nil || r.Release(a, "wrong") == nil || r[a] != "a" {
		t.Fatal("ownership")
	}
	if r.Release(a, "a") != nil || r.Release(a, "a") == nil {
		t.Fatal("release")
	}
	if r.Claim(a, "a") != nil {
		t.Fatal("repeatable")
	}
}
