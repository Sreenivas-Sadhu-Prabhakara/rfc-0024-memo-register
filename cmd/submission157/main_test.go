package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSubmission(t *testing.T) {
	v := inspect(strings.Repeat("word ", 4999), "summary")
	if v.Words != 5000 || len(v.Issues) != 0 {
		t.Fatal(v)
	}
	v = inspect(strings.Repeat("word ", 5000), "summary")
	if v.Words != 5001 || len(v.Issues) != 1 {
		t.Fatal(v)
	}
	v = inspect("a\tb\nc", "  ")
	if v.Words != 3 || !reflect.DeepEqual(v.Issues, []string{"abstract missing"}) {
		t.Fatal(v)
	}
}
