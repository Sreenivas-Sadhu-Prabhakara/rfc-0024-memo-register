package main

import (
	"testing"
)

func TestAttentions(t *testing.T) {
	for _, a := range []Attention{{"keyboard", "button", []int{65}}, {"tablet", "position", []int{0, 65535}}, {"wand", "position", []int{1, 2, 3}}, {"logical", "item", []int{42}}} {
		if validate(a) != nil {
			t.Fatal(a)
		}
	}
	for _, a := range []Attention{{"", "button", []int{1}}, {"x", "unknown", nil}, {"x", "position", []int{1}}, {"x", "position", []int{-1, 2}}, {"x", "button", []int{256}}, {"x", "item", []int{1, 2}}} {
		if validate(a) == nil {
			t.Fatal(a)
		}
	}
}
