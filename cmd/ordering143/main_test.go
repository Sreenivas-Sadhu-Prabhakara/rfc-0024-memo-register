package main

import (
	"testing"
)

func TestOrdering(t *testing.T) {
	d := map[string][]string{"close": nil, "match": {"close"}, "reuse": {"match"}}
	if check([]string{"close", "match", "reuse"}, d) != nil {
		t.Fatal("valid")
	}
	for _, v := range [][]string{{"reuse", "close", "match"}, {"close"}, {"close", "close", "match", "reuse"}, {"other"}} {
		if check(v, d) == nil {
			t.Fatal(v)
		}
	}
}
