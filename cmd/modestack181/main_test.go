package main

import (
	"testing"
)

func TestRestore(t *testing.T) {
	s := Stack{Current: Mode{10, 1}}
	if s.Pop() == nil {
		t.Fatal("underflow")
	}
	_ = s.Push()
	_ = s.Set(Mode{5, 2})
	_ = s.Push()
	_ = s.Set(Mode{1, 0})
	_ = s.Pop()
	if s.Current != (Mode{5, 2}) {
		t.Fatal(s)
	}
	_ = s.Pop()
	if s.Current != (Mode{10, 1}) {
		t.Fatal(s)
	}
	if s.Set(Mode{16, 0}) == nil || s.Current != (Mode{10, 1}) {
		t.Fatal("invalid mutation")
	}
	for i := 0; i < 32; i++ {
		if s.Push() != nil {
			t.Fatal(i)
		}
	}
	if s.Push() == nil || len(s.Saved) != 32 {
		t.Fatal("limit")
	}
}
