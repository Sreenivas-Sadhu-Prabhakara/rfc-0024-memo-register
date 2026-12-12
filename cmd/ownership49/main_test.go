package main

import "testing"

func TestOwnership(t *testing.T) {
	for _, op := range []string{"connect", "accept", "send", "receive"} {
		for _, actor := range []string{"alice", "bob"} {
			r, e := check(Request{actor, "alice", op})
			if e != nil || r.Allowed != (actor == "alice") {
				t.Fatal(r, e)
			}
		}
	}
}
func TestInvalid(t *testing.T) {
	for _, r := range []Request{{"", "alice", "send"}, {"alice", "", "send"}, {"alice", "alice", "unknown"}} {
		if _, e := check(r); e == nil {
			t.Fatal(r)
		}
	}
}
