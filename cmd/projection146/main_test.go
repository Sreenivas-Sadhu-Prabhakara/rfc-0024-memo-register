package main

import (
	"testing"
)

func TestProjection(t *testing.T) {
	row := map[string]string{"name": "demo", "secret": "hidden"}
	v, e := project(row, []string{"name"}, map[string]bool{"name": true})
	if e != nil || len(v) != 1 {
		t.Fatal(v, e)
	}
	v["name"] = "changed"
	if row["name"] != "demo" {
		t.Fatal("mutation")
	}
	for _, fs := range [][]string{{"secret"}, {"missing"}, {"name", "name"}, {""}} {
		v, e = project(row, fs, map[string]bool{"name": true})
		if e == nil || v != nil {
			t.Fatal(fs, v, e)
		}
	}
}
