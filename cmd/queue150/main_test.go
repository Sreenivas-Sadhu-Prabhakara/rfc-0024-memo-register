package main

import (
	"testing"
)

func TestCredits(t *testing.T) {
	q := Queue{MaxMessages: 2, MaxBits: 3}
	if q.Put("10") != nil || q.Put("1") != nil {
		t.Fatal(q)
	}
	if q.Put("") == nil || q.Bits != 3 || len(q.Messages) != 2 {
		t.Fatal("message bound")
	}
	s, e := q.Take()
	if e != nil || s != "10" || q.Bits != 1 {
		t.Fatal(s, e)
	}
	if q.Put("111") == nil || q.Bits != 1 {
		t.Fatal("bit bound")
	}
	if q.Put("x") == nil {
		t.Fatal("invalid")
	}
	_, _ = q.Take()
	if _, e = q.Take(); e == nil {
		t.Fatal("empty")
	}
	if q.Put("") != nil || q.Bits != 0 {
		t.Fatal("empty message")
	}
}
