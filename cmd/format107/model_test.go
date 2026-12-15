package main

import (
	"strings"
	"testing"
)

// conformingMessage is the baseline every case starts from: eight bit bytes on
// an eight bit connection, three text bytes, every M field zero.
func conformingMessage() Message {
	return Message{Name: "case", ByteSize: 8, ByteCount: 3, TextBytes: 3}
}

// one lays out a single message on a connection with the given STR byte size
// and word size, and fails the test if plan() rejects the scenario outright.
func one(t *testing.T, str, word int, m Message) MessageReport {
	t.Helper()
	r, err := plan(Scenario{STRByteSize: str, WordBits: word, Messages: []Message{m}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r.Messages[0]
}

// violated reports whether any violation mentions substr.
func violated(got MessageReport, substr string) bool {
	for _, v := range got.Violations {
		if strings.Contains(v, substr) {
			return true
		}
	}
	return false
}

// RFC 107 states the text field starts 72 bits in. The lab adds the fixed
// field widths up instead of hardcoding that, so the sum must come to 72.
func TestTextOffsetIsComputedAndEquals72(t *testing.T) {
	fields, offset := layout()
	if offset != 72 {
		t.Fatalf("fixed fields add up to %d bits, want 72", offset)
	}
	if offset != statedTextOffset {
		t.Fatalf("computed offset %d does not match the RFC's stated %d", offset, statedTextOffset)
	}
	wantOffsets := []int64{0, 32, 40, 48, 64}
	wantWidths := []int64{32, 8, 8, 16, 8}
	if len(fields) != 5 {
		t.Fatalf("got %d fixed fields, want 5", len(fields))
	}
	for i, f := range fields {
		if f.Offset != wantOffsets[i] || f.Width != wantWidths[i] {
			t.Errorf("field %d (%s) = offset %d width %d, want offset %d width %d", i, f.Name, f.Offset, f.Width, wantOffsets[i], wantWidths[i])
		}
	}
	got := one(t, 8, 36, conformingMessage())
	if got.TextOffset != 72 || !got.TextOffsetIs72 {
		t.Fatalf("text offset = %d (is72=%v)", got.TextOffset, got.TextOffsetIs72)
	}
	if got.Fields[5].Name != "text" || got.Fields[5].Offset != 72 {
		t.Fatalf("text field = %+v", got.Fields[5])
	}
}

func TestByteSizeRangeAndSTRMatch(t *testing.T) {
	for _, tc := range []struct {
		name        string
		str, size   int
		inRange     bool
		matchesSTR  bool
		wantConform bool
	}{
		{"S=1 is the smallest legal byte size", 1, 1, true, true, true},
		{"S=255 is the largest legal byte size", 255, 255, true, true, true},
		{"S=0 is below the range", 8, 0, false, false, false},
		{"S=256 will not fit the 8 bit field", 8, 256, false, false, false},
		{"S mismatches the STR that created the connection", 8, 16, true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := conformingMessage()
			m.ByteSize = tc.size
			got := one(t, tc.str, 36, m)
			if got.SizeInRange != tc.inRange || got.SizeMatchesSTR != tc.matchesSTR || got.Conforming != tc.wantConform {
				t.Fatalf("in_range=%v matches_str=%v conforming=%v; want %v/%v/%v (violations %v)",
					got.SizeInRange, got.SizeMatchesSTR, got.Conforming, tc.inRange, tc.matchesSTR, tc.wantConform, got.Violations)
			}
			if !tc.inRange && !violated(got, "outside RFC 107's 1 <= S <= 255") {
				t.Errorf("out-of-range S not flagged: %v", got.Violations)
			}
			if !tc.matchesSTR && !violated(got, "does not match the") {
				t.Errorf("STR mismatch not flagged: %v", got.Violations)
			}
		})
	}
}

// RFC 107: "A zero value in the C field serves no purpose, but is explicitly
// permitted." It is legal, means nothing, and still consumes allocation.
func TestZeroByteCountIsLegalAndMeaningless(t *testing.T) {
	m := conformingMessage()
	m.ByteCount, m.TextBytes = 0, 0
	got := one(t, 8, 36, m)
	if !got.Conforming {
		t.Fatalf("C=0 must be accepted, violations: %v", got.Violations)
	}
	if got.FlowControlBits != 0 || got.TextBits != 0 {
		t.Fatalf("flow control bits = %d, text bits = %d; want 0 and 0", got.FlowControlBits, got.TextBits)
	}
	// Only the fixed fields remain, so the message is 72 bits long.
	if got.TotalBits != 72 {
		t.Fatalf("total bits = %d, want 72", got.TotalBits)
	}
}

func TestByteCountUpperBound(t *testing.T) {
	m := conformingMessage()
	m.ByteCount, m.TextBytes = 65535, 65535
	got := one(t, 8, 36, m)
	if !got.Conforming {
		t.Fatalf("C=65535 must be accepted, violations: %v", got.Violations)
	}
	if got.FlowControlBits != 65535*8 {
		t.Fatalf("flow control bits = %d, want %d", got.FlowControlBits, 65535*8)
	}
	m.ByteCount, m.TextBytes = 65536, 65536
	if _, err := plan(Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{m}}); err == nil {
		t.Fatal("C=65536 must be rejected: C is a 16 bit field")
	}
}

// RFC 107 section V: the text length is the product of S and C. The leader and
// the other fixed-format fields are not counted for flow control.
func TestFlowControlBitsAreCTimesS(t *testing.T) {
	m := Message{Name: "1000 bytes of 36 bits", ByteSize: 36, ByteCount: 1000, TextBytes: 1000}
	got := one(t, 36, 36, m)
	// 1000 x 36 = 36000 bits of text; the message itself is 72 bits longer.
	if got.FlowControlBits != 36000 {
		t.Fatalf("flow control bits = %d, want 36000", got.FlowControlBits)
	}
	if got.TotalBits != 36072 {
		t.Fatalf("total bits = %d, want 36072", got.TotalBits)
	}
	if !got.Conforming {
		t.Fatalf("violations: %v", got.Violations)
	}
}

func TestM3BitsToWordBoundary(t *testing.T) {
	for _, tc := range []struct {
		name        string
		word, size  int
		count       int
		m3          int
		wantNeeded  int64
		wantAligned bool
	}{
		// 72 + 8x8 = 136 bits; 136 mod 36 = 28, so 8 more bits reach 144.
		{"eight bytes on a 36 bit word need 8 bits", 36, 8, 8, 0, 8, false},
		{"supplying those 8 bits aligns the message", 36, 8, 8, 8, 8, true},
		// 72 + 0 = 72 bits, already two 36 bit words: zero bits, not a word.
		{"an empty message is already aligned", 36, 8, 0, 0, 0, true},
		// 72 + 8x8 = 136 bits, a whole number of 8 bit words already.
		{"an 8 bit word needs nothing from a byte-aligned message", 8, 8, 8, 0, 0, true},
		// 72 + 3x8 = 96 bits; 96 mod 36 = 24, so 12 more bits reach 108.
		{"three bytes on a 36 bit word need 12 bits", 36, 8, 3, 0, 12, false},
		// 72 + 1x1 = 73 bits; 73 mod 36 = 1, so 35 more bits reach 108.
		{"one one-bit byte on a 36 bit word needs 35 bits", 36, 1, 1, 0, 35, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Message{Name: "case", ByteSize: tc.size, ByteCount: tc.count, TextBytes: tc.count, M3Bits: tc.m3}
			got := one(t, tc.size, tc.word, m)
			if got.M3Needed != tc.wantNeeded {
				t.Errorf("m3 bits needed = %d, want %d", got.M3Needed, tc.wantNeeded)
			}
			if got.WordAligned != tc.wantAligned {
				t.Errorf("word aligned = %v, want %v", got.WordAligned, tc.wantAligned)
			}
			if got.M3Needed >= int64(tc.word) {
				t.Errorf("m3 bits needed = %d, never a whole %d bit word", got.M3Needed, tc.word)
			}
			// M3 is optional padding, so its absence is not a violation.
			if !got.Conforming {
				t.Errorf("alignment must not affect conformance: %v", got.Violations)
			}
		})
	}
}

func TestMustBeZeroFieldsAndTextCount(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Message)
		want   string
	}{
		{"M1 must contain zero", func(m *Message) { m.M1 = 1 }, "M1 is 1; it must contain zero"},
		{"M2 must contain zero", func(m *Message) { m.M2 = 255 }, "M2 is 255; it must contain zero"},
		{"M3 bits must all be zero", func(m *Message) { m.M3Bits, m.M3Value = 4, 3 }, "M3 is 3; its bits must all be zero"},
		{"text shorter than C claims", func(m *Message) { m.TextBytes = 2 }, "2 text bytes were supplied but C says 3"},
		{"text longer than C claims", func(m *Message) { m.TextBytes = 4 }, "4 text bytes were supplied but C says 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := conformingMessage()
			tc.mutate(&m)
			got := one(t, 8, 36, m)
			if got.Conforming {
				t.Fatal("expected a violation, got a conforming message")
			}
			if !violated(got, tc.want) {
				t.Fatalf("violations = %v, want one containing %q", got.Violations, tc.want)
			}
		})
	}
}

// A message that breaks the format is reported, not an error, so the committed
// sample can show a rejection while the generator exits zero.
func TestViolationsAreNotPlanErrors(t *testing.T) {
	bad := conformingMessage()
	bad.Name, bad.ByteSize, bad.M1, bad.TextBytes = "bad", 99, 7, 0
	good := conformingMessage()
	good.Name = "good"
	r, err := plan(Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{bad, good}})
	if err != nil {
		t.Fatalf("a non-conforming message must not be a plan error: %v", err)
	}
	if len(r.Messages[0].Violations) != 3 {
		t.Fatalf("violations = %v, want 3", r.Messages[0].Violations)
	}
	if r.Conforming != 1 {
		t.Fatalf("conforming messages = %d, want 1", r.Conforming)
	}
	// 3 x 99 for the rejected message plus 3 x 8 for the good one.
	if r.TotalFlowControlBits != 297+24 {
		t.Fatalf("total flow control bits = %d, want %d", r.TotalFlowControlBits, 297+24)
	}
	if r.TextOffsetComputed != 72 || !r.TextOffsetAsStated {
		t.Fatalf("report text offset = %d (matches=%v)", r.TextOffsetComputed, r.TextOffsetAsStated)
	}
}

func TestPlanRejections(t *testing.T) {
	m := conformingMessage()
	many := make([]Message, 21)
	for i := range many {
		many[i] = m
	}
	for _, tc := range []struct {
		name string
		in   Scenario
		want string
	}{
		{"no messages", Scenario{STRByteSize: 8, WordBits: 36}, "at least one message"},
		{"more than twenty messages", Scenario{STRByteSize: 8, WordBits: 36, Messages: many}, "at most 20 messages"},
		{"blank message name", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{ByteSize: 8}}}, "needs a name"},
		{"whitespace message name", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "  ", ByteSize: 8}}}, "needs a name"},
		{"STR byte size zero", Scenario{STRByteSize: 0, WordBits: 36, Messages: []Message{m}}, "outside RFC 107's 1..255"},
		{"STR byte size 256", Scenario{STRByteSize: 256, WordBits: 36, Messages: []Message{m}}, "outside RFC 107's 1..255"},
		{"word size zero", Scenario{STRByteSize: 8, WordBits: 0, Messages: []Message{m}}, "word size 0 is outside"},
		{"word size above the bound", Scenario{STRByteSize: 8, WordBits: 257, Messages: []Message{m}}, "word size 257 is outside"},
		{"byte count above 65535", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "c", ByteSize: 8, ByteCount: 65536}}}, "16 bit field"},
		{"negative byte count", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "c", ByteSize: 8, ByteCount: -1}}}, "outside 0..65535"},
		{"negative supplied text bytes", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "c", ByteSize: 8, TextBytes: -1}}}, "is negative"},
		{"negative M3 width", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "c", ByteSize: 8, M3Bits: -1}}}, "is negative"},
		{"byte size too large to represent", Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{{Name: "c", ByteSize: 1 << 20}}}, "too large to represent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := plan(tc.in)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want one containing %q", err, tc.want)
			}
		})
	}
	// Exactly twenty messages is the limit, not one past it.
	if _, err := plan(Scenario{STRByteSize: 8, WordBits: 36, Messages: many[:20]}); err != nil {
		t.Fatalf("20 messages must be accepted: %v", err)
	}
}

func TestHTMLEscapesNames(t *testing.T) {
	m := conformingMessage()
	m.Name = `<script>alert(1)</script>`
	r, err := plan(Scenario{STRByteSize: 8, WordBits: 36, Messages: []Message{m}})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := page.Execute(&out, r); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>alert") {
		t.Fatal("message name was not escaped")
	}
}
