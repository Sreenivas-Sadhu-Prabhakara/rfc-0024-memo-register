package main

import (
	"reflect"
	"testing"
)

func TestAssignments(t *testing.T) {
	counts := map[string]int{}
	for i := 0; i < 256; i++ {
		counts[classify(byte(i))]++
	}
	want := map[string]int{"control": 1, "connection": 70, "measurement": 1, "private experimental": 64, "reserved": 120}
	if !reflect.DeepEqual(counts, want) {
		t.Fatal(counts)
	}
	for _, i := range []byte{1, 72, 190} {
		if classify(i) != "reserved" {
			t.Fatal(i)
		}
	}
	if classify(71) != "connection" || classify(191) != "measurement" || classify(192) != "private experimental" {
		t.Fatal("boundaries")
	}
}
