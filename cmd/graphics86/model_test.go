package main

import (
	"strings"
	"testing"
)

// decodeHex is the path plan() takes, without the surrounding scenario checks.
func decodeHex(t *testing.T, hex string) Result {
	t.Helper()
	b, err := octets(hex)
	if err != nil {
		t.Fatalf("octets(%q): %v", hex, err)
	}
	return decode(Stream{Name: "t"}, b)
}

func TestErase(t *testing.T) {
	// A single zero-valued opcode with no arguments.
	got := decodeHex(t, "00")
	if got.Error != "" {
		t.Fatalf("unexpected error: %s", got.Error)
	}
	if got.Erases != 1 || got.Replaces != 0 || got.Items != 0 {
		t.Fatalf("erases=%d replaces=%d items=%d", got.Erases, got.Replaces, got.Items)
	}
	if got.Commands[0].Op != "erase" {
		t.Fatalf("op = %q", got.Commands[0].Op)
	}
}

func TestReplaceChiefListWithEveryItemType(t *testing.T) {
	// Replace, list 0 (chief), 5 subarguments: one of each type.
	//   01 0000 05
	//   00 4000 8000      move to x=0x4000 y=0x8000
	//   01 c000 2000      vector
	//   02                point
	//   03 02 4869        two characters, "Hi"
	//   04 0007 0010 0020 execute list 7 at origin
	got := decodeHex(t, "01 0000 05 00 4000 8000 01 c000 2000 02 03 02 4869 04 0007 0010 0020")
	if got.Error != "" {
		t.Fatalf("unexpected error: %s", got.Error)
	}
	if got.Replaces != 1 || got.Items != 5 || got.Calls != 1 || got.Chars != 2 {
		t.Fatalf("replaces=%d items=%d calls=%d chars=%d", got.Replaces, got.Items, got.Calls, got.Chars)
	}
	cmd := got.Commands[0]
	if !cmd.Chief {
		t.Error("list name zero must be reported as the chief list")
	}
	wantKinds := []string{"move", "vector", "point", "characters", "execute"}
	for i, want := range wantKinds {
		if cmd.Items[i].Kind != want {
			t.Errorf("item %d kind = %q, want %q", i, cmd.Items[i].Kind, want)
		}
	}
	if cmd.Items[0].X != 0x4000 || cmd.Items[0].Y != 0x8000 {
		t.Errorf("move = %d,%d", cmd.Items[0].X, cmd.Items[0].Y)
	}
	// RFC 86: positions are unsigned 16 bit fractions of the screen.
	if cmd.Items[0].XFraction != 0.25 || cmd.Items[0].YFraction != 0.5 {
		t.Errorf("fractions = %v,%v want 0.25,0.5", cmd.Items[0].XFraction, cmd.Items[0].YFraction)
	}
	if cmd.Items[3].Text != "Hi" || cmd.Items[3].Count != 2 {
		t.Errorf("characters = %q count %d", cmd.Items[3].Text, cmd.Items[3].Count)
	}
	if cmd.Items[4].List != 7 {
		t.Errorf("execute list = %d, want 7", cmd.Items[4].List)
	}
}

func TestNonChiefListIsNotMarkedChief(t *testing.T) {
	got := decodeHex(t, "01 0009 01 02")
	if got.Commands[0].Chief {
		t.Error("list 9 must not be reported as the chief list")
	}
	if got.Commands[0].List != 9 {
		t.Errorf("list = %d", got.Commands[0].List)
	}
}

func TestRejections(t *testing.T) {
	cases := []struct {
		name, hex, wantSub string
		truncated          bool
	}{
		{"unknown opcode", "07", "is not Erase (0) or Replace (1)", false},
		{"unknown subargument type", "01 0000 01 09", "not one of the five RFC 86 item types", false},
		{"truncated list name", "01 00", "2 more bytes needed", true},
		{"truncated count", "01 0000", "1 more byte needed", true},
		{"truncated coordinates", "01 0000 01 00 4000", "2 more bytes needed", true},
		{"truncated character run", "01 0000 01 03 04 4869", "1 more byte needed", true},
		{"control character in text", "01 0000 01 03 01 09", "excludes form control characters", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := decodeHex(t, c.hex)
			if got.Error == "" {
				t.Fatalf("expected rejection, got clean decode")
			}
			if !strings.Contains(got.Error, c.wantSub) {
				t.Errorf("error = %q, want it to mention %q", got.Error, c.wantSub)
			}
			if got.Truncated != c.truncated {
				t.Errorf("truncated = %v, want %v", got.Truncated, c.truncated)
			}
		})
	}
}

// A declared count larger than the subarguments present must be caught, not
// silently treated as a short list.
func TestCountLongerThanStreamIsTruncated(t *testing.T) {
	got := decodeHex(t, "01 0000 03 02")
	if got.Error == "" || !got.Truncated {
		t.Fatalf("error=%q truncated=%v", got.Error, got.Truncated)
	}
}

// Decoding must continue across several commands in one stream.
func TestMultipleCommands(t *testing.T) {
	got := decodeHex(t, "00 01 0000 01 02 00")
	if got.Error != "" {
		t.Fatalf("unexpected error: %s", got.Error)
	}
	if got.Erases != 2 || got.Replaces != 1 {
		t.Fatalf("erases=%d replaces=%d", got.Erases, got.Replaces)
	}
	// erase(1) + replace opcode(1) + list name(2) + count(1) + point item(1) = 6
	if got.Commands[2].Offset != 6 {
		t.Errorf("third command offset = %d, want 6", got.Commands[2].Offset)
	}
}

func TestOctetsRejectsBadHex(t *testing.T) {
	if _, err := octets("0"); err == nil {
		t.Error("odd digit count must be rejected")
	}
	if _, err := octets("0z"); err == nil {
		t.Error("non-hex digit must be rejected")
	}
	if b, err := octets("00 01\t02"); err != nil || len(b) != 3 {
		t.Errorf("whitespace must be ignored: %v %v", b, err)
	}
}

func TestPlanRejectsBadScenarios(t *testing.T) {
	cases := []struct {
		name string
		s    Scenario
	}{
		{"no streams", Scenario{Streams: []Stream{}}},
		{"blank name", Scenario{Streams: []Stream{{Name: " ", Hex: "00"}}}},
		{"empty stream", Scenario{Streams: []Stream{{Name: "a", Hex: ""}}}},
		{"bad hex", Scenario{Streams: []Stream{{Name: "a", Hex: "zz"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := plan(c.s); err == nil {
				t.Error("expected an error")
			}
		})
	}
	many := Scenario{}
	for i := 0; i < 21; i++ {
		many.Streams = append(many.Streams, Stream{Name: "s", Hex: "00"})
	}
	if _, err := plan(many); err == nil {
		t.Error("more than 20 streams must be rejected")
	}
}

// A rejected stream is a result, not a plan() error: the report shows the fault.
func TestPlanReportsRejectionsAsResults(t *testing.T) {
	r, err := plan(Scenario{Streams: []Stream{{Name: "bad opcode", Hex: "07"}}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if r.Results[0].Error == "" {
		t.Error("the stream's fault must be reported in the result")
	}
}
