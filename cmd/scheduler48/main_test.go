package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPriorityAndFIFO(t *testing.T) {
	out, e := schedule([]Message{{"r1", "regular"}, {"c1", "control"}, {"h1", "host"}, {"c2", "control"}, {"r2", "regular"}})
	if e != nil {
		t.Fatal(e)
	}
	for i, id := range []string{"h1", "c1", "c2", "r1", "r2"} {
		if out[i].ID != id {
			t.Fatal(out)
		}
	}
}
func TestReject(t *testing.T) {
	for _, in := range [][]Message{{{"x", "bad"}}, {{"", "host"}}, {{"x", "host"}, {"x", "control"}}} {
		if _, e := schedule(in); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
func TestCLI(t *testing.T) {
	var out bytes.Buffer
	if e := run(strings.NewReader(`[{"id":"r","class":"regular"}]`), &out); e != nil || !strings.Contains(out.String(), `"r"`) {
		t.Fatal(e)
	}
	if e := run(strings.NewReader(strings.Repeat(" ", 65537)), &out); e == nil {
		t.Fatal("unbounded input")
	}
}
