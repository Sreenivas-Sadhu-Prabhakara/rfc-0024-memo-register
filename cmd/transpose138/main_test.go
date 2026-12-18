package main

import (
	"strings"
	"testing"
)

func TestTranspose(t *testing.T) {
	v, e := transpose("ABC12345xy", []int{3, 5, 2}, []int{1, 2, 0})
	if e != nil || v != "12345xyABC" {
		t.Fatal(v, e)
	}
	back, e := transpose(v, []int{5, 2, 3}, []int{2, 0, 1})
	if e != nil || back != "ABC12345xy" {
		t.Fatal(back, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, tc := range []struct {
		s    string
		w, o []int
	}{{"a", []int{0}, []int{0}}, {"a", []int{2}, []int{0}}, {"ab", []int{1}, []int{0}}, {"ab", []int{1, 1}, []int{0, 0}}, {"a", []int{1}, []int{-1}}, {"a", []int{1}, []int{1}}, {"é", []int{2}, []int{0}}, {"", nil, nil}} {
		v, e := transpose(tc.s, tc.w, tc.o)
		if e == nil || v != "" {
			t.Fatal(tc, v, e)
		}
	}
}

func TestAllPermutationsAndLimit(t *testing.T) {
	for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		fields := []string{"AB", "123", "z"}
		want := ""
		for _, i := range order {
			want += fields[i]
		}
		got, e := transpose("AB123z", []int{2, 3, 1}, order)
		if e != nil || got != want || len(got) != 6 {
			t.Fatal(order, got, e)
		}
	}
	for _, size := range []int{4096, 4097} {
		s := strings.Repeat("A", size)
		got, e := transpose(s, []int{size}, []int{0})
		if size == 4096 {
			if e != nil || got != s {
				t.Fatal(e)
			}
		} else if e == nil || got != "" {
			t.Fatal("limit not enforced")
		}
	}
}
