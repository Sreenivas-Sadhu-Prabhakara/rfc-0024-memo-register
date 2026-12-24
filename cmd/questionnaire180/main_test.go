package main

import (
	"reflect"
	"testing"
)

func TestResponse(t *testing.T) {
	if len(missing(Response{Reason: "not offered"})) != 0 {
		t.Fatal("decline")
	}
	if !reflect.DeepEqual(missing(Response{}), []string{"decline reason"}) {
		t.Fatal("reason")
	}
	v := Response{NetworkAccess: true, Naming: "documented", Access: "policy", Directories: "layout", Functions: "read", IO: "ASCII"}
	if len(missing(v)) != 0 {
		t.Fatal("complete")
	}
	v.IO = " "
	if !reflect.DeepEqual(missing(v), []string{"I/O modes"}) {
		t.Fatal("whitespace")
	}
}
