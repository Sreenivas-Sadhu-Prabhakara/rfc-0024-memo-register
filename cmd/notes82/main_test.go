package main

import "testing"

func TestModel(t *testing.T) {
	for _, k := range []string{"decision", "proposal", "observation"} {
		if _, e := classify(k); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := classify("consensus assumed"); e == nil {
		t.Fatal("unsupported")
	}
}
