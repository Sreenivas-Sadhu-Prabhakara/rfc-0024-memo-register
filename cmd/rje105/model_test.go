package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// one builds a single-submission scenario with the RFC's 60 second limit.
func one(prologue string, cards []string, waits []int, outcomes ...string) Scenario {
	if len(outcomes) == 0 {
		outcomes = []string{"accepted"}
	}
	return Scenario{WaitLimit: 60, Submissions: []Submission{{
		Name: "case", Prologue: prologue, Cards: cards, Waits: waits, Outcomes: outcomes,
	}}}
}

func only(t *testing.T, s Scenario) Result {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func TestFlagByteDecoding(t *testing.T) {
	// Bits are numbered 0-7 from left to right, so bits 0-1 are the two most
	// significant bits of the flag byte.
	for _, c := range []struct {
		prologue, first, bits, flagBits, class string
		typeZero, defined, flagZero            bool
	}{
		{"0000", "00", "00", "000000", "Class A (stream-oriented)", true, true, true},
		{"0040", "00", "01", "000000", "not defined, should not occur", true, false, true},
		{"0080", "00", "10", "000000", "Class B (variable-length record)", true, true, true},
		{"00c0", "00", "11", "000000", "Class C (fixed-length record)", true, true, true},
		// Bits 2-7 are not examined by RJE, so the class still decodes.
		{"00c5", "00", "11", "000101", "Class C (fixed-length record)", true, true, false},
		{"003f", "00", "00", "111111", "Class A (stream-oriented)", true, true, false},
		// A non-zero first byte is a finding, not an error: RJE discards it.
		{"ff80", "ff", "10", "000000", "Class B (variable-length record)", false, true, true},
	} {
		r := only(t, one(c.prologue, nil, nil))
		if r.FirstByte != c.first || r.TypeZero != c.typeZero || r.ClassBits != c.bits ||
			r.Class != c.class || r.Defined != c.defined || r.FlagBits != c.flagBits || r.FlagBitsZero != c.flagZero {
			t.Fatalf("prologue %s decoded as %+v", c.prologue, r)
		}
	}
	// Hex grouping and case are accepted; the reported prologue is normalised.
	if r := only(t, one("00 C0", nil, nil)); r.Prologue != "00c0" || r.Class != classes[3] {
		t.Fatal(r)
	}
}

func TestCardNormalisation(t *testing.T) {
	exact := strings.Repeat("A", 80)
	for _, c := range []struct {
		card, normalised, dropped, disposition string
		length, blanks                         int
	}{
		{exact, exact, "", "exact", 80, 0},
		{strings.Repeat("A", 79), strings.Repeat("A", 79) + " ", "", "padded", 79, 1},
		{strings.Repeat("A", 81), exact, "A", "truncated", 81, 0},
		{"//JOB", "//JOB" + strings.Repeat(" ", 75), "", "padded", 5, 75},
		{"", strings.Repeat(" ", 80), "", "padded", 0, 80},
		{exact + "TAIL", exact, "TAIL", "truncated", 84, 0},
	} {
		r := only(t, one("00c0", []string{c.card}, []int{1}))
		got := r.Cards[0]
		if got.Length != c.length || got.Normalised != c.normalised || got.Dropped != c.dropped ||
			got.Disposition != c.disposition || got.Blanks != c.blanks || len(got.Normalised) != 80 {
			t.Fatalf("card %d bytes normalised as %+v", len(c.card), got)
		}
		if c.disposition == "padded" && !strings.HasPrefix(got.Normalised, c.card) {
			t.Fatal("padding must be added on the right", got)
		}
		if c.disposition == "truncated" && c.card != got.Normalised+got.Dropped {
			t.Fatal("truncation must remove from the right", got)
		}
	}
	// Totals count each disposition once.
	r := only(t, one("00c0",
		[]string{exact, "short", exact + "X", "also short", exact},
		[]int{1, 2, 3, 4, 5}))
	if r.Exact != 2 || r.Padded != 2 || r.Truncated != 1 {
		t.Fatalf("got exact=%d padded=%d truncated=%d", r.Exact, r.Padded, r.Truncated)
	}
}

func TestWaitLimitBoundary(t *testing.T) {
	// RFC 105 terminates a connection if RJE waits MORE than the limit, so a
	// wait equal to the limit is within it and one second over is not.
	r := only(t, one("0000", []string{"a", "b"}, []int{60, 60}))
	if r.TerminatedAt != nil || r.NotProcessed != 0 || len(r.Cards) != 2 {
		t.Fatal("a wait exactly at the limit must not terminate the connection", r)
	}
	r = only(t, one("0000", []string{"a", "b", "c"}, []int{5, 61, 5}))
	if r.TerminatedAt == nil || *r.TerminatedAt != 2 || r.NotProcessed != 2 || len(r.Cards) != 1 || r.Padded != 1 {
		t.Fatal("a wait one second over the limit must terminate at that record", r)
	}
	// Only the first exceeded record is reported.
	r = only(t, one("0000", []string{"a", "b", "c"}, []int{999, 999, 999}))
	if r.TerminatedAt == nil || *r.TerminatedAt != 1 || r.NotProcessed != 3 || len(r.Cards) != 0 {
		t.Fatal(r)
	}
	// A shortened limit is honoured, since RFC 105 says it may change.
	s := one("0000", []string{"a"}, []int{30})
	s.WaitLimit = 29
	if r := only(t, s); r.TerminatedAt == nil || *r.TerminatedAt != 1 {
		t.Fatal(r)
	}
}

func TestLoginRetryRule(t *testing.T) {
	for _, c := range []struct {
		outcomes []string
		states   []string
		final    string
	}{
		{[]string{"accepted"}, []string{"connected"}, "connected"},
		{[]string{"rejected"}, []string{"should reissue"}, "should reissue"},
		{[]string{"rejected", "accepted"}, []string{"should reissue", "connected"}, "connected"},
		{[]string{"rejected", "rejected"}, []string{"should reissue", "resources exhausted"}, "resources exhausted"},
		{[]string{"rejected", "rejected", "accepted"},
			[]string{"should reissue", "resources exhausted", "not evaluated"}, "not evaluated"},
		{[]string{"accepted", "rejected"}, []string{"connected", "not evaluated"}, "not evaluated"},
	} {
		r := only(t, one("0000", nil, nil, c.outcomes...))
		if len(r.Attempts) != len(c.states) || r.Login != c.final {
			t.Fatalf("%v gave %+v (%s)", c.outcomes, r.Attempts, r.Login)
		}
		for i, want := range c.states {
			if r.Attempts[i].State != want || r.Attempts[i].Outcome != c.outcomes[i] || r.Attempts[i].Note == "" {
				t.Fatalf("%v attempt %d: %+v", c.outcomes, i+1, r.Attempts[i])
			}
		}
	}
}

func TestRejectedInput(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func() Scenario
	}{
		{"no submissions", func() Scenario { s := one("0000", nil, nil); s.Submissions = nil; return s }},
		{"too many submissions", func() Scenario {
			s := one("0000", nil, nil)
			for len(s.Submissions) <= maxSubmissions {
				s.Submissions = append(s.Submissions, s.Submissions[0])
			}
			return s
		}},
		{"blank name", func() Scenario { s := one("0000", nil, nil); s.Submissions[0].Name = "  "; return s }},
		{"empty name", func() Scenario { s := one("0000", nil, nil); s.Submissions[0].Name = ""; return s }},
		{"malformed hex", func() Scenario { return one("00zz", nil, nil) }},
		{"odd hex digits", func() Scenario { return one("000", nil, nil) }},
		{"one prologue byte", func() Scenario { return one("00", nil, nil) }},
		{"three prologue bytes", func() Scenario { return one("0000c0", nil, nil) }},
		{"empty prologue", func() Scenario { return one("", nil, nil) }},
		{"too many cards", func() Scenario {
			cards, waits := make([]string, maxCards+1), make([]int, maxCards+1)
			return one("0000", cards, waits)
		}},
		{"non-printable byte", func() Scenario { return one("0000", []string{"ok\x00"}, []int{1}) }},
		{"tab is not printable", func() Scenario { return one("0000", []string{"a\tb"}, []int{1}) }},
		{"high byte", func() Scenario { return one("0000", []string{"a\x7f"}, []int{1}) }},
		{"negative wait", func() Scenario { return one("0000", []string{"a"}, []int{-1}) }},
		{"zero wait limit", func() Scenario { s := one("0000", nil, nil); s.WaitLimit = 0; return s }},
		{"negative wait limit", func() Scenario { s := one("0000", nil, nil); s.WaitLimit = -60; return s }},
		{"card over the byte bound", func() Scenario {
			return one("0000", []string{strings.Repeat("A", maxCardBytes+1)}, []int{1})
		}},
		{"wait count mismatch", func() Scenario { return one("0000", []string{"a", "b"}, []int{1}) }},
		{"no connection outcomes", func() Scenario { s := one("0000", nil, nil); s.Submissions[0].Outcomes = nil; return s }},
		{"unknown connection outcome", func() Scenario { return one("0000", nil, nil, "queued") }},
	} {
		if _, err := plan(c.build()); err == nil {
			t.Fatalf("accepted %s", c.name)
		}
	}
	// A card exactly at the byte bound is accepted and truncated.
	if r := only(t, one("0000", []string{strings.Repeat("A", maxCardBytes)}, []int{1})); r.Truncated != 1 {
		t.Fatal(r)
	}
	// The maximum card count is accepted.
	if r := only(t, one("0000", make([]string, maxCards), make([]int, maxCards))); r.Padded != maxCards {
		t.Fatal(r.Padded)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil || len(r.Results) != 4 || r.WaitLimit != 60 {
		t.Fatal(err, r.WaitLimit, len(r.Results))
	}
	for i, w := range []struct {
		class                    string
		padded, truncated, exact int
		terminated, notProcessed int
		login                    string
	}{
		{"Class A (stream-oriented)", 0, 0, 2, 0, 0, "connected"},
		{"Class C (fixed-length record)", 1, 1, 1, 0, 0, "connected"},
		{"not defined, should not occur", 1, 0, 0, 0, 0, "resources exhausted"},
		{"Class C (fixed-length record)", 0, 0, 1, 2, 2, "connected"},
	} {
		v := r.Results[i]
		at := 0
		if v.TerminatedAt != nil {
			at = *v.TerminatedAt
		}
		if v.Class != w.class || v.Padded != w.padded || v.Truncated != w.truncated || v.Exact != w.exact ||
			at != w.terminated || v.NotProcessed != w.notProcessed || v.Login != w.login {
			t.Fatalf("submission %d: %+v", i+1, v)
		}
	}
	if r.Results[2].FlagBitsZero || r.Results[3].TypeZero {
		t.Fatal("expected stray flag bits and a non-zero first byte in the sample")
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil ||
		!strings.Contains(out.String(), "not processed") {
		t.Fatal("HTML termination notice", err)
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	raw, _ := json.Marshal(one("0000", []string{"<script>alert(1)</script>"}, []int{1}))
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil ||
		strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err = run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err = run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
