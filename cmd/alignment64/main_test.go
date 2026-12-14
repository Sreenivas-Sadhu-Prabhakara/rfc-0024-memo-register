package main

import "testing"

func TestModel(t *testing.T) {
	for _, c := range [][3]int{{32, 36, 4}, {32, 32, 0}, {32, 24, 16}, {0, 36, 0}} {
		v, e := padding(c[0], c[1])
		if e != nil || v != c[2] {
			t.Fatal(c, v, e)
		}
	}
	if _, e := padding(-1, 32); e == nil {
		t.Fatal("negative")
	}
}

func TestAlignmentInvariant(t *testing.T) {
	for word := 1; word <= 64; word++ {
		for bits := 0; bits <= 512; bits++ {
			p, e := padding(bits, word)
			if e != nil || p < 0 || p >= word || (bits+p)%word != 0 {
				t.Fatal(bits, word, p, e)
			}
		}
	}
}
