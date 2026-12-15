package main

import "testing"

func TestModel(t *testing.T) {
	s := Recovery{Outstanding: true}
	s.Apply("error")
	old := s
	if s.Apply("ret") == nil || s != old {
		t.Fatal(s)
	}
	if s.Apply("allocate") == nil {
		t.Fatal("early allocation")
	}
	for _, e := range []string{"rfnm", "ret", "allocate"} {
		if err := s.Apply(e); err != nil {
			t.Fatal(err)
		}
	}
	if s.Draining {
		t.Fatal(s)
	}
}
