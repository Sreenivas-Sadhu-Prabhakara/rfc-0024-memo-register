package main

import (
	"fmt"
	"strings"
	"testing"
)

const none = -1 // sentinel: the reading leaves no unassigned link at all

func rg(name string, start, end int) Range {
	return Range{Name: name, Start: start, End: end}
}

func rd(name string, ranges ...string) Reading {
	return Reading{Name: name, Ranges: ranges}
}

type expect struct {
	highest   int
	assigned  int
	freeLinks int
	free      string
}

func check(t *testing.T, label string, got Result, w expect) {
	t.Helper()
	if w.highest == none {
		if got.Highest != nil {
			t.Errorf("%s: want no highest unassigned link, got %d", label, *got.Highest)
		}
		if got.HighestText() != "none; every link is assigned" {
			t.Errorf("%s: highest text %q", label, got.HighestText())
		}
	} else if got.Highest == nil {
		t.Errorf("%s: want highest %d, got none", label, w.highest)
	} else if *got.Highest != w.highest {
		t.Errorf("%s: want highest %d, got %d", label, w.highest, *got.Highest)
	}
	if got.Assigned != w.assigned {
		t.Errorf("%s: want %d assigned links, got %d", label, w.assigned, got.Assigned)
	}
	if got.FreeLinks != w.freeLinks {
		t.Errorf("%s: want %d free links, got %d", label, w.freeLinks, got.FreeLinks)
	}
	if got.FreeText() != w.free {
		t.Errorf("%s: want free ranges %q, got %q", label, w.free, got.FreeText())
	}
}

// The sample's shape: one reading overlooks the block 192-223, the other counts it.
func rfc104Scenario() Scenario {
	return Scenario{
		Space: Space{0, 255},
		Ranges: []Range{
			rg("hosts", 0, 63),
			rg("experiments", 64, 95),
			rg("block192", 192, 223),
			rg("top", 224, 255),
		},
		Readings: []Reading{
			rd("first calculation", "hosts", "experiments", "top"),
			rd("corrected", "hosts", "experiments", "block192", "top"),
		},
	}
}

func TestPlan(t *testing.T) {
	cases := []struct {
		name     string
		scenario Scenario
		readings []expect
		all      expect
		diffs    []int // none = not comparable
	}{
		{
			name:     "223 versus 191: one overlooked 32-link block",
			scenario: rfc104Scenario(),
			readings: []expect{
				{highest: 223, assigned: 128, freeLinks: 128, free: "96-223"},
				{highest: 191, assigned: 160, freeLinks: 96, free: "96-191"},
			},
			all:   expect{highest: 191, assigned: 160, freeLinks: 96, free: "96-191"},
			diffs: []int{32},
		},
		{
			name: "overlapping ranges are counted once, not twice",
			scenario: Scenario{
				Space:    Space{0, 9},
				Ranges:   []Range{rg("a", 0, 4), rg("b", 2, 6)},
				Readings: []Reading{rd("both", "a", "b")},
			},
			readings: []expect{{highest: 9, assigned: 7, freeLinks: 3, free: "7-9"}},
			all:      expect{highest: 9, assigned: 7, freeLinks: 3, free: "7-9"},
		},
		{
			name: "adjacent ranges merge and can leave no free link",
			scenario: Scenario{
				Space:    Space{0, 9},
				Ranges:   []Range{rg("low", 0, 4), rg("high", 5, 9)},
				Readings: []Reading{rd("low only", "low"), rd("both", "low", "high")},
			},
			readings: []expect{
				{highest: 9, assigned: 5, freeLinks: 5, free: "5-9"},
				{highest: none, assigned: 10, freeLinks: 0, free: "none"},
			},
			all:   expect{highest: none, assigned: 10, freeLinks: 0, free: "none"},
			diffs: []int{none},
		},
		{
			name: "one range covering the whole space leaves no free link",
			scenario: Scenario{
				Space:    Space{0, 7},
				Ranges:   []Range{rg("everything", 0, 7)},
				Readings: []Reading{rd("all of it", "everything")},
			},
			readings: []expect{{highest: none, assigned: 8, freeLinks: 0, free: "none"}},
			all:      expect{highest: none, assigned: 8, freeLinks: 0, free: "none"},
		},
		{
			name: "top of the space free versus assigned by a single-link range",
			scenario: Scenario{
				Space:    Space{0, 15},
				Ranges:   []Range{rg("low", 0, 3), rg("top link", 15, 15)},
				Readings: []Reading{rd("top free", "low"), rd("top assigned", "low", "top link")},
			},
			readings: []expect{
				{highest: 15, assigned: 4, freeLinks: 12, free: "4-15"},
				{highest: 14, assigned: 5, freeLinks: 11, free: "4-14"},
			},
			all:   expect{highest: 14, assigned: 5, freeLinks: 11, free: "4-14"},
			diffs: []int{1},
		},
		{
			name: "a reading counting nothing leaves the whole space free",
			scenario: Scenario{
				Space:    Space{8, 20},
				Ranges:   []Range{rg("unused", 10, 12)},
				Readings: []Reading{rd("counted nothing")},
			},
			readings: []expect{{highest: 20, assigned: 0, freeLinks: 13, free: "8-20"}},
			all:      expect{highest: 20, assigned: 3, freeLinks: 10, free: "8-9, 13-20"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report, err := plan(c.scenario)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Readings) != len(c.readings) {
				t.Fatalf("want %d readings, got %d", len(c.readings), len(report.Readings))
			}
			for i, w := range c.readings {
				check(t, fmt.Sprintf("reading %d", i+1), report.Readings[i], w)
			}
			check(t, "all ranges", report.AllRanges, c.all)
			if len(report.Differences) != len(c.diffs) {
				t.Fatalf("want %d differences, got %d", len(c.diffs), len(report.Differences))
			}
			for i, w := range c.diffs {
				d := report.Differences[i]
				if w == none {
					if d.Links != nil {
						t.Errorf("difference %d: want not comparable, got %d", i+1, *d.Links)
					}
					continue
				}
				if d.Links == nil {
					t.Errorf("difference %d: want %d links, got not comparable", i+1, w)
				} else if *d.Links != w {
					t.Errorf("difference %d: want %d links, got %d", i+1, w, *d.Links)
				}
			}
		})
	}
}

// The published correction is 223 - 191 = 32, exactly the size of the block the
// second reading adds. RFC 104 gives no reason for the original miscalculation.
func TestCorrectionIsExactlyTheOverlookedBlock(t *testing.T) {
	report, err := plan(rfc104Scenario())
	if err != nil {
		t.Fatal(err)
	}
	first, corrected := report.Readings[0], report.Readings[1]
	if *first.Highest != 223 || *corrected.Highest != 191 {
		t.Fatalf("want 223 then 191, got %d then %d", *first.Highest, *corrected.Highest)
	}
	if *first.Highest-*corrected.Highest != 32 {
		t.Fatalf("want a 32-link correction, got %d", *first.Highest-*corrected.Highest)
	}
	if *report.Differences[0].Links != 32 {
		t.Fatalf("reported difference %d", *report.Differences[0].Links)
	}
	if corrected.Assigned-first.Assigned != 32 {
		t.Fatalf("the added block should assign exactly 32 more links, got %d", corrected.Assigned-first.Assigned)
	}
}

func TestPlanRejects(t *testing.T) {
	many := func(n int) []Range {
		out := make([]Range, n)
		for i := range out {
			out[i] = rg(fmt.Sprintf("r%d", i), i, i)
		}
		return out
	}
	reads := func(n int) []Reading {
		out := make([]Reading, n)
		for i := range out {
			out[i] = rd(fmt.Sprintf("read %d", i), "r0")
		}
		return out
	}
	one := []Range{rg("r0", 0, 0)}
	cases := []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{
			name:     "first number above last",
			scenario: Scenario{Space: Space{10, 9}, Ranges: one, Readings: reads(1)},
			want:     "is empty",
		},
		{
			name:     "negative first number",
			scenario: Scenario{Space: Space{-1, 9}, Ranges: one, Readings: reads(1)},
			want:     "cannot be negative",
		},
		{
			name:     "space larger than the stated bound",
			scenario: Scenario{Space: Space{0, maxSpaceLinks}, Ranges: one, Readings: reads(1)},
			want:     "exceeds this lab's bound",
		},
		{
			name:     "range outside the declared space",
			scenario: Scenario{Space: Space{0, 9}, Ranges: []Range{rg("r0", 8, 12)}, Readings: reads(1)},
			want:     "outside the link space",
		},
		{
			name:     "range start above its end",
			scenario: Scenario{Space: Space{0, 9}, Ranges: []Range{rg("r0", 6, 2)}, Readings: reads(1)},
			want:     "the start must not exceed the end",
		},
		{
			name:     "no ranges at all",
			scenario: Scenario{Space: Space{0, 9}, Ranges: []Range{}, Readings: reads(1)},
			want:     "no ranges given",
		},
		{
			name:     "more than 100 ranges",
			scenario: Scenario{Space: Space{0, 255}, Ranges: many(maxRanges + 1), Readings: reads(1)},
			want:     "exceeds the bound of 100",
		},
		{
			name:     "blank range name",
			scenario: Scenario{Space: Space{0, 9}, Ranges: []Range{rg("  ", 0, 1)}, Readings: reads(1)},
			want:     "blank name",
		},
		{
			name:     "duplicate range name",
			scenario: Scenario{Space: Space{0, 9}, Ranges: []Range{rg("r0", 0, 1), rg("r0", 2, 3)}, Readings: reads(1)},
			want:     "declared twice",
		},
		{
			name:     "blank reading name",
			scenario: Scenario{Space: Space{0, 9}, Ranges: one, Readings: []Reading{rd("\t", "r0")}},
			want:     "blank name",
		},
		{
			name:     "reading names a range that does not exist",
			scenario: Scenario{Space: Space{0, 9}, Ranges: one, Readings: []Reading{rd("read", "r9")}},
			want:     `names range "r9", which is not declared`,
		},
		{
			name:     "no readings at all",
			scenario: Scenario{Space: Space{0, 9}, Ranges: one, Readings: []Reading{}},
			want:     "no readings given",
		},
		{
			name:     "more than 20 readings",
			scenario: Scenario{Space: Space{0, 9}, Ranges: one, Readings: reads(maxReadings + 1)},
			want:     "exceeds the bound of 20",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report, err := plan(c.scenario)
			if err == nil {
				t.Fatalf("want an error, got report %+v", report)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error containing %q, got %q", c.want, err.Error())
			}
		})
	}
}

func TestHTMLEscapesNames(t *testing.T) {
	var b strings.Builder
	report, err := plan(Scenario{
		Space:    Space{0, 9},
		Ranges:   []Range{rg("<script>evil</script>", 0, 1)},
		Readings: []Reading{rd("<b>reading</b>", "<script>evil</script>")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Execute(&b, report); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>evil</script>") || !strings.Contains(b.String(), "&lt;script&gt;") {
		t.Fatal("range name was not escaped")
	}
}
