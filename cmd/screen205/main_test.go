package main

import (
	"testing"
)

func TestOwnershipAndBlank(t *testing.T) {
	s, _ := newScreen(4, 2)
	if e := s.write("Hi", false); e != nil {
		t.Fatal(e)
	}
	if e := s.write("x", true); e == nil {
		t.Fatal("ownership")
	}
	s.command("transmit", 0)
	if e := s.write("x", false); e == nil {
		t.Fatal("locked")
	}
	s.command("blank", 0)
	if s.view() != "" || string(s.Buffer) != "Hi      " {
		t.Fatal(s)
	}
	s.command("unblank", 0)
	if s.view() != "Hi      " {
		t.Fatal(s.view())
	}
	s.command("erase", 0)
	if s.Cursor != 0 || s.view() != "        " {
		t.Fatal(s)
	}
}
func TestAtomicBoundsAndASCII(t *testing.T) {
	s, _ := newScreen(2, 1)
	s.command("transmit", 0)
	for _, text := range []string{"abc", "a\n", "\x80"} {
		if e := s.write(text, true); e == nil || s.Cursor != 0 || s.view() != "  " {
			t.Fatal(text, s, e)
		}
	}
	if e := s.command("cursor", 3); e == nil {
		t.Fatal("cursor")
	}
	s.command("cursor", 2)
	if e := s.command("local", 0); e == nil || !s.Control {
		t.Fatal("local end")
	}
	if _, e := newScreen(81, 1); e == nil {
		t.Fatal("size")
	}
}
func TestServerInLocalRejected(t *testing.T) {
	s, _ := newScreen(1, 1)
	if e := s.command("erase", 0); e == nil {
		t.Fatal("local")
	}
	s.command("transmit", 0)
	if e := s.command("oops", 0); e == nil {
		t.Fatal("unknown")
	}
}
