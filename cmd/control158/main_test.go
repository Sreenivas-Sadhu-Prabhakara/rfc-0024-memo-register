package main

import (
	"testing"
)

func TestClasses(t *testing.T) {
	for i := 0; i < 128; i++ {
		if classify(byte(i)) != "ASCII data" {
			t.Fatal(i)
		}
	}
	if classify(0x82) != "no-op" || classify(0x83) != "do not echo" || classify(0x85) != "hide input" {
		t.Fatal("revision meanings")
	}
	assigned := 0
	for i := 128; i < 256; i++ {
		if classify(byte(i)) != "unassigned in RFC 158" {
			assigned++
		}
	}
	if assigned != 11 || classify(0xff) != "unassigned in RFC 158" {
		t.Fatal(assigned)
	}
}
