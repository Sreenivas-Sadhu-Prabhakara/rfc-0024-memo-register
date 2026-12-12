package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestSections(t *testing.T) {
	if got := missing(Descriptor{"e", "d", "c", "o"}); len(got) != 0 {
		t.Fatal(got)
	}
	if got := missing(Descriptor{" ", "d", "", "o"}); !reflect.DeepEqual(got, []string{"environment", "control"}) {
		t.Fatal(got)
	}
}
func TestCLI(t *testing.T) {
	var b bytes.Buffer
	if e := run(strings.NewReader("{}"), &b); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(b.String(), "operations") {
		t.Fatal(b.String())
	}
	for _, s := range []string{"{", strings.Repeat(" ", 65537)} {
		if e := run(strings.NewReader(s), &b); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
