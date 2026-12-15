package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(t *testing.T, alt string, m Message) Check {
	t.Helper()
	r, err := plan(Scenario{Alternative: alt, Messages: []Message{m}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Checks[0]
}

func joined(c Check) string { return strings.Join(c.Findings, " | ") }

func TestSettledCommandLengths(t *testing.T) {
	for _, tc := range []struct {
		command  string
		bits     int
		expected int
		findings int
		want     string
	}{
		{"ECO", 8, 8, 0, ""},
		{"eco", 8, 8, 0, ""},
		{"ECO", 16, 8, 1, "recommendation 1: ECO should be 8 bits long, not 16"},
		{"ECO", 96, 8, 1, "recommendation 1: ECO should be 8 bits long, not 96"},
		{"ERP", 8, 8, 0, ""},
		{"ERP", 24, 8, 1, "recommendation 1: ERP should be 8 bits long, not 24"},
		{"ERR", 96, 96, 0, ""},
		{"ERR", 95, 96, 2, "recommendation 2: ERR should be 96 bits long, not 95"},
		{"ERR", 97, 96, 2, "recommendation 2: ERR should be 96 bits long, not 97"},
		{"ERR", 88, 96, 1, "recommendation 2: ERR should be 96 bits long, not 88"},
		{"RST", 8, 8, 0, ""},
		{"RRP", 8, 8, 0, ""},
		{"RST", 16, 8, 1, "recommendation 5: RST should be 8 bits long, not 16"},
		{"ALL", 3840, 0, 0, ""},
	} {
		c := one(t, "a", Message{Name: "case", Command: tc.command, Bits: tc.bits})
		if c.Expected != tc.expected || len(c.Findings) != tc.findings || c.Conforms != (tc.findings == 0) {
			t.Fatalf("%s/%d bits: %+v", tc.command, tc.bits, c)
		}
		if tc.want != "" && !strings.Contains(joined(c), tc.want) {
			t.Fatalf("%s/%d bits: want %q, got %q", tc.command, tc.bits, tc.want, joined(c))
		}
	}
	// 95 and 97 bits break recommendation 7 as well: neither is a whole byte.
	for _, bits := range []int{95, 97} {
		c := one(t, "a", Message{Name: "case", Command: "ERR", Bits: bits})
		if !strings.Contains(joined(c), "integral number of 8-bit bytes") {
			t.Fatalf("%d bits: %q", bits, joined(c))
		}
	}
}

func TestDiscontinuedAndEliminated(t *testing.T) {
	c := one(t, "a", Message{Name: "case", Command: "Cease", Bits: 8})
	if c.Conforms || len(c.Findings) != 1 || c.Expected != 0 ||
		!strings.Contains(c.Findings[0], "recommendation 4: the Cease mechanism should be discontinued") {
		t.Fatal(c)
	}
	c = one(t, "a", Message{Name: "case", Command: "DATA", Bits: 160, ByteCount: 20, ByteSize: 8, DataType: "transparent"})
	if c.Conforms || len(c.Findings) != 1 ||
		!strings.Contains(c.Findings[0], "recommendation 3: Message Data Types should be eliminated") ||
		!strings.Contains(c.Findings[0], "transparent") {
		t.Fatal(c)
	}
	// A data message without a declared type keeps clear of recommendation 3.
	if c := one(t, "a", Message{Name: "case", Command: "DATA", Bits: 160, ByteCount: 20, ByteSize: 8}); !c.Conforms {
		t.Fatal(c)
	}
}

func TestFlowControlBits(t *testing.T) {
	for _, tc := range []struct {
		count, size, bits, flow, findings int
	}{
		{256, 8, 2048, 2048, 0}, // 256 x 8 = 2048 by hand.
		{7, 36, 252, 252, 0},    // 7 x 36 = 252 by hand.
		{256, 8, 2047, 2048, 1}, // stated length disagrees with count x size.
		{65535, 255, maxBits, maxBits, 0},
	} {
		c := one(t, "a", Message{Name: "case", Command: "DATA", Bits: tc.bits, ByteCount: tc.count, ByteSize: tc.size})
		if !c.Data || c.FlowBits != tc.flow || len(c.Findings) != tc.findings || c.ControlBytes != 0 ||
			c.WithinA != nil || c.WithinB != nil || c.Verdict("a") != "not applicable" || c.Verdict("b") != "not applicable" {
			t.Fatalf("%d x %d: %+v", tc.count, tc.size, c)
		}
		if tc.findings == 1 && !strings.Contains(joined(c), "256 x 8 = 2048, not the stated 2047") {
			t.Fatal(joined(c))
		}
	}
}

func TestUnresolvedControlMessageLimit(t *testing.T) {
	for _, tc := range []struct {
		bits, bytes int
		withinA     bool
		withinB     bool
	}{
		{8, 1, true, true},
		{960, 120, true, true},    // exactly alternative (b)'s limit.
		{968, 121, true, false},   // one byte past (b), well inside (a).
		{3840, 480, true, false},  // the deliberate split case.
		{8000, 1000, true, false}, // exactly alternative (a)'s limit.
		{8008, 1001, false, false},
	} {
		// The verdicts do not depend on which alternative was chosen: both are
		// always reported, because RFC 102 settled neither.
		for _, alt := range []string{"a", "b"} {
			c := one(t, alt, Message{Name: "case", Command: "ALL", Bits: tc.bits})
			if c.Data || c.ControlBytes != tc.bytes || c.WithinA == nil || c.WithinB == nil ||
				*c.WithinA != tc.withinA || *c.WithinB != tc.withinB {
				t.Fatalf("%d bits under %q: %+v", tc.bits, alt, c)
			}
			wantA, wantB := "over", "over"
			if tc.withinA {
				wantA = "within"
			}
			if tc.withinB {
				wantB = "within"
			}
			if c.Verdict("a") != wantA || c.Verdict("b") != wantB || c.Split() != (tc.withinA != tc.withinB) {
				t.Fatalf("%d bits under %q: %q/%q split=%v", tc.bits, alt, c.Verdict("a"), c.Verdict("b"), c.Split())
			}
			// Breaking the unresolved limit is never a settled-recommendation finding.
			if !c.Conforms || len(c.Findings) != 0 {
				t.Fatalf("%d bits: unresolved question recorded as a finding: %v", tc.bits, c.Findings)
			}
		}
	}
	// 3840 bits is 480 bytes: legal under (a), illegal under (b), and the
	// report says so whichever alternative the operator picked.
	for alt, text := range map[string]string{"a": "(a) no special limit, about 1000 bytes", "b": "(b) 120 bytes"} {
		r, err := plan(Scenario{Alternative: alt, Messages: []Message{{Name: "batch", Command: "ALL", Bits: 3840}}})
		if err != nil {
			t.Fatal(err)
		}
		limit := limitA
		if alt == "b" {
			limit = limitB
		}
		if r.AlternativeText != text || r.LimitBytes != limit || !r.Unresolved || r.SplitVerdicts != 1 ||
			r.Checks[0].Verdict("a") != "within" || r.Checks[0].Verdict("b") != "over" {
			t.Fatalf("%q: %+v", alt, r)
		}
	}
}

func TestFullDuplexRecommendedAgainst(t *testing.T) {
	c := one(t, "a", Message{Name: "case", Command: "ALL", Bits: 32, FullDuplex: true})
	if c.Conforms || len(c.Findings) != 1 ||
		!strings.Contains(c.Findings[0], "recommendation 6: connections should remain simplex") ||
		!strings.Contains(c.Findings[0], "recommends against the full-duplex change suggested at Urbana") {
		t.Fatal(c)
	}
	if c := one(t, "a", Message{Name: "case", Command: "ALL", Bits: 32}); !c.Conforms {
		t.Fatal(c)
	}
}

func TestResetExchanges(t *testing.T) {
	for _, tc := range []struct {
		reply   string
		proceed bool
		note    string
	}{
		{"RRP", true, "RRP acknowledges receipt of the RST"},
		{"rrp", true, "RRP acknowledges receipt of the RST"},
		{"RST", true, "may be returned if the second Host comes up after the first"},
		{"", false, "nothing was returned"},
		{"ECO", false, "neither a RST nor a RRP"},
	} {
		r, err := plan(Scenario{
			Alternative: "a",
			Messages:    []Message{{Name: "case", Command: "RST", Bits: 8}},
			Exchanges:   []Exchange{{Name: "reset", Sent: "RST", Reply: tc.reply}},
		})
		if err != nil {
			t.Fatal(err)
		}
		e := r.Exchanges[0]
		if e.MayProceed != tc.proceed || !strings.Contains(e.Note, tc.note) || e.Reply != tc.reply {
			t.Fatalf("reply %q: %+v", tc.reply, e)
		}
	}
}

func TestRejections(t *testing.T) {
	valid := func() Scenario {
		return Scenario{
			Alternative: "a",
			Messages:    []Message{{Name: "case", Command: "ECO", Bits: 8}},
			Exchanges:   []Exchange{{Name: "reset", Sent: "RST", Reply: "RRP"}},
		}
	}
	if _, err := plan(valid()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		why    string
		change func(*Scenario)
	}{
		{"no messages", func(s *Scenario) { s.Messages = nil }},
		{"empty message slice", func(s *Scenario) { s.Messages = []Message{} }},
		{"more than 20 messages", func(s *Scenario) { s.Messages = make([]Message, 21) }},
		{"blank name", func(s *Scenario) { s.Messages[0].Name = "" }},
		{"whitespace name", func(s *Scenario) { s.Messages[0].Name = " " }},
		{"untrimmed name", func(s *Scenario) { s.Messages[0].Name = " case" }},
		{"overlong name", func(s *Scenario) { s.Messages[0].Name = strings.Repeat("x", 101) }},
		{"duplicate name", func(s *Scenario) { s.Messages = append(s.Messages, s.Messages[0]) }},
		{"blank command", func(s *Scenario) { s.Messages[0].Command = " " }},
		{"overlong command", func(s *Scenario) { s.Messages[0].Command = strings.Repeat("x", 21) }},
		{"alternative c", func(s *Scenario) { s.Alternative = "c" }},
		{"alternative empty", func(s *Scenario) { s.Alternative = "" }},
		{"alternative uppercase", func(s *Scenario) { s.Alternative = "A" }},
		{"negative bits", func(s *Scenario) { s.Messages[0].Bits = -1 }},
		{"zero bits", func(s *Scenario) { s.Messages[0].Bits = 0 }},
		{"absurd bits", func(s *Scenario) { s.Messages[0].Bits = maxBits + 1 }},
		{"byte size 256", func(s *Scenario) { s.Messages[0].ByteSize = 256 }},
		{"byte size negative", func(s *Scenario) { s.Messages[0].ByteSize = -1 }},
		{"byte count too large", func(s *Scenario) { s.Messages[0].ByteCount = 65536 }},
		{"byte count negative", func(s *Scenario) { s.Messages[0].ByteCount = -1 }},
		{"byte size without count", func(s *Scenario) { s.Messages[0].ByteSize = 8 }},
		{"byte count without size", func(s *Scenario) { s.Messages[0].ByteCount = 20 }},
		{"more than 20 exchanges", func(s *Scenario) { s.Exchanges = make([]Exchange, 21) }},
		{"blank exchange name", func(s *Scenario) { s.Exchanges[0].Name = "" }},
		{"exchange not opened by RST", func(s *Scenario) { s.Exchanges[0].Sent = "RRP" }},
	} {
		s := valid()
		tc.change(&s)
		if _, err := plan(s); err == nil {
			t.Fatalf("accepted %s", tc.why)
		}
	}
	// 65535 bytes of 255 bits each is the largest statable message and is fine.
	if _, err := plan(Scenario{Alternative: "b", Messages: []Message{{Name: "case", Command: "DATA", Bits: maxBits, ByteCount: 65535, ByteSize: 255}}}); err != nil {
		t.Fatal(err)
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
	if err = json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Alternative != "a" || r.LimitBytes != 1000 || !r.Unresolved ||
		len(r.Checks) != 6 || len(r.Exchanges) != 2 ||
		r.Conforming != 2 || r.Flagged != 4 || r.SplitVerdicts != 1 {
		t.Fatalf("%+v", r)
	}
	for i, want := range []struct {
		conforms     bool
		findings     int
		controlBytes int
		flowBits     int
		verdictB     string
	}{
		{true, 0, 1, 0, "within"},             // ECO at 8 bits.
		{true, 0, 1, 0, "within"},             // ERP at 8 bits.
		{false, 2, 12, 0, "within"},           // ERR at 95 bits: wrong length, not a whole byte.
		{false, 1, 1, 0, "within"},            // Cease, discontinued.
		{false, 1, 0, 2048, "not applicable"}, // Data message declaring a data type.
		{false, 1, 480, 0, "over"},            // 480-byte batch asking for full duplex.
	} {
		c := r.Checks[i]
		if c.Conforms != want.conforms || len(c.Findings) != want.findings ||
			c.ControlBytes != want.controlBytes || c.FlowBits != want.flowBits ||
			c.Verdict("b") != want.verdictB || c.Verdict("a") == "over" {
			t.Fatalf("check %d: %+v", i, c)
		}
	}
	if !r.Exchanges[0].MayProceed || !r.Exchanges[1].MayProceed {
		t.Fatal(r.Exchanges)
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"RFC 102 was entirely superseded by RFC 107",
		"Messages the two alternatives disagree about: 1",
		"alternatives disagree",
		"recommendation 4: the Cease mechanism should be discontinued",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML missing %q", want)
		}
	}
	for _, bad := range []string{
		"null",
		string(data) + "{}",
		`{"unknown":1}`,
		strings.Repeat(" ", 65537),
		strings.Replace(string(data), `"alternative": "a"`, `"alternative": "c"`, 1),
		strings.Replace(string(data), `"bits": 95`, `"bits": -1`, 1),
	} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted %.40q", bad)
		}
	}
	raw, err := json.Marshal(Scenario{Alternative: "a", Messages: []Message{{Name: "<script>alert(1)</script>", Command: "ECO", Bits: 8}}})
	if err != nil {
		t.Fatal(err)
	}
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
