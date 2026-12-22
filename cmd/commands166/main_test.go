package main

import (
	"testing"
)

func TestPrefixes(t *testing.T) {
	for _, tc := range []struct{ p, w string }{{"DEF", "DEFFORM"}, {"DU", "DUPLEXCONNECT"}, {"LISTF", "LISTFORM"}, {" A B ", "ABORT"}} {
		v, e := resolve(tc.p)
		if e != nil || v != tc.w {
			t.Fatal(tc, v, e)
		}
	}
	for _, s := range []string{"", "D", "LIST", "UNKNOWN", "def"} {
		if _, e := resolve(s); e == nil {
			t.Fatal(s)
		}
	}
}
