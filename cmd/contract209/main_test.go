package main

import "testing"

func TestNoInferredGuarantee(t *testing.T) {
	r, e := assess(Contract{}, 5000)
	if e != nil || r.Outcome != "unproven" {
		t.Fatal(r, e)
	}
}
func TestBoundary(t *testing.T) {
	n := int64(30000)
	for _, x := range []struct {
		timeout int64
		want    string
	}{{29999, "risk"}, {30000, "risk"}, {30001, "within-contract"}} {
		r, e := assess(Contract{&n}, x.timeout)
		if e != nil || r.Outcome != x.want {
			t.Fatal(x, r, e)
		}
	}
}
func TestInvalid(t *testing.T) {
	n := int64(-1)
	if _, e := assess(Contract{&n}, 1); e == nil {
		t.Fatal("negative bound")
	}
	for _, x := range []int64{-1, 0} {
		if _, e := assess(Contract{}, x); e == nil {
			t.Fatal(x)
		}
	}
}
func TestMaximumBound(t *testing.T) {
	n := int64(9223372036854775807)
	r, e := assess(Contract{&n}, n)
	if e != nil || r.Outcome != "risk" {
		t.Fatal(r, e)
	}
}
