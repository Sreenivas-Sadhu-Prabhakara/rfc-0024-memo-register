package main

import (
	"testing"
)

func TestStub(t *testing.T) {
	s := Stub{Steps: []Step{{"hello", "ready"}, {"status", "ok"}}}
	if _, e := s.Exchange("wrong"); e == nil || s.Position != 0 {
		t.Fatal("advanced")
	}
	for _, tc := range []Step{{"hello", "ready"}, {"status", "ok"}} {
		v, e := s.Exchange(tc.Request)
		if e != nil || v != tc.Response {
			t.Fatal(v, e)
		}
	}
	if _, e := s.Exchange("status"); e == nil {
		t.Fatal("exhausted")
	}
}
