package main

import "testing"

func TestModel(t *testing.T) {
	p := Pool{Local: 2}
	for _, m := range [][2]string{{"local", "transit"}, {"transit", "remote"}, {"remote", "transit"}, {"transit", "local"}} {
		if e := p.move(m[0], m[1]); e != nil || p.Local+p.Transit+p.Remote != 2 {
			t.Fatal(p, e)
		}
	}
	old := p
	if p.move("remote", "local") == nil || p != old {
		t.Fatal(p)
	}
}

func TestConservation(t *testing.T) {
	for a := 0; a <= 4; a++ {
		for b := 0; b <= 4; b++ {
			for c := 0; c <= 4; c++ {
				for _, from := range []string{"local", "transit", "remote"} {
					for _, to := range []string{"local", "transit", "remote"} {
						p := Pool{a, b, c}
						before := p
						e := p.move(from, to)
						if p.Local+p.Transit+p.Remote != a+b+c || p.Local < 0 || p.Transit < 0 || p.Remote < 0 {
							t.Fatal(before, p)
						}
						if e != nil && p != before {
							t.Fatal("mutation on failure")
						}
					}
				}
			}
		}
	}
}
