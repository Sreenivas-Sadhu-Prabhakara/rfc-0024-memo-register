package main

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func one(t *testing.T, leader, word uint32) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", LeaderBits: leader, WordBits: word}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestFormerlyHardcodedCase pins the single input the pre-upgrade main()
// carried in its source: a 32 bit leader into a 36 bit host word, 4 padding
// bits. Supplied as data it must still give the original answer.
func TestFormerlyHardcodedCase(t *testing.T) {
	p, err := padding(32, 36)
	if err != nil || p != 4 {
		t.Fatalf("padding(32, 36) = %d, %v; want 4, nil", p, err)
	}
	r := one(t, 32, 36)
	if r.Error != "" || r.PaddingBits != 4 || r.TextStartBit != 36 || r.LeaderWords != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestPadding(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		leader, word                uint32
		pad, textStart, leaderWords uint32
	}{
		// Every case the pre-upgrade tests covered.
		{"32 bit leader, 36 bit word", 32, 36, 4, 36, 1},
		{"32 bit leader, 32 bit word", 32, 32, 0, 32, 1},
		{"32 bit leader, 24 bit word", 32, 24, 16, 48, 2},
		{"zero leader, 36 bit word", 0, 36, 0, 0, 0},
		// Boundary values.
		{"zero leader, one bit word", 0, 1, 0, 0, 0},
		{"one bit leader, one bit word", 1, 1, 0, 1, 1},
		{"one bit leader, 32 bit word", 1, 32, 31, 32, 1},
		{"zero leader, maximum word", 0, maxWordBits, 0, 0, 0},
		{"one bit leader, maximum word", 1, maxWordBits, 1023, 1024, 1},
		{"maximum leader, maximum word", maxLeaderBits, maxWordBits, 0, 1 << 20, 1024},
		{"maximum leader, 36 bit word", maxLeaderBits, 36, 32, 1048608, 29128},
		{"maximum leader, one bit word", maxLeaderBits, 1, 0, 1 << 20, 1 << 20},
		// The 18 bit machine of figure 1.1.
		{"32 bit leader, 18 bit word", 32, 18, 4, 36, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := padding(tc.leader, tc.word)
			if err != nil {
				t.Fatal(err)
			}
			if p != tc.pad {
				t.Fatalf("padding = %d, want %d", p, tc.pad)
			}
			r := one(t, tc.leader, tc.word)
			if r.Error != "" || r.PaddingBits != tc.pad || r.TextStartBit != tc.textStart || r.LeaderWords != tc.leaderWords {
				t.Fatalf("%+v", r)
			}
		})
	}
}

// TestAlignmentInvariant is preserved from the pre-upgrade tests.
func TestAlignmentInvariant(t *testing.T) {
	for word := uint32(1); word <= 64; word++ {
		for bits := uint32(0); bits <= 512; bits++ {
			p, err := padding(bits, word)
			if err != nil || p >= word || (bits+p)%word != 0 {
				t.Fatalf("padding(%d, %d) = %d, %v", bits, word, p, err)
			}
		}
	}
}

func TestRejectedCases(t *testing.T) {
	for _, tc := range []struct {
		name         string
		leader, word uint32
		want         string
	}{
		{"zero word length", 32, 0, "host word length must be 1..1024 bits, got 0"},
		{"word length past the maximum", 32, maxWordBits + 1, "host word length must be 1..1024 bits, got 1025"},
		{"largest uint32 word length", 32, math.MaxUint32, "host word length must be 1..1024 bits, got 4294967295"},
		{"leader past the maximum", maxLeaderBits + 1, 32, "leader must be at most 1048576 bits, got 1048577"},
		{"largest uint32 leader", math.MaxUint32, 32, "leader must be at most 1048576 bits, got 4294967295"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := padding(tc.leader, tc.word); err == nil || err.Error() != tc.want {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			// A rejected case is reported in place, not as a run failure.
			r := one(t, tc.leader, tc.word)
			if r.Error != tc.want || r.PaddingBits != 0 || r.TextStartBit != 0 || r.LeaderWords != 0 {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", LeaderBits: 32, WordBits: 36},
		{Name: "second", LeaderBits: 32, WordBits: 0},
		{Name: "third", LeaderBits: 32, WordBits: 24},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].PaddingBits != 4 || r.Results[0].Error != "" {
		t.Fatalf("%+v", r.Results[0])
	}
	// A rejected case must not stop the cases after it.
	if !strings.HasPrefix(r.Results[1].Error, "host word length") {
		t.Fatalf("%+v", r.Results[1])
	}
	if r.Results[2].PaddingBits != 16 || r.Results[2].Error != "" {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: "", WordBits: 32}}},
		{"untrimmed name", []Case{{Name: " x", WordBits: 32}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101), WordBits: 32}}},
		{"duplicate names", []Case{{Name: "x", WordBits: 32}, {Name: "x", WordBits: 36}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: strconv.Itoa(i), LeaderBits: 32, WordBits: 36}
	}
	if _, err := plan(Scenario{Cases: twenty}); err != nil {
		t.Fatalf("20 cases must be accepted: %v", err)
	}
}
