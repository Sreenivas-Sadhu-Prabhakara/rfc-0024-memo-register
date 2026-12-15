package main

import (
	"math"
	"math/bits"
	"strconv"
	"strings"
	"testing"
)

func one(t *testing.T, word uint64) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Word: word}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestFormerlyHardcodedWord40 pins the single input the pre-upgrade main()
// carried in its source: low(40) isolates bit 3, the value 8. Supplied as
// data it must still give the original answer.
func TestFormerlyHardcodedWord40(t *testing.T) {
	v, err := low(40)
	if err != nil || v != 8 {
		t.Fatalf("low(40) = %d, %v; want 8, nil", v, err)
	}
	r := one(t, 40)
	if r.Error != "" || r.LowBit != 8 || r.BitIndex != 3 || r.Cleared != 32 || r.DataBits != 60 {
		t.Fatalf("%+v", r)
	}
}

// TestEverySingleBit is preserved from the pre-upgrade tests: a word with one
// bit on isolates to itself. The derived figures are checked through plan on
// the same sweep.
func TestEverySingleBit(t *testing.T) {
	for k := 0; k < wordBits; k++ {
		w := uint64(1) << k
		v, err := low(w)
		if err != nil || v != w {
			t.Fatalf("low(1<<%d) = %d, %v; want %d, nil", k, v, err, w)
		}
		r := one(t, w)
		if r.Error != "" || r.LowBit != w || r.BitIndex != k || r.Cleared != 0 || r.DataBits != wordBits-k-1 {
			t.Fatalf("1<<%d: %+v", k, r)
		}
	}
}

// TestAllNonzeroSixteenBitWords is preserved from the pre-upgrade tests: for
// every nonzero 16 bit word the isolated value must be a single power of two
// that is set in the input and is the lowest such bit, i.e. w mod 2v == v.
// The trailing-zero cross-check is new: the isolated bit's index must equal
// the whole word's trailing-zero count.
func TestAllNonzeroSixteenBitWords(t *testing.T) {
	for w := uint64(1); w < 65536; w++ {
		v, err := low(w)
		if err != nil {
			t.Fatalf("low(%d): %v", w, err)
		}
		if v == 0 || v&(v-1) != 0 || w&v == 0 || w%(v*2) != v {
			t.Fatalf("low(%d) = %d is not the isolated low-order bit", w, v)
		}
		if bits.TrailingZeros64(v) != bits.TrailingZeros64(w) {
			t.Fatalf("low(%d) = %d sits at bit %d, want bit %d", w, v, bits.TrailingZeros64(v), bits.TrailingZeros64(w))
		}
	}
}

// TestZeroRejected is preserved from the pre-upgrade tests.
func TestZeroRejected(t *testing.T) {
	const want = "zero word: RFC 70 isolates the low-order bit of a non-zero word only"
	v, err := low(0)
	if err == nil || err.Error() != want || v != 0 {
		t.Fatalf("low(0) = %d, %v; want 0, %q", v, err, want)
	}
	// A rejected word is reported in place, not as a run failure.
	r := one(t, 0)
	if r.Error != want || r.LowBit != 0 || r.BitIndex != 0 || r.Cleared != 0 || r.DataBits != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestBoundaryWords(t *testing.T) {
	for _, tc := range []struct {
		name         string
		word, lowBit uint64
		index        int
		cleared      uint64
		dataBits     int
	}{
		{"smallest non-zero word", 1, 1, 0, 0, 63},
		{"one zero of padding", 2, 2, 1, 0, 62},
		{"the word 40", 40, 8, 3, 32, 60},
		{"top bit only", 1 << 63, 1 << 63, 63, 0, 0},
		{"every bit set", math.MaxUint64, 1, 0, math.MaxUint64 - 1, 63},
		{"top bit and bit 0", 1<<63 | 1, 1, 0, 1 << 63, 63},
		{"only the top bit cleared", math.MaxUint64 >> 1, 1, 0, math.MaxUint64>>1 - 1, 63},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := low(tc.word)
			if err != nil || v != tc.lowBit {
				t.Fatalf("low(%d) = %d, %v; want %d, nil", tc.word, v, err, tc.lowBit)
			}
			r := one(t, tc.word)
			if r.Error != "" || r.LowBit != tc.lowBit || r.BitIndex != tc.index || r.Cleared != tc.cleared || r.DataBits != tc.dataBits {
				t.Fatalf("%+v", r)
			}
		})
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Word: 40},
		{Name: "second", Word: 0},
		{Name: "third", Word: 1 << 63},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].LowBit != 8 || r.Results[0].Error != "" {
		t.Fatalf("%+v", r.Results[0])
	}
	// A rejected case must not stop the cases after it.
	if !strings.HasPrefix(r.Results[1].Error, "zero word") {
		t.Fatalf("%+v", r.Results[1])
	}
	if r.Results[2].LowBit != 1<<63 || r.Results[2].BitIndex != 63 || r.Results[2].Error != "" {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: "", Word: 40}}},
		{"untrimmed name", []Case{{Name: " x", Word: 40}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101), Word: 40}}},
		{"duplicate names", []Case{{Name: "x", Word: 40}, {Name: "x", Word: 48}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: strconv.Itoa(i), Word: uint64(i) + 1}
	}
	if _, err := plan(Scenario{Cases: twenty}); err != nil {
		t.Fatalf("20 cases must be accepted: %v", err)
	}
}
