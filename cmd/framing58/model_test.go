package main

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func one(t *testing.T, c Case) Result {
	t.Helper()
	c.Name = "case"
	r, err := plan(Scenario{Cases: []Case{c}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestDecodeStreams pins the decoded messages for whole streams.
func TestDecodeStreams(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream string
		want   []Frame
	}{
		{
			name:   "two messages",
			stream: "0003 616263 0001 78",
			want: []Frame{
				{Index: 1, Length: 3, Hex: "616263", Text: "abc"},
				{Index: 2, Length: 1, Hex: "78", Text: "x"},
			},
		},
		{
			name:   "empty stream decodes nothing",
			stream: "",
			want:   []Frame{},
		},
		{
			name:   "a declared count of zero is a message with no payload",
			stream: "0000 0001 78",
			want: []Frame{
				{Index: 1, Length: 0, Hex: "", Text: ""},
				{Index: 2, Length: 1, Hex: "78", Text: "x"},
			},
		},
		{
			name:   "non-printable payload bytes render as dots",
			stream: "0003 610062",
			want:   []Frame{{Index: 1, Length: 3, Hex: "610062", Text: "a.b"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, Case{Stream: tc.stream})
			if r.Error != "" {
				t.Fatalf("unexpected rejection: %s", r.Error)
			}
			if len(r.Frames) != len(tc.want) {
				t.Fatalf("got %d frames, want %d", len(r.Frames), len(tc.want))
			}
			for i, f := range r.Frames {
				if f != tc.want[i] {
					t.Fatalf("frame %d: %+v, want %+v", i, f, tc.want[i])
				}
			}
		})
	}
}

// TestChunkedReadsAgree keeps the pre-upgrade fragmented-read coverage: the
// decoder must not depend on physical read boundaries.
func TestChunkedReadsAgree(t *testing.T) {
	const stream = "0003 616263 0001 78"
	raw, err := hex.DecodeString(strings.ReplaceAll(stream, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	whole := one(t, Case{Stream: stream})
	for n := 1; n <= len(raw); n++ {
		got := one(t, Case{Stream: stream, Chunk: n})
		if got.Error != "" {
			t.Fatalf("chunk %d: %s", n, got.Error)
		}
		if len(got.Frames) != len(whole.Frames) {
			t.Fatalf("chunk %d: %d frames, want %d", n, len(got.Frames), len(whole.Frames))
		}
		for i, f := range got.Frames {
			if f != whole.Frames[i] {
				t.Fatalf("chunk %d frame %d: %+v", n, i, f)
			}
		}
	}
	// decode must also accept a reader that returns short reads directly.
	v, err := decode(&chunks{b: append([]byte{}, raw...), n: 1})
	if err != nil || len(v) != 2 || string(v[0]) != "abc" || string(v[1]) != "x" {
		t.Fatalf("decode over one-byte reads: %q %v", v, err)
	}
}

// TestRejectedStreams keeps every rejection the pre-upgrade tests covered.
func TestRejectedStreams(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream string
		chunk  int
		want   string
	}{
		{"single header byte", "00", 0, "truncated header: unexpected EOF"},
		{"truncated payload", "0002 61", 0, "truncated payload: unexpected EOF"},
		{"count of 1025 is one over the limit", "0401", 0, "frame exceeds 1024 bytes"},
		{"maximum possible count", "ffff", 0, "frame exceeds 1024 bytes"},
		{"trailing header byte after a good message", "0003 616263 00", 0, "truncated header: unexpected EOF"},
		{"odd number of hex digits", "000", 0, "stream is not an even number of hex digits"},
		{"not hex at all", "zz", 0, "stream is not an even number of hex digits"},
		{"negative chunk size", "0001 78", -1, "negative chunk size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A rejected stream is reported in place, not as a run failure.
			r := one(t, Case{Stream: tc.stream, Chunk: tc.chunk})
			if r.Error != tc.want {
				t.Fatalf("got %q, want %q", r.Error, tc.want)
			}
			if len(r.Frames) != 0 {
				t.Fatalf("rejected stream still reported %d frames", len(r.Frames))
			}
		})
	}
}

// TestFrameLimitBoundary checks the largest accepted message and the first
// rejected one, over the raw decoder.
func TestFrameLimitBoundary(t *testing.T) {
	for _, tc := range []struct {
		size int
		ok   bool
	}{{1024, true}, {1025, false}} {
		stream := append([]byte{byte(tc.size >> 8), byte(tc.size)}, bytes.Repeat([]byte("a"), tc.size)...)
		v, err := decode(bytes.NewReader(stream))
		if tc.ok {
			if err != nil || len(v) != 1 || len(v[0]) != tc.size {
				t.Fatalf("%d bytes must be accepted: %v", tc.size, err)
			}
			continue
		}
		if err == nil || err.Error() != "frame exceeds 1024 bytes" {
			t.Fatalf("%d bytes must be rejected, got %v", tc.size, err)
		}
	}
}

func TestCasesAreIndependentAndValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Stream: "0001 78"},
		{Name: "second", Stream: "ffff"},
		{Name: "third", Stream: "0001 78", Chunk: 1},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Error != "" || r.Results[0].Frames[0].Text != "x" || r.Results[0].Bytes != 3 {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "frame exceeds 1024 bytes" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A rejection must not leak into a later case.
	if r.Results[2].Error != "" || r.Results[2].Frames[0].Text != "x" || r.Results[2].Chunk != 1 {
		t.Fatalf("%+v", r.Results[2])
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"untrimmed name", []Case{{Name: " x"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate names", []Case{{Name: "x"}, {Name: "x"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
}
