package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func ptr(n int) *int { return &n }
func solo(op, text, octets string, editing bool) Scenario {
	return Scenario{Streams: []Stream{{Name: "case", Operation: op, Text: text, Octets: octets}}, Editing: editing}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func TestStreamFindings(t *testing.T) {
	cases := []struct {
		name       string
		scenario   Scenario
		octets     string
		before     string
		canonical  string
		deleted    int
		endsWithLF bool
		violations []Violation
		underflows []int
	}{
		{
			name:      "A is right-adjusted in a marked 8-bit field",
			scenario:  solo("encode", "A", "", false),
			octets:    "C1",
			before:    "A",
			canonical: "A",
		},
		{
			name:       "short line ending in LINE FEED",
			scenario:   solo("encode", "ls -a\n", "", false),
			octets:     "EC F3 A0 AD E1 8A",
			before:     "ls -a^J",
			canonical:  "ls -a^J",
			endsWithLF: true,
		},
		{
			name:       "decode recovers the 7-bit characters",
			scenario:   solo("decode", "", "C8 C9 8A", false),
			octets:     "C8 C9 8A",
			before:     "HI^J",
			canonical:  "HI^J",
			endsWithLF: true,
		},
		{
			name:       "an unmarked octet is flagged with its index",
			scenario:   solo("decode", "", "C8498A", false),
			octets:     "C8 49 8A",
			before:     "HI^J",
			canonical:  "HI^J",
			endsWithLF: true,
			violations: []Violation{{1, "0x49"}},
		},
		{
			name:      "a transmission without LINE FEED is flagged",
			scenario:  solo("decode", "", "C8C9", false),
			octets:    "C8 C9",
			before:    "HI",
			canonical: "HI",
		},
		{
			name:      "RUBOUT deletes exactly one preceding character",
			scenario:  solo("encode", "ls -k\u007fa", "", true),
			octets:    "EC F3 A0 AD EB FF E1",
			before:    "ls -k^?a",
			canonical: "ls -a",
			deleted:   1,
		},
		{
			name:      "consecutive RUBOUTs delete two characters",
			scenario:  solo("encode", "print\u007f\u007fce\n", "", true),
			octets:    "F0 F2 E9 EE F4 FF FF E3 E5 8A",
			before:    "print^?^?ce^J",
			canonical: "price^J",
			deleted:   2, endsWithLF: true,
		},
		{
			name:       "a RUBOUT at the start has nothing to delete",
			scenario:   solo("encode", "\u007fhi\n", "", true),
			octets:     "FF E8 E9 8A",
			before:     "^?hi^J",
			canonical:  "hi^J",
			endsWithLF: true,
			underflows: []int{0},
		},
		{
			name:       "editing disabled leaves the rubout character in the line",
			scenario:   solo("encode", "ls -k\u007fa\n", "", false),
			octets:     "EC F3 A0 AD EB FF E1 8A",
			before:     "ls -k^?a^J",
			canonical:  "ls -k^?a^J",
			endsWithLF: true,
		},
		{
			name:      "a different rubout code is honoured",
			scenario:  Scenario{Streams: []Stream{{Name: "case", Operation: "encode", Text: "ab#c"}}, Rubout: ptr('#'), Editing: true},
			octets:    "E1 E2 A3 E3",
			before:    "ab#c",
			canonical: "ac",
			deleted:   1,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := inspect(t, c.scenario)
			if c.violations == nil {
				c.violations = []Violation{}
			}
			if c.underflows == nil {
				c.underflows = []int{}
			}
			if got.Octets != c.octets || got.Before != c.before || got.Canonical != c.canonical || got.Deleted != c.deleted || got.EndsWithLF != c.endsWithLF {
				t.Fatalf("got %+v", got)
			}
			if !reflect.DeepEqual(got.Violations, c.violations) || !reflect.DeepEqual(got.Underflows, c.underflows) {
				t.Fatalf("findings: got %+v", got)
			}
			wantVerdict := strings.Contains(got.Verdict, "ends with the agreed")
			if wantVerdict != c.endsWithLF {
				t.Fatalf("verdict %q disagrees with ends_with_line_feed %v", got.Verdict, got.EndsWithLF)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	for _, text := range []string{"A", "ls -a\n", "Multics is a terminal now\n"} {
		enc := inspect(t, solo("encode", text, "", false))
		dec := inspect(t, solo("decode", "", enc.Octets, false))
		if dec.Canonical != enc.Canonical || dec.Characters != enc.Characters || len(dec.Violations) != 0 || dec.EndsWithLF != enc.EndsWithLF {
			t.Fatalf("round trip of %q: encoded %+v decoded %+v", text, enc, dec)
		}
	}
	if enc := inspect(t, solo("encode", "A", "", false)); enc.Octets != "C1" {
		t.Fatalf("A must encode to C1, got %q", enc.Octets)
	}
	if dec := inspect(t, solo("decode", "", "C1", false)); dec.Canonical != "A" {
		t.Fatalf("C1 must decode to A, got %q", dec.Canonical)
	}
}

func TestRejections(t *testing.T) {
	many := make([]Stream, 21)
	for i := range many {
		many[i] = Stream{Name: fmt.Sprintf("s%d", i), Operation: "encode", Text: "\n"}
	}
	cases := []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{"no streams", Scenario{}, "expected 1..20 streams"},
		{"too many streams", Scenario{Streams: many}, "expected 1..20 streams"},
		{"blank stream name", Scenario{Streams: []Stream{{Name: "", Operation: "encode", Text: "\n"}}}, "stream name"},
		{"padded stream name", Scenario{Streams: []Stream{{Name: " case ", Operation: "encode"}}}, "stream name"},
		{"duplicate stream name", Scenario{Streams: []Stream{{Name: "case", Operation: "encode"}, {Name: "case", Operation: "encode"}}}, "stream name"},
		{"unknown operation", solo("transmit", "", "", false), "unknown operation"},
		{"empty operation", solo("", "", "", false), "unknown operation"},
		{"non-ASCII text", solo("encode", "café\n", "", false), "not a 7-bit ASCII character"},
		{"odd hex digit count", solo("decode", "", "C1C", false), "malformed hex octets"},
		{"non-hex digit", solo("decode", "", "C1G1", false), "malformed hex octets"},
		{"rubout above 7 bits", Scenario{Streams: []Stream{{Name: "case", Operation: "encode"}}, Rubout: ptr(0x80)}, "not 7-bit ASCII"},
		{"negative rubout", Scenario{Streams: []Stream{{Name: "case", Operation: "encode"}}, Rubout: ptr(-1)}, "not 7-bit ASCII"},
		{"too many characters to encode", solo("encode", strings.Repeat("a", 4097), "", false), "exceeds the 4096 limit"},
		{"too many octets to decode", solo("decode", "", strings.Repeat("C1", 4097), false), "exceeds the 4096 limit"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.scenario)
			if err == nil {
				t.Fatalf("expected rejection, got %+v", r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want %q in %q", c.want, err)
			}
		})
	}
	if _, err := plan(solo("encode", strings.Repeat("a", 4096), "", false)); err != nil {
		t.Fatalf("4096 characters is the limit, not over it: %v", err)
	}
}
