package main

import (
	"strings"
	"testing"
)

func TestRecoverAndDeduplicate(t *testing.T) {
	r, e := simulate([]Message{{"p1", "10"}, {"p2", "20"}}, []string{"lost", "corrupt", "ack-lost", "ok", "ok"}, 4)
	if e != nil || r.Attempts != 5 || strings.Join(r.Delivered, ",") != "p1,p2" {
		t.Fatal(r, e)
	}
}
func TestUncertainExhaustion(t *testing.T) {
	r, e := simulate([]Message{{"p1", "10"}}, []string{"ack-lost", "ack-lost"}, 2)
	if e == nil || len(r.Delivered) != 1 || r.Attempts != 2 {
		t.Fatal(r, e)
	}
	r, e = simulate([]Message{{"p1", "10"}}, []string{"lost"}, 1)
	if e == nil || len(r.Delivered) != 0 {
		t.Fatal(r, e)
	}
}
func TestInvalidBeforeDelivery(t *testing.T) {
	for _, ms := range [][]Message{{{"x", "a"}, {"x", "b"}}, {{" ", "a"}}, {{"x", strings.Repeat("a", 1025)}}} {
		r, e := simulate(ms, nil, 1)
		if e == nil || r.Attempts != 0 {
			t.Fatal(r, e)
		}
	}
	if _, e := simulate(nil, []string{"oops"}, 1); e == nil {
		t.Fatal("fault")
	}
	if _, e := simulate(nil, nil, 0); e == nil {
		t.Fatal("budget")
	}
}
