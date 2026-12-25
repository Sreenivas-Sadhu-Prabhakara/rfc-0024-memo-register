package main

import (
	"testing"
)

func TestSchema(t *testing.T) {
	schema := []Field{{"units", "decimal"}}
	v, e := read(map[string]string{"units": "-42"}, schema, "units")
	if e != nil || v != int64(-42) {
		t.Fatal(v, e)
	}
	for _, s := range []string{"", "-", "+1", "1.0", " 1", "9223372036854775808"} {
		if _, e = read(map[string]string{"units": s}, schema, "units"); e == nil {
			t.Fatal(s)
		}
	}
	if _, e = read(nil, schema, "units"); e == nil {
		t.Fatal("missing")
	}
	if _, e = read(nil, []Field{{"x", "decimal"}, {"x", "text"}}, "x"); e == nil {
		t.Fatal("duplicate")
	}
}
