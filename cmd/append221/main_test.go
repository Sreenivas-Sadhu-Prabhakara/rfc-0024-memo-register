package main

import (
	"testing"
)

func TestCopyAndAppend(t *testing.T) {
	b := newBox()
	x := []byte("one")
	b.appendItem(0, x)
	x[0] = 'X'
	b.appendItem(0, []byte("two"))
	if string(b.Items[0][0]) != "one" || b.Bytes[0] != 6 {
		t.Fatal(b)
	}
}
func TestQuotaAndBounds(t *testing.T) {
	b := newBox()
	for i := 0; i < 4; i++ {
		if e := b.appendItem(255, make([]byte, 4096)); e != nil {
			t.Fatal(e)
		}
	}
	if e := b.appendItem(255, []byte{1}); e == nil || len(b.Items[255]) != 4 {
		t.Fatal("quota")
	}
	for _, id := range []int{-1, 256} {
		if e := b.appendItem(id, []byte{1}); e == nil {
			t.Fatal(id)
		}
	}
	if e := b.appendItem(1, nil); e == nil {
		t.Fatal("empty")
	}
	if e := b.appendItem(1, make([]byte, 4097)); e == nil {
		t.Fatal("size")
	}
}
