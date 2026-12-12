package main

import "testing"

func TestScopes(t *testing.T) {
	a, b := Endpoint{"a", "1"}, Endpoint{"a", "2"}
	u, e := match(a, b, "user")
	if e != nil || !u {
		t.Fatal(u, e)
	}
	i, e := match(a, b, "instance")
	if e != nil || i {
		t.Fatal(i, e)
	}
	b = a
	i, e = match(a, b, "instance")
	if e != nil || !i {
		t.Fatal(i, e)
	}
	b.User = "b"
	i, _ = match(a, b, "instance")
	if i {
		t.Fatal("cross user match")
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{"bad", "instance"} {
		if _, e := match(Endpoint{"a", ""}, Endpoint{"a", ""}, s); e == nil {
			t.Fatal(s)
		}
	}
}
