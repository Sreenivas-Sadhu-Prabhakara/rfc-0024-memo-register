package main

import "testing"

func TestLifecycle(t *testing.T) {
	s := State{}
	for _, e := range []string{"send", "repeat", "cease"} {
		if err := s.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	if s.Pending || !s.Paused || s.Attempts != 2 {
		t.Fatal(s)
	}
	old := s
	if s.Apply("send") == nil || s != old {
		t.Fatal("send while paused")
	}
	if s.Apply("continue") != nil || s.Paused {
		t.Fatal(s)
	}
}
func TestBudget(t *testing.T) {
	s := State{}
	s.Apply("send")
	s.Apply("timeout")
	s.Apply("repeat")
	old := s
	if s.Apply("timeout") == nil || s != old {
		t.Fatal(s)
	}
}
func TestInvalid(t *testing.T) {
	for _, e := range []string{"continue", "cease", "repeat", "timeout", "bogus"} {
		s := State{}
		if s.Apply(e) == nil || s != (State{}) {
			t.Fatal(e, s)
		}
	}
}
