package main

import (
	"strings"
	"testing"
)

func TestPrinter(t *testing.T) {
	good := "Fictional sender to recipient\f"
	if lint(good+strings.Repeat("x", 72)+"\r\n") != nil || lint(good+strings.Repeat("x\r\n", 66)) != nil {
		t.Fatal("valid")
	}
	for _, s := range []string{"no address", good + strings.Repeat("x", 73), good + strings.Repeat("x\r\n", 67), good + "bare\n", good + "\x80", " \ftext"} {
		if lint(s) == nil {
			t.Fatal("accepted", len(s))
		}
	}
	if lint(good+strings.Repeat("x\r\n", 66)+"\fnext") != nil {
		t.Fatal("page reset")
	}
}
