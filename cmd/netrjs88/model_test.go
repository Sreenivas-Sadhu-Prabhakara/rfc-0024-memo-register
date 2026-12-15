package main

import (
	"strings"
	"testing"
)

func minimums() map[string]int {
	return map[string]int{"operator_input": 130, "operator_output": 130, "card_reader": 900, "printer": 900, "punch": 900}
}

func one(s Session) Scenario { return Scenario{Sessions: []Session{s}} }

func only(t *testing.T, s Scenario) Result {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(r.Results))
	}
	return r.Results[0]
}

// ones is n block lengths of one byte each.
func ones(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = 1
	}
	return out
}

// blocks of the given lengths, all on one channel.
func blocks(channel string, lengths ...int) []Block {
	out := make([]Block, len(lengths))
	for i, n := range lengths {
		out[i] = Block{Channel: channel, Bytes: n}
	}
	return out
}

func TestSocketTableFromNonZeroBase(t *testing.T) {
	r := only(t, one(Session{Name: "table", User: 12, BaseAEN: 32, MarkingBits: 8, Buffers: minimums()}))
	want := []ChannelRow{
		{Channel: "operator_input", Socket: "(12,32)", AEN: 32, Offset: "A", Limit: 130},
		{Channel: "operator_output", Socket: "(12,33)", AEN: 33, Offset: "A+1", Limit: 130},
		{Channel: "card_reader", Socket: "(12,34)", AEN: 34, Offset: "A+2", Limit: 900},
		{Channel: "printer", Socket: "(12,35)", AEN: 35, Offset: "A+3", Limit: 900},
		{Channel: "punch", Socket: "(12,37)", AEN: 37, Offset: "A+5", Limit: 900},
	}
	if len(r.Channels) != len(want) {
		t.Fatalf("want %d channels, got %d", len(want), len(r.Channels))
	}
	for i, w := range want {
		got := r.Channels[i]
		if got.Channel != w.Channel || got.Socket != w.Socket || got.AEN != w.AEN || got.Offset != w.Offset || got.Limit != w.Limit || got.MinBuffer != w.Limit {
			t.Fatalf("channel %d: want %+v, got %+v", i, w, got)
		}
	}
	if r.AllocatedAENs != "32..37" {
		t.Fatalf("want allocated 32..37, got %q", r.AllocatedAENs)
	}
}

func TestAENPlus4IsAllocatedButUnassigned(t *testing.T) {
	r := only(t, one(Session{Name: "gap", User: 12, BaseAEN: 32, MarkingBits: 8, Buffers: minimums()}))
	if r.UnassignedAEN != 36 {
		t.Fatalf("want unassigned aen 36, got %d", r.UnassignedAEN)
	}
	if !strings.Contains(r.UnassignedNote, "no channel") {
		t.Fatalf("note should say no channel is assigned, got %q", r.UnassignedNote)
	}
	for _, c := range r.Channels {
		if c.AEN == 36 {
			t.Fatalf("A+4 must not be assigned to %s", c.Channel)
		}
	}
}

func TestBlockLimitsArePerChannelClass(t *testing.T) {
	for _, tc := range []struct {
		name      string
		blocks    []Block
		oversized []Oversized
	}{
		{"900 fits a reader", blocks("card_reader", 900), nil},
		{"901 overruns a reader", blocks("card_reader", 901), []Oversized{{Block: 1, Channel: "card_reader", Bytes: 901, Limit: 900}}},
		{"130 fits an operator channel", blocks("operator_input", 130), nil},
		{"131 overruns an operator channel", blocks("operator_input", 131), []Oversized{{Block: 1, Channel: "operator_input", Bytes: 131, Limit: 130}}},
		{"900 overruns an operator channel", blocks("operator_output", 900), []Oversized{{Block: 1, Channel: "operator_output", Bytes: 900, Limit: 130}}},
		{"900 fits printer and punch", append(blocks("printer", 900), blocks("punch", 900)...), nil},
		{"second block is named", blocks("card_reader", 900, 1200), []Oversized{{Block: 2, Channel: "card_reader", Bytes: 1200, Limit: 900}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := only(t, one(Session{Name: tc.name, User: 1, BaseAEN: 8, MarkingBits: 8, Buffers: minimums(), Blocks: tc.blocks}))
			if len(r.Oversized) != len(tc.oversized) {
				t.Fatalf("want %d oversized, got %+v", len(tc.oversized), r.Oversized)
			}
			for i, w := range tc.oversized {
				if r.Oversized[i] != w {
					t.Fatalf("oversized %d: want %+v, got %+v", i, w, r.Oversized[i])
				}
			}
			if r.Clean != (len(tc.oversized) == 0) {
				t.Fatalf("clean=%v with %d findings", r.Clean, len(r.Oversized))
			}
		})
	}
}

func TestPerChannelTotals(t *testing.T) {
	s := Session{Name: "totals", User: 1, BaseAEN: 0, MarkingBits: 8, Buffers: minimums(), Blocks: []Block{
		{"card_reader", 900}, {"card_reader", 100}, {"printer", 901}, {"operator_input", 10},
	}}
	r := only(t, one(s))
	if r.Blocks != 4 || r.TotalBytes != 1911 {
		t.Fatalf("want 4 blocks / 1911 bytes, got %d / %d", r.Blocks, r.TotalBytes)
	}
	byName := map[string]ChannelRow{}
	for _, c := range r.Channels {
		byName[c.Channel] = c
	}
	if c := byName["card_reader"]; c.Blocks != 2 || c.TotalBytes != 1000 || c.Oversized != 0 {
		t.Fatalf("card_reader: %+v", c)
	}
	if c := byName["printer"]; c.Blocks != 1 || c.TotalBytes != 901 || c.Oversized != 1 {
		t.Fatalf("printer: %+v", c)
	}
	if c := byName["punch"]; c.Blocks != 0 || c.TotalBytes != 0 {
		t.Fatalf("punch: %+v", c)
	}
}

func TestMarkingAlignment(t *testing.T) {
	for _, tc := range []struct {
		bits    int
		aligned bool
	}{{0, true}, {8, true}, {16, true}, {32, true}, {12, false}, {1, false}, {7, false}} {
		r := only(t, one(Session{Name: "marking", User: 1, BaseAEN: 1, MarkingBits: tc.bits, Buffers: minimums()}))
		if r.MarkingAligned != tc.aligned {
			t.Fatalf("marking %d: want aligned=%v", tc.bits, tc.aligned)
		}
		if want := "NOT a multiple"; strings.Contains(r.MarkingText(), want) == tc.aligned {
			t.Fatalf("marking %d: text %q", tc.bits, r.MarkingText())
		}
	}
}

func TestAllocationOneByteBelowMinimumIsFlagged(t *testing.T) {
	for _, tc := range []struct {
		channel string
		bytes   int
		ok      bool
	}{
		{"operator_input", 130, true}, {"operator_input", 129, false},
		{"operator_output", 130, true}, {"operator_output", 129, false},
		{"card_reader", 900, true}, {"card_reader", 899, false},
		{"printer", 900, true}, {"printer", 899, false},
		{"punch", 900, true}, {"punch", 899, false},
	} {
		buffers := minimums()
		buffers[tc.channel] = tc.bytes
		r := only(t, one(Session{Name: "alloc", User: 1, BaseAEN: 1, MarkingBits: 8, Buffers: buffers}))
		var got ChannelRow
		for _, c := range r.Channels {
			if c.Channel == tc.channel {
				got = c
			}
		}
		if got.Declared != tc.bytes || got.BufferOK != tc.ok {
			t.Fatalf("%s=%d: %+v", tc.channel, tc.bytes, got)
		}
		if tc.ok {
			if len(r.UnderAllocated) != 0 || !r.Clean {
				t.Fatalf("%s=%d should be clean, got %v", tc.channel, tc.bytes, r.UnderAllocated)
			}
		} else if len(r.UnderAllocated) != 1 || r.UnderAllocated[0] != tc.channel || r.Clean {
			t.Fatalf("%s=%d: want one finding, got %v", tc.channel, tc.bytes, r.UnderAllocated)
		}
	}
	// An omitted allocation is zero, which is below every minimum.
	r := only(t, one(Session{Name: "none", User: 1, BaseAEN: 1, MarkingBits: 8}))
	if len(r.UnderAllocated) != 5 {
		t.Fatalf("want all five under-allocated, got %v", r.UnderAllocated)
	}
}

func TestRejections(t *testing.T) {
	many := func(n int) []Session {
		out := make([]Session, n)
		for i := range out {
			out[i] = Session{Name: "s", User: 1, BaseAEN: 1, Buffers: minimums()}
		}
		return out
	}
	for _, tc := range []struct {
		name string
		in   Scenario
		want string
	}{
		{"no sessions", Scenario{}, "1..20 sessions"},
		{"empty session list", Scenario{Sessions: []Session{}}, "1..20 sessions"},
		{"too many sessions", Scenario{Sessions: many(21)}, "1..20 sessions"},
		{"blank name", one(Session{Name: "", BaseAEN: 1}), "must not be blank"},
		{"whitespace name", one(Session{Name: "   ", BaseAEN: 1}), "must not be blank"},
		{"unknown block channel", one(Session{Name: "s", Blocks: blocks("tape_drive", 10)}), "unknown channel \"tape_drive\""},
		{"unknown buffer channel", one(Session{Name: "s", Buffers: map[string]int{"plotter": 900}}), "unknown channel \"plotter\""},
		{"zero length block", one(Session{Name: "s", Blocks: blocks("printer", 0)}), "at least 1 byte"},
		{"negative length block", one(Session{Name: "s", Blocks: blocks("printer", -4)}), "at least 1 byte"},
		{"negative marking", one(Session{Name: "s", MarkingBits: -8}), "marking must not be negative"},
		{"aen overflow", one(Session{Name: "s", BaseAEN: 251}), "8-bit aen field"},
		{"aen far overflow", one(Session{Name: "s", BaseAEN: 1000}), "8-bit aen field"},
		{"negative aen", one(Session{Name: "s", BaseAEN: -1}), "8-bit aen field"},
		{"too many blocks", one(Session{Name: "s", Blocks: blocks("printer", make([]int, 501)...)}), "at most 500 blocks"},
		{"too many blocks across sessions", Scenario{Sessions: []Session{
			{Name: "a", Blocks: blocks("printer", ones(300)...)},
			{Name: "b", Blocks: blocks("printer", ones(300)...)},
		}}, "at most 500 blocks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := plan(tc.in)
			if err == nil {
				t.Fatalf("want rejection, got %+v", r)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %q", tc.want, err.Error())
			}
			if len(r.Results) != 0 {
				t.Fatalf("rejection must return an empty report, got %+v", r)
			}
		})
	}
	// The five valid channel names are listed when one is unknown.
	_, err := plan(one(Session{Name: "s", Blocks: blocks("tape_drive", 10)}))
	for _, c := range channels {
		if !strings.Contains(err.Error(), c.Channel) {
			t.Fatalf("error should list %s, got %q", c.Channel, err.Error())
		}
	}
}

func TestAccepted(t *testing.T) {
	// A+5 landing exactly on the last aen is accepted; 500 blocks exactly is accepted.
	r := only(t, one(Session{Name: "edge", User: 3, BaseAEN: 250, MarkingBits: 8, Buffers: minimums(), Blocks: blocks("printer", ones(500)...)}))
	if r.Channels[4].AEN != 255 || r.UnassignedAEN != 254 || r.Blocks != 500 {
		t.Fatalf("edge case: punch aen %d, unassigned %d, blocks %d", r.Channels[4].AEN, r.UnassignedAEN, r.Blocks)
	}
	if len(r.Oversized) != 0 || !r.Clean {
		t.Fatalf("500 one-byte printer blocks should be clean, got %+v", r.Oversized)
	}
}

func TestSampleSessions(t *testing.T) {
	report, err := plan(Scenario{Sessions: []Session{
		{Name: "clean", User: 12, BaseAEN: 32, MarkingBits: 8, Buffers: minimums(), Blocks: blocks("card_reader", 900)},
		{Name: "findings", User: 7, BaseAEN: 64, MarkingBits: 12, Buffers: map[string]int{"operator_input": 130, "operator_output": 129, "card_reader": 900, "printer": 900, "punch": 900}, Blocks: blocks("operator_output", 900)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Results[0].Clean {
		t.Fatalf("first session should be clean: %+v", report.Results[0])
	}
	second := report.Results[1]
	if second.Clean || len(second.Oversized) != 1 || len(second.UnderAllocated) != 1 || second.MarkingAligned {
		t.Fatalf("second session should carry three findings: %+v", second)
	}
}
