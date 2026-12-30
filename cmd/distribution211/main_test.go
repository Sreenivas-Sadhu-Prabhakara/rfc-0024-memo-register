package main

import (
	"strings"
	"testing"
)

func TestSiteAndNIC(t *testing.T) {
	rs := []Recipient{{"z", "A"}, {"a", "B"}, {"c", "C"}, {"z", "B"}}
	r, e := plan("site", rs)
	if e != nil || strings.Join(r, ",") != "z" {
		t.Fatal(r, e)
	}
	r, e = plan("nic", rs)
	if e != nil || strings.Join(r, ",") != "a,c,z" {
		t.Fatal(r, e)
	}
}
func TestInvalidAllValidated(t *testing.T) {
	for _, rs := range [][]Recipient{{{"x", "A"}, {" ", "C"}}, {{"x", "D"}}, make([]Recipient, 1001)} {
		if _, e := plan("site", rs); e == nil {
			t.Fatal(rs)
		}
	}
	if _, e := plan("bad", nil); e == nil {
		t.Fatal("sender")
	}
}
func TestEmptyAndDedup(t *testing.T) {
	r, e := plan("nic", nil)
	if e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
	r, e = plan("site", []Recipient{{"x", "A"}, {"x", "A"}})
	if e != nil || len(r) != 1 {
		t.Fatal(r, e)
	}
}
