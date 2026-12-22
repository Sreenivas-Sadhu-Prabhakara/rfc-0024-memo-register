package main

import (
	"bytes"
	"testing"
)

func TestFraming(t *testing.T) {
	for _, n := range []int{1, 255, 256, 4096} {
		p := bytes.Repeat([]byte{42}, n)
		f, e := encode(p)
		if e != nil {
			t.Fatal(e)
		}
		v, e := decode(f)
		if e != nil || !bytes.Equal(v, p) {
			t.Fatal(n, e)
		}
		if _, e = decode(f[:len(f)-1]); e == nil {
			t.Fatal("truncated")
		}
		if _, e = decode(append(f, 0)); e == nil {
			t.Fatal("trailing")
		}
	}
	if _, e := encode(nil); e == nil {
		t.Fatal("empty")
	}
	if _, e := decode([]byte{0, 1, 42, 0, 1}); e == nil {
		t.Fatal("bad terminator")
	}
}
