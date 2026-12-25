package main

import (
	"testing"
)

func TestVisibility(t *testing.T) {
	d := Display{}
	_ = d.Add("x", "original")
	_ = d.Hide("x", true)
	if d["x"].Text != "original" || !d["x"].Hidden {
		t.Fatal(d)
	}
	_ = d.Replace("x", "")
	_ = d.Hide("x", false)
	if v, ok := d["x"]; !ok || v.Hidden || v.Text != "" {
		t.Fatal(d)
	}
	if d.Add("x", "again") == nil || d.Hide("missing", true) == nil || d.Replace("missing", "x") == nil {
		t.Fatal("validation")
	}
}
