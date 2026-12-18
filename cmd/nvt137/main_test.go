package main

import (
	"strings"
	"testing"
)

func TestLines(t *testing.T) {
	for _, s := range []string{"", "abc", "a\r\nb\r\n", "\x00\x7f"} {
		n, e := lines([]byte(s))
		if e != nil || n != strings.Count(s, "\r\n") {
			t.Fatal(s, n, e)
		}
	}
	for _, s := range []string{"\r", "\n", "a\rX", "\r\n\n", "\x80", "\xa0", strings.Repeat("x", 4097)} {
		n, e := lines([]byte(s))
		if e == nil || n != 0 {
			t.Fatal(s, n, e)
		}
	}
}
