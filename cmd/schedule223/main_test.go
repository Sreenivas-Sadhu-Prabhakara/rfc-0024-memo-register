package main

import (
	"testing"
	"time"
)

func TestBoundaries(t *testing.T) {
	for _, x := range []struct {
		d time.Weekday
		m int
		w string
	}{{time.Monday, 300, "regular"}, {time.Tuesday, 300, "closed"}, {time.Tuesday, 480, "regular"}, {time.Monday, 720, "closed"}, {time.Monday, 780, "regular"}, {time.Monday, 1080, "irregular"}, {time.Monday, 1320, "closed"}, {time.Sunday, 0, "irregular"}} {
		r, e := availability(x.d, x.m)
		if e != nil || r != x.w {
			t.Fatal(x, r, e)
		}
	}
}
func TestInvalid(t *testing.T) {
	if _, e := availability(time.Monday, 1440); e == nil {
		t.Fatal("minute")
	}
	if _, e := availability(time.Weekday(7), 0); e == nil {
		t.Fatal("day")
	}
}
