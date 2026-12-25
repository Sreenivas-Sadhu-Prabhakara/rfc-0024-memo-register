package main

import (
	"reflect"
	"testing"
)

func TestCheckout(t *testing.T) {
	e := Evidence{"fictional lab", "moderate", map[string]string{"API": "pass"}}
	v, err := checkout([]string{"API", "login"}, e)
	if err != nil || !reflect.DeepEqual(v, []Finding{{"login", "untested"}}) {
		t.Fatal(v, err)
	}
	e.Results["login"] = "fail"
	v, err = checkout([]string{"API", "login"}, e)
	if err != nil || v[0].Result != "fail" {
		t.Fatal(v, err)
	}
	e.Load = ""
	if _, err = checkout(nil, e); err == nil {
		t.Fatal("context")
	}
}
