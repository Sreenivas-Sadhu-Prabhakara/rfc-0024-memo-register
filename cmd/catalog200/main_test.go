package main

import (
	"testing"
)

func TestExplicitGapAndMissing(t *testing.T) {
	r, e := audit(199, 202, []Entry{{199, "issued", "Tablet"}, {201, "not-issued", ""}, {202, "issued", "Deadlock"}})
	if e != nil || r[1].State != "missing" || r[2].State != "not-issued" {
		t.Fatal(r, e)
	}
}
func TestRejectBadCatalog(t *testing.T) {
	for _, es := range [][]Entry{{{199, "issued", " "}}, {{201, "not-issued", "invented"}}, {{199, "issued", "a"}, {199, "issued", "b"}}, {{203, "issued", "x"}}, {{199, "unknown", ""}}} {
		if _, e := audit(199, 202, es); e == nil {
			t.Fatal(es)
		}
	}
	for _, r := range [][2]int{{0, 1}, {2, 1}, {1, 1001}} {
		if _, e := audit(r[0], r[1], nil); e == nil {
			t.Fatal(r)
		}
	}
}

func TestMaximumIntRangeDoesNotWrap(t *testing.T) {
	max := int(^uint(0) >> 1)
	got, err := audit(max, max, nil)
	if err != nil || len(got) != 1 || got[0].Number != max || got[0].State != "missing" {
		t.Fatal(got, err)
	}
}
