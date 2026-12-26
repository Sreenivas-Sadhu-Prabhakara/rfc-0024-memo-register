package main

import (
	"testing"
)

func TestDetachResumePreservesRemote(t *testing.T) {
	s := newSession()
	for _, e := range []string{"connect", "login", "escape", "resume", "disconnect"} {
		if err := s.apply(e); err != nil {
			t.Fatal(e, err)
		}
	}
	if s.State != "disconnected" || !s.RemoteLoggedIn {
		t.Fatal(s)
	}
	before := s
	if e := s.apply("connect"); e == nil || s != before {
		t.Fatal(s, e)
	}
}
func TestLogoutAndDetachedClose(t *testing.T) {
	s := newSession()
	for _, e := range []string{"connect", "login", "logout", "disconnect"} {
		if err := s.apply(e); err != nil {
			t.Fatal(err)
		}
	}
	if s.RemoteLoggedIn {
		t.Fatal(s)
	}
	s = newSession()
	for _, e := range []string{"connect", "login", "escape", "disconnect"} {
		if err := s.apply(e); err != nil {
			t.Fatal(err)
		}
	}
	if !s.RemoteLoggedIn {
		t.Fatal(s)
	}
}
func TestInvalidIsAtomic(t *testing.T) {
	s := newSession()
	for _, e := range []string{"resume", "login", "logout", "escape", "disconnect", "oops"} {
		before := s
		if err := s.apply(e); err == nil || s != before {
			t.Fatal(e, s, err)
		}
	}
	s.apply("connect")
	s.apply("escape")
	before := s
	if e := s.apply("logout"); e == nil || s != before {
		t.Fatal(s, e)
	}
}
