package main

import (
	"testing"
)

func TestMappings(t *testing.T) {
	v, e := unescape("¢(¢)¢6¢9¢/¢'¢\"¢-¢¢¢\b")
	if e != nil || v != "[]{}\\'^~¢\b" {
		t.Fatalf("%q %v", v, e)
	}
	v, e = unescape("hello")
	if e != nil || v != "hello" {
		t.Fatal(v, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{"a¢", "a¢Q", "¢@LF", "é", "\b"} {
		v, e := unescape(s)
		if e == nil || v != "" {
			t.Fatal(s, v, e)
		}
	}
}
