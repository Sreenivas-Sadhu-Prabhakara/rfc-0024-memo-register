package main

import (
	"testing"
)

func TestRename(t *testing.T) {
	s := Store{Files: map[string]string{"a": "data", "b": "other"}}
	if s.Finish("c") == nil || s.Begin("missing") == nil {
		t.Fatal("ordering")
	}
	if s.Begin("a") != nil || s.Begin("b") == nil {
		t.Fatal("begin")
	}
	if s.Finish("b") == nil || s.Files["a"] != "data" || s.Pending != "a" {
		t.Fatal("atomic failure")
	}
	if s.Finish("c") != nil || s.Files["c"] != "data" || s.Pending != "" {
		t.Fatal(s)
	}
	if _, ok := s.Files["a"]; ok {
		t.Fatal("source retained")
	}
}
