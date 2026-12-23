package main

import (
	"testing"
)

func TestIndex(t *testing.T) {
	in := []Entry{{172, "FTP"}, {170, "index"}, {171, "DTP"}}
	v, e := index(in)
	if e != nil || v[0].Number != 170 || v[2].Number != 172 || in[0].Number != 172 {
		t.Fatal(v, e)
	}
	for _, es := range [][]Entry{{{0, "x"}}, {{1, ""}}, {{1, "a"}, {1, "b"}}} {
		if _, e = index(es); e == nil {
			t.Fatal(es)
		}
	}
}
