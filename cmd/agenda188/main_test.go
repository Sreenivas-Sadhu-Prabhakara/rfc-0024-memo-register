package main

import (
	"reflect"
	"testing"
)

func TestAgenda(t *testing.T) {
	v, e := audit([]Topic{{"overview", false}, {"experiments", true}}, map[string]bool{"overview": true})
	if e != nil || v.Confirmed != 1 || !reflect.DeepEqual(v.Tentative, []string{"experiments"}) || !reflect.DeepEqual(v.MissingAttachments, []string{"experiments"}) {
		t.Fatal(v, e)
	}
	if _, e = audit([]Topic{{"x", true}, {"x", false}}, nil); e == nil {
		t.Fatal("duplicate")
	}
	if _, e = audit([]Topic{{"", false}}, nil); e == nil {
		t.Fatal("empty")
	}
}
