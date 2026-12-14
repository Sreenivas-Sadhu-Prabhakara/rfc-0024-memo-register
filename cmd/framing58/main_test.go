package main

import (
	"bytes"
	"io"
	"reflect"
	"testing"
)

type chunks struct {
	b []byte
	n int
}

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.b) == 0 {
		return 0, io.EOF
	}
	n := c.n
	if n > len(p) {
		n = len(p)
	}
	if n > len(c.b) {
		n = len(c.b)
	}
	copy(p, c.b[:n])
	c.b = c.b[n:]
	return n, nil
}
func TestChunks(t *testing.T) {
	b := []byte{0, 3, 'a', 'b', 'c', 0, 1, 'x'}
	for n := 1; n <= len(b); n++ {
		v, e := decode(&chunks{append([]byte{}, b...), n})
		if e != nil || !reflect.DeepEqual(v, [][]byte{[]byte("abc"), []byte("x")}) {
			t.Fatal(n, v, e)
		}
	}
}
func TestReject(t *testing.T) {
	for _, b := range [][]byte{{0}, {0, 2, 'a'}, {4, 1}, {255, 255}, {0, 3, 'a', 'b', 'c', 0}} {
		if _, e := decode(bytes.NewReader(b)); e == nil {
			t.Fatal(b)
		}
	}
}
func TestEmpty(t *testing.T) {
	v, e := decode(bytes.NewReader(nil))
	if e != nil || len(v) != 0 {
		t.Fatal(v, e)
	}
}
