package main

import (
	"reflect"
	"testing"
)

func TestEvidence(t *testing.T) {
	v, e := audit([]string{"NCP", "ICP", "login"}, map[string]string{"NCP": "verified", "ICP": "partial"})
	want := []Finding{{"ICP", "partial"}, {"login", "unverified"}}
	if e != nil || !reflect.DeepEqual(v, want) {
		t.Fatal(v, e)
	}
	for _, m := range []map[string]string{{"unknown": "verified"}, {"NCP": "expected"}} {
		if _, e = audit([]string{"NCP"}, m); e == nil {
			t.Fatal(m)
		}
	}
}
