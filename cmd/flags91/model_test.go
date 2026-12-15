package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(flags ...Flag) Scenario { return Scenario{[]Stream{{"case", flags}}} }
func w(op string) Flag           { return Flag{op, nil} }
func c(op string, n uint32) Flag {
	return Flag{op, &n}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Streams[0]
}
func kinds(r Result) string {
	k := make([]string, len(r.Findings))
	for i, f := range r.Findings {
		k[i] = f.Kind
	}
	return strings.Join(k, ",")
}

func TestDecodeAndValidate(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		flags                    []Flag
		kinds                    string
		bits, data, ignored      uint64
		whyte, block, rs, gs, fs int
		escaped                  bool
	}{
		{name: "SIZE then BLOCK then EOM is clean",
			flags: []Flag{c("SIZE", 36), c("BLOCK", 4), c("EOM", 188)},
			bits:  188, data: 144, whyte: 2, block: 1},
		{name: "BLOCK before any SIZE is the definite error",
			flags: []Flag{c("BLOCK", 4), c("EOM", 32)},
			kinds: "missing_size", bits: 32, whyte: 1, block: 1},
		{name: "ASCII before any SIZE is the stated exception",
			flags: []Flag{c("ASCII", 4), c("EOM", 64)},
			bits:  64, data: 32, whyte: 1, block: 1},
		{name: "missing EOM is flagged",
			flags: []Flag{c("SIZE", 8), c("BLOCK", 1)},
			kinds: "missing_eom", bits: 32, data: 8, whyte: 1, block: 1},
		{name: "missing EOM after ESC is not flagged",
			flags: []Flag{c("SIZE", 8), c("BLOCK", 1), w("ESC")},
			bits:  36, data: 8, whyte: 2, block: 1, escaped: true},
		{name: "EOM present but not last is still a missing EOM",
			flags: []Flag{c("SIZE", 8), c("EOM", 32), w("RS")},
			kinds: "missing_eom", bits: 36, whyte: 3, rs: 1},
		{name: "EOM bit count disagreeing with the recomputed count",
			flags: []Flag{c("SIZE", 8), c("BLOCK", 1), c("EOM", 999)},
			kinds: "eom_bit_count_mismatch", bits: 52, data: 8, whyte: 2, block: 1},
		{name: "reserved operation 5 is rejected",
			flags: []Flag{w("NUL"), w("RESERVED"), c("EOM", 28)},
			kinds: "reserved_operation", bits: 28, whyte: 3},
		{name: "byte size zero is accepted",
			flags: []Flag{c("SIZE", 0), c("BLOCK", 7), c("EOM", 44)},
			bits:  44, whyte: 2, block: 1},
		{name: "byte size 255 is accepted",
			flags: []Flag{c("SIZE", 255), c("BLOCK", 1), c("EOM", 299)},
			bits:  299, data: 255, whyte: 2, block: 1},
		{name: "16-bit EOM count carries a total an 8-bit count could not",
			flags: []Flag{c("SIZE", 36), c("BLOCK", 20), c("EOM", 764)},
			bits:  764, data: 720, whyte: 2, block: 1},
		{name: "separators imply record, group and file structure",
			flags: []Flag{c("SIZE", 8), c("BLOCK", 1), w("RS"), c("BLOCK", 1), w("RS"), w("GS"), w("FS"), c("EOM", 88)},
			bits:  88, data: 16, whyte: 6, block: 2, rs: 2, gs: 1, fs: 1},
		{name: "NUL and IGNORE are space fillers inside the bit total",
			flags: []Flag{w("NUL"), c("IGNORE", 12), c("SIZE", 8), c("ASCII", 2), c("EOM", 88)},
			bits:  88, data: 16, ignored: 12, whyte: 4, block: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := inspect(t, one(tc.flags...))
			if got := kinds(r); got != tc.kinds {
				t.Fatalf("findings = %q, want %q (%v)", got, tc.kinds, r.Findings)
			}
			if r.TotalBits != tc.bits || r.DataBits != tc.data || r.IgnoredBits != tc.ignored {
				t.Fatalf("bits = %d/%d/%d, want %d/%d/%d", r.TotalBits, r.DataBits, r.IgnoredBits, tc.bits, tc.data, tc.ignored)
			}
			if r.WhyteFlags != tc.whyte || r.BlockFlags != tc.block || r.WhyteFlags+r.BlockFlags != len(tc.flags) {
				t.Fatalf("classes = %d whyte / %d block, want %d/%d", r.WhyteFlags, r.BlockFlags, tc.whyte, tc.block)
			}
			if r.Records != tc.rs || r.Groups != tc.gs || r.Files != tc.fs || r.Escaped != tc.escaped {
				t.Fatalf("structure = %d/%d/%d esc=%v", r.Records, r.Groups, r.Files, r.Escaped)
			}
			if r.Clean() != (tc.kinds == "") {
				t.Fatal("Clean disagrees with findings")
			}
		})
	}
}

func TestFindingDetailNamesBothCounts(t *testing.T) {
	r := inspect(t, one(c("SIZE", 8), c("BLOCK", 1), c("EOM", 999)))
	f := r.Findings[0]
	if f.Index != 2 || f.Operation != "EOM" || !strings.Contains(f.Detail, "999") || !strings.Contains(f.Detail, "52") {
		t.Fatal("mismatch detail must name stated and recomputed counts", f)
	}
	if r.StatedBits == nil || *r.StatedBits != 999 {
		t.Fatal("stated bit count not reported", r.StatedBits)
	}
	r = inspect(t, one(c("BLOCK", 4), c("EOM", 32)))
	if r.Findings[0].Index != 0 || r.Findings[0].Operation != "BLOCK" || !strings.Contains(r.Findings[0].Detail, "definite error") {
		t.Fatal("missing SIZE must cite the flag that triggered it", r.Findings)
	}
	r = inspect(t, one(c("SIZE", 8), c("BLOCK", 1)))
	if r.Findings[0].Index != 1 || r.Findings[0].Operation != "BLOCK" {
		t.Fatal("missing EOM must name the last flag", r.Findings)
	}
	if r = inspect(t, one(w("NUL"))); kinds(r) != "missing_eom" || r.Findings[0].Index != 0 {
		t.Fatal(r.Findings)
	}
}

func TestPerFlagDecoding(t *testing.T) {
	r := inspect(t, one(c("SIZE", 36), c("BLOCK", 4), c("EOM", 188)))
	for i, want := range []Decoded{
		{Index: 0, Operation: "SIZE", Code: 7, Class: "whyte", FlagBits: 12, DataBits: 0, ThroughBits: 12},
		{Index: 1, Operation: "BLOCK", Code: 15, Class: "block", FlagBits: 12, DataBits: 144, ThroughBits: 168},
		{Index: 2, Operation: "EOM", Code: 6, Class: "whyte", FlagBits: 20, DataBits: 0, ThroughBits: 188},
	} {
		g := r.Flags[i]
		if g.Index != want.Index || g.Operation != want.Operation || g.Code != want.Code || g.Class != want.Class || g.FlagBits != want.FlagBits || g.DataBits != want.DataBits || g.ThroughBits != want.ThroughBits {
			t.Fatalf("flag %d = %+v, want %+v", i, g, want)
		}
	}
	if r.Flags[0].ByteSize != nil || r.Flags[1].ByteSize == nil || *r.Flags[1].ByteSize != 36 {
		t.Fatal("byte size in effect", r.Flags)
	}
	// A later SIZE must not retroactively change an earlier block's byte size.
	r = inspect(t, one(c("SIZE", 8), c("BLOCK", 1), c("SIZE", 16), c("BLOCK", 1), c("EOM", 92)))
	if *r.Flags[1].ByteSize != 8 || *r.Flags[3].ByteSize != 16 || r.DataBits != 24 || kinds(r) != "" {
		t.Fatal("SIZE tracking", r.Flags, r.DataBits, r.Findings)
	}
	// ASCII carries its implicit 8-bit byte size even with no SIZE flag at all.
	r = inspect(t, one(c("ASCII", 4), c("EOM", 64)))
	if r.Flags[0].ByteSize == nil || *r.Flags[0].ByteSize != 8 {
		t.Fatal("ASCII implicit byte size", r.Flags)
	}
}

func TestRejections(t *testing.T) {
	long := make([]Flag, 501)
	for i := range long {
		long[i] = w("NUL")
	}
	for _, tc := range []struct {
		name string
		s    Scenario
		want string
	}{
		{"no streams", Scenario{}, "1..20 streams"},
		{"too many streams", Scenario{make([]Stream, 21)}, "1..20 streams"},
		{"empty stream name", Scenario{[]Stream{{"", []Flag{w("NUL")}}}}, "must not be blank"},
		{"whitespace stream name", Scenario{[]Stream{{"  ", []Flag{w("NUL")}}}}, "must not be blank"},
		{"unknown operation", one(w("BLOK")), "unknown operation"},
		{"lowercase operation", one(w("block")), "unknown operation"},
		{"count on a flag that takes none", one(c("RS", 1)), "takes no count"},
		{"count on NUL", one(c("NUL", 0)), "takes no count"},
		{"count on reserved", one(c("RESERVED", 1)), "takes no count"},
		{"count missing on BLOCK", one(w("BLOCK")), "requires a count"},
		{"count missing on EOM", one(w("EOM")), "requires a count"},
		{"count missing on SIZE", one(w("SIZE")), "requires a count"},
		{"count missing on IGNORE", one(w("IGNORE")), "requires a count"},
		{"8-bit count overflow", one(c("SIZE", 8), c("BLOCK", 256)), "8-bit BLOCK count field"},
		{"8-bit IGNORE overflow", one(c("IGNORE", 256)), "8-bit IGNORE count field"},
		{"16-bit EOM count overflow", one(c("EOM", 65536)), "16-bit EOM count field"},
		{"byte size 256", one(c("SIZE", 256)), "outside the permitted 0..255 bits"},
		{"more than 500 flags", Scenario{[]Stream{{"case", long}}}, "more than the 500 permitted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, e := plan(tc.s)
			if e == nil {
				t.Fatal("accepted invalid input")
			}
			if !strings.Contains(e.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", e, tc.want)
			}
		})
	}
	if e := func() error { _, e := plan(one(w("BLOK"))); return e }(); !strings.Contains(e.Error(), "NUL, RS, GS, FS, ESC, RESERVED, EOM, SIZE, IGNORE, SYS, CONTROL, STATUS, LABEL, KEY, ASCII, BLOCK") {
		t.Fatal("unknown operation must list the sixteen", e)
	}
}

func TestAcceptedBoundaries(t *testing.T) {
	// Field widths at their maxima, and 500 flags, are accepted.
	if r := inspect(t, one(c("EOM", 65535))); r.TotalBits != 20 || kinds(r) != "eom_bit_count_mismatch" {
		t.Fatal("EOM 65535 must be a finding, not a rejection", r)
	}
	if r := inspect(t, one(c("SIZE", 255), c("BLOCK", 255), c("EOM", 65069))); kinds(r) != "" || r.DataBits != 65025 {
		t.Fatal("maximum 8-bit counts", r.TotalBits, r.DataBits, r.Findings)
	}
	full := make([]Flag, 500)
	for i := range full {
		full[i] = w("NUL")
	}
	full[499] = c("EOM", 2016)
	if r := inspect(t, one(full...)); kinds(r) != "" || r.TotalBits != 2016 {
		t.Fatal("500 flags", r.TotalBits, r.Findings)
	}
	// Streams are independent: the SIZE of one does not carry into the next.
	s := Scenario{[]Stream{{"first", []Flag{c("SIZE", 8), c("BLOCK", 1), c("EOM", 52)}}, {"second", []Flag{c("BLOCK", 1), c("EOM", 32)}}}}
	r, e := plan(s)
	if e != nil || kinds(r.Streams[0]) != "" || kinds(r.Streams[1]) != "missing_size" {
		t.Fatal("streams must not share byte size", e, r.Streams)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("streams.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Streams) != 4 {
		t.Fatal(e, len(r.Streams))
	}
	for i, want := range []struct {
		kinds string
		bits  uint64
	}{{"", 192}, {"", 76}, {"missing_size", 32}, {"eom_bit_count_mismatch", 104}} {
		if got := kinds(r.Streams[i]); got != want.kinds || r.Streams[i].TotalBits != want.bits {
			t.Fatalf("stream %d = %q/%d, want %q/%d", i, got, r.Streams[i].TotalBits, want.kinds, want.bits)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "EOM states 200 bits but the message recomputes to 104 bits") {
		t.Fatal("HTML findings", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537),
		strings.Replace(string(data), "\"count\": 36", "\"count\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	raw, _ := json.Marshal(Scenario{[]Stream{{"<script>alert(1)</script>", []Flag{c("EOM", 20)}}}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg accepted")
	}
}
