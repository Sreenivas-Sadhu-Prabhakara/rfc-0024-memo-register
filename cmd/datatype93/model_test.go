package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(t *testing.T, octets, claim string) Result {
	t.Helper()
	r, e := plan(Scenario{[]Message{{"case", octets, claim}}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

// Index into Result.Readings; readings are emitted bare-32 first, then typed.
const (
	bare  = 0
	typed = 1
)

func socketOf(t *testing.T, r Reading) uint32 {
	t.Helper()
	if r.Socket == nil {
		t.Fatalf("%s recovered no socket: %+v", r.Reading, r)
	}
	return *r.Socket
}

func TestBothReadingsDecoded(t *testing.T) {
	for _, c := range []struct {
		name       string
		octets     string
		claim      string
		typedConst bool
		bareConst  bool
		ambiguous  bool
		agrees     bool
		verdict    string
		bareLength bool
		typedLen   bool
	}{
		{
			name: "five octets, leading zero code, typed only",
			// 00 00 00 05 00: typed reads 0x00000500 = 1280, bare reads 0x00000005 = 5.
			octets: "0000000500", claim: "typed",
			typedConst: true, bareConst: false, agrees: true, typedLen: true,
			verdict: "unambiguous: only the typed reading is self-consistent",
		},
		{
			name: "four octets, bare only",
			// 00 00 04 00: bare reads 1024; typed cannot reach four octets past the code.
			octets: "00000400", claim: "bare-32",
			bareConst: true, agrees: false, bareLength: true,
			verdict: "unambiguous: only the bare-32 reading is self-consistent",
		},
		{
			name: "odd socket under the reading that recovers it",
			// 00 00 04 00 01: typed reads 0x00040001 = 262145, odd; bare reads 1024.
			octets: "0000040001", claim: "typed",
			bareConst: true, agrees: true, typedLen: true,
			verdict: "unambiguous: only the bare-32 reading is self-consistent",
		},
		{
			name: "non-zero data type code",
			// 01 00 00 04 00: typed socket 1024 is even but the code is 0x01.
			octets: "0100000400", claim: "typed",
			bareConst: true, agrees: true, typedLen: true,
			verdict: "unambiguous: only the bare-32 reading is self-consistent",
		},
		{
			name: "legal under both readings",
			// 00 00 00 04 00: bare reads 4, typed reads 1024; both even, code zero.
			octets: "0000000400", claim: "bare-32",
			bareConst: true, typedConst: true, ambiguous: true, agrees: false, typedLen: true,
			verdict: "ambiguous: these octets yield a legal even socket under both readings, 4 under bare-32 and 1024 under typed",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := one(t, c.octets, c.claim)
			if r.Readings[bare].SelfConsistent != c.bareConst || r.Readings[typed].SelfConsistent != c.typedConst {
				t.Fatalf("self-consistency: %+v", r.Readings)
			}
			if r.Ambiguous != c.ambiguous || r.ClaimAgrees != c.agrees || r.Verdict != c.verdict {
				t.Fatalf("verdict %q ambiguous=%v agrees=%v", r.Verdict, r.Ambiguous, r.ClaimAgrees)
			}
			if r.Readings[bare].LengthExact != c.bareLength || r.Readings[typed].LengthExact != c.typedLen {
				t.Fatalf("length: %+v", r.Readings)
			}
			if r.Prescribed != "typed" {
				t.Fatal("RFC 93 prescribes the typed reading", r.Prescribed)
			}
		})
	}
}

func TestConcreteDecoding(t *testing.T) {
	// Octet order: most significant octet first, under both readings.
	r := one(t, "0000000500", "typed")
	if got := socketOf(t, r.Readings[typed]); got != 1280 {
		t.Fatal("typed socket", got)
	}
	if got := socketOf(t, r.Readings[bare]); got != 5 {
		t.Fatal("bare socket", got)
	}
	if r.Readings[typed].Code == nil || *r.Readings[typed].Code != 0 || !*r.Readings[typed].CodeZero {
		t.Fatal("typed code", r.Readings[typed])
	}
	if r.Readings[bare].Code != nil || r.Readings[bare].CodeZero != nil {
		t.Fatal("bare reading invented a data type code", r.Readings[bare])
	}
	if r.Readings[bare].Trailing != 1 || r.Readings[bare].LengthExact || !r.Readings[bare].Decodable {
		t.Fatal("bare length accounting", r.Readings[bare])
	}
	if r.Spaced != "00 00 00 05 00" || r.Count != 5 {
		t.Fatal("octet display", r.Spaced, r.Count)
	}

	// Odd socket is flagged under the reading that recovers it, and only there.
	r = one(t, "0000040001", "typed")
	if socketOf(t, r.Readings[typed]) != 262145 || *r.Readings[typed].SocketEven {
		t.Fatal("odd typed socket", r.Readings[typed])
	}
	if !strings.Contains(r.Readings[typed].FindingsText(), "socket 262145 is odd") {
		t.Fatal("odd socket not flagged", r.Readings[typed].FindingsText())
	}
	if !*r.Readings[bare].SocketEven || strings.Contains(r.Readings[bare].FindingsText(), "odd") {
		t.Fatal("bare reading flagged for the typed reading's socket", r.Readings[bare])
	}

	// Non-zero leading octet.
	r = one(t, "0100000400", "typed")
	if *r.Readings[typed].Code != 1 || *r.Readings[typed].CodeZero {
		t.Fatal("code", r.Readings[typed])
	}
	if !strings.Contains(r.Readings[typed].FindingsText(), "0x01 is not zero, the only code currently defined") {
		t.Fatal("code not flagged", r.Readings[typed].FindingsText())
	}
	if socketOf(t, r.Readings[typed]) != 1024 || !*r.Readings[typed].SocketEven {
		t.Fatal("even socket behind a bad code", r.Readings[typed])
	}

	// Four octets: the typed reading cannot decode at all.
	r = one(t, "00000400", "bare-32")
	if r.Readings[typed].Decodable || r.Readings[typed].Socket != nil || r.Readings[typed].LengthExact {
		t.Fatal("typed decoded four octets", r.Readings[typed])
	}
	if !strings.Contains(r.Readings[typed].FindingsText(), "too short") || !strings.Contains(r.Readings[typed].LengthText(), "needs 5 octets") {
		t.Fatal("short typed message not reported", r.Readings[typed])
	}
	if socketOf(t, r.Readings[bare]) != 1024 || !r.Readings[bare].LengthExact || r.Readings[bare].FindingsText() != "none" {
		t.Fatal("clean bare message", r.Readings[bare])
	}
	if r.ClaimAgrees || !strings.Contains(r.ClaimNote, "disagrees with RFC 93") {
		t.Fatal("claim disagreement not reported", r.ClaimNote)
	}

	// Maximum-width socket under each reading.
	r = one(t, "fffffffe", "bare-32")
	if socketOf(t, r.Readings[bare]) != 4294967294 || !r.Readings[bare].SelfConsistent {
		t.Fatal("top of the socket space", r.Readings[bare])
	}
	r = one(t, "00FFFFFFFE", "typed")
	if socketOf(t, r.Readings[typed]) != 4294967294 || !r.Readings[typed].SelfConsistent {
		t.Fatal("uppercase hex, top of the socket space", r.Readings[typed])
	}

	// No reading is self-consistent: odd both ways.
	r = one(t, "0000000101", "typed")
	if len(r.Consistent) != 0 || r.Ambiguous || r.ConsistentText() != "none" {
		t.Fatal("accepted odd sockets", r)
	}
	if r.Verdict != "no reading is self-consistent; these octets are not a legal ICP socket message either way" {
		t.Fatal(r.Verdict)
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name     string
		scenario Scenario
	}{
		{"no messages", Scenario{}},
		{"empty message list", Scenario{[]Message{}}},
		{"more than 20 messages", Scenario{make([]Message, 21)}},
		{"blank name", Scenario{[]Message{{"", "00000400", "bare-32"}}}},
		{"untrimmed name", Scenario{[]Message{{" case", "00000400", "bare-32"}}}},
		{"duplicate name", Scenario{[]Message{{"case", "00000400", "bare-32"}, {"case", "00000400", "typed"}}}},
		{"over-long name", Scenario{[]Message{{strings.Repeat("x", 101), "00000400", "bare-32"}}}},
		{"non-hex digit", Scenario{[]Message{{"case", "0000zz00", "bare-32"}}}},
		{"odd hex digit count", Scenario{[]Message{{"case", "0000040", "bare-32"}}}},
		{"empty octet string", Scenario{[]Message{{"case", "", "bare-32"}}}},
		{"seventeen octets", Scenario{[]Message{{"case", strings.Repeat("00", 17), "bare-32"}}}},
		{"unknown claimed reading", Scenario{[]Message{{"case", "00000400", "bare32"}}}},
		{"blank claimed reading", Scenario{[]Message{{"case", "00000400", ""}}}},
	} {
		if _, e := plan(c.scenario); e == nil {
			t.Fatal("accepted invalid input:", c.name)
		}
	}
	// Short, odd, mis-typed and ambiguous messages are findings, not errors.
	for _, octets := range []string{"00", "0001", "000001", "ff", strings.Repeat("00", 16), "0000000400"} {
		if _, e := plan(Scenario{[]Message{{"case", octets, "typed"}}}); e != nil {
			t.Fatal("rejected a reportable message:", octets, e)
		}
	}
	if r := one(t, "00", "typed"); r.Readings[bare].Decodable || r.Readings[typed].Decodable || len(r.Consistent) != 0 {
		t.Fatal("decoded a one-octet message", r)
	}
	if r := one(t, strings.Repeat("00", 16), "typed"); !r.Ambiguous || r.Readings[bare].Trailing != 12 || r.Readings[typed].Trailing != 11 {
		t.Fatal("sixteen-octet accounting", r)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("messages.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 5 {
		t.Fatal(e, len(r.Results))
	}
	for i, w := range []struct {
		consistent string
		ambiguous  bool
		agrees     bool
	}{
		{"typed", false, true},
		{"bare-32", false, false},
		{"bare-32", false, true},
		{"bare-32", false, true},
		{"bare-32, typed", true, false},
	} {
		v := r.Results[i]
		if v.ConsistentText() != w.consistent || v.Ambiguous != w.ambiguous || v.ClaimAgrees != w.agrees {
			t.Fatalf("sample %d: %+v", i, v)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"updates RFC 66 and RFC 80", "4 under bare-32 and 1024 under typed", "most significant octet first"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal("HTML missing:", want)
		}
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"00000400\"", "4", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	raw, _ := json.Marshal(Scenario{[]Message{{"<script>alert(1)</script>", "00000400", "bare-32"}}})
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
