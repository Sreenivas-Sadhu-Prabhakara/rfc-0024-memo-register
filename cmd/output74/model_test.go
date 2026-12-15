package main

import (
	"strings"
	"testing"
)

// The pre-upgrade sweep: every one of the 256 declaration bytes against each
// of the three output classes, plus the two classes just outside the range.
func TestEnabledOverEveryDeclarationByte(t *testing.T) {
	for m := 0; m < 256; m++ {
		for class := 1; class <= 3; class++ {
			got, err := enabled(byte(m), class)
			want := m&(0x80>>(class-1)) == 0
			if err != nil || got != want {
				t.Fatalf("enabled(%#02x, %d) = %v, %v; want %v, nil", m, class, got, err, want)
			}
		}
		for _, class := range []int{-1, 0, 4, 9} {
			if got, err := enabled(byte(m), class); err == nil {
				t.Fatalf("enabled(%#02x, %d) = %v, nil; want an error", m, class, got)
			}
		}
	}
}

// The declaration byte that used to be hardcoded inside main() must still give
// its original answer now that it arrives as input: x'60' leaves alphanumeric
// output enabled, so enabled(0x60, 1) is true.
func TestFormerlyHardcodedDeclarationStillRelaysAlphanumeric(t *testing.T) {
	got, err := enabled(0x60, 1)
	if err != nil || !got {
		t.Fatalf("enabled(0x60, 1) = %v, %v; want true, nil", got, err)
	}
	report, err := plan(Scenario{Cases: []Case{{Name: "shipped", Byte: 0x60, Classes: []int{1}}}})
	if err != nil {
		t.Fatal(err)
	}
	row := report.Results[0]
	if row.Error != "" || row.Relayed != 1 || len(row.Decisions) != 1 {
		t.Fatalf("plan lost the original answer: %+v", row)
	}
	d := row.Decisions[0]
	if d.Class != 1 || d.Output != "alphanumeric" || d.Bit != 0 || d.Suppressed || !d.Relayed {
		t.Fatalf("plan lost the original answer: %+v", d)
	}
	if row.Byte != 96 || row.Hex != "x'60'" || row.Bits != "01100000" || row.Unexamined != "00000" || row.UnexaminedSet {
		t.Fatalf("declaration byte reported wrong: %+v", row)
	}
}

func TestDecide(t *testing.T) {
	for _, tc := range []struct {
		name    string
		octet   int
		classes []int
		relayed []bool
	}{
		{"all zeros relays everything", 0x00, []int{1, 2, 3}, []bool{true, true, true}},
		{"teletype x'60'", 0x60, []int{1, 2, 3}, []bool{true, false, false}},
		{"suppress everything", 0xE0, []int{1, 2, 3}, []bool{false, false, false}},
		{"suppress alphanumeric only", 0x80, []int{1, 2, 3}, []bool{false, true, true}},
		{"suppress curvilinear only", 0x40, []int{1, 2, 3}, []bool{true, false, true}},
		{"suppress special characters only", 0x20, []int{1, 2, 3}, []bool{true, true, false}},
		{"unexamined bits suppress nothing", 0x1F, []int{1, 2, 3}, []bool{true, true, true}},
		{"unexamined bits do not disturb a set bit", 0x7F, []int{1, 2, 3}, []bool{true, false, false}},
		{"classes may be asked about out of order", 0x40, []int{3, 1}, []bool{true, true}},
		{"a single class", 0x40, []int{2}, []bool{false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decide(tc.octet, tc.classes)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.classes) {
				t.Fatalf("got %d decisions, want %d", len(got), len(tc.classes))
			}
			for i, d := range got {
				if d.Class != tc.classes[i] || d.Bit != tc.classes[i]-1 || d.Output != outputClasses[tc.classes[i]-1] {
					t.Fatalf("decision %d: %+v", i, d)
				}
				if d.Relayed != tc.relayed[i] || d.Suppressed == tc.relayed[i] {
					t.Fatalf("decision %d: %+v, want relayed=%v", i, d, tc.relayed[i])
				}
			}
		})
	}
}

func TestDecideRejectsBadFields(t *testing.T) {
	for _, tc := range []struct {
		name    string
		octet   int
		classes []int
	}{
		{"negative declaration byte", -1, []int{1}},
		{"declaration byte above an octet", 256, []int{1}},
		{"no classes asked about", 0x60, nil},
		{"empty class list", 0x60, []int{}},
		{"more classes than exist", 0x60, []int{1, 2, 3, 1}},
		{"class below the range", 0x60, []int{0}},
		{"class above the range", 0x60, []int{4}},
		{"a duplicated class", 0x60, []int{2, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := decide(tc.octet, tc.classes); err == nil {
				t.Fatalf("decide(%d, %v) = %+v, nil; want an error", tc.octet, tc.classes, got)
			}
		})
	}
}

// Every declaration byte again, this time through plan, so the reported bits,
// counts and per-class verdicts are checked against the rule directly.
func TestPlanOverEveryDeclarationByte(t *testing.T) {
	for m := 0; m < 256; m++ {
		report, err := plan(Scenario{Cases: []Case{{Name: "sweep", Byte: m, Classes: []int{1, 2, 3}}}})
		if err != nil {
			t.Fatal(err)
		}
		row := report.Results[0]
		if row.Error != "" || len(row.Decisions) != 3 {
			t.Fatalf("byte %#02x: %+v", m, row)
		}
		want := 0
		for _, d := range row.Decisions {
			relayed := m&(0x80>>(d.Class-1)) == 0
			if d.Relayed != relayed || d.Suppressed == relayed {
				t.Fatalf("byte %#02x class %d: %+v", m, d.Class, d)
			}
			if relayed {
				want++
			}
		}
		if row.Relayed != want || row.UnexaminedSet != (m&0x1f != 0) {
			t.Fatalf("byte %#02x: relayed %d want %d: %+v", m, row.Relayed, want, row)
		}
		if len(row.Bits) != 8 || row.Unexamined != row.Bits[3:] {
			t.Fatalf("byte %#02x bit rendering: %+v", m, row)
		}
	}
}

// A per-case validation failure is recorded on that case and the rest of the
// run continues, so a committed sample can show a rejection.
func TestPlanRecordsPerCaseRejectionsInPlace(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{Name: "bad class", Byte: 0x60, Classes: []int{1, 4}},
		{Name: "good", Byte: 0x60, Classes: []int{1}},
		{Name: "bad byte", Byte: 300, Classes: []int{1}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 3 {
		t.Fatalf("got %d results, want 3", len(report.Results))
	}
	if !strings.Contains(report.Results[0].Error, "output class 4") || len(report.Results[0].Decisions) != 0 || report.Results[0].Hex != "" {
		t.Fatalf("first case: %+v", report.Results[0])
	}
	if report.Results[1].Error != "" || report.Results[1].Relayed != 1 {
		t.Fatalf("second case: %+v", report.Results[1])
	}
	if !strings.Contains(report.Results[2].Error, "300") || report.Results[2].Byte != 300 {
		t.Fatalf("third case: %+v", report.Results[2])
	}
}

// A malformed scenario envelope fails the whole run.
func TestPlanRejectsBadEnvelope(t *testing.T) {
	ok := Case{Name: "ok", Byte: 0x60, Classes: []int{1}}
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases at all", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank case name", []Case{{Name: "", Byte: 0, Classes: []int{1}}}},
		{"whitespace case name", []Case{{Name: " ", Byte: 0, Classes: []int{1}}}},
		{"untrimmed case name", []Case{{Name: " x", Byte: 0, Classes: []int{1}}}},
		{"overlong case name", []Case{{Name: strings.Repeat("x", 101), Byte: 0, Classes: []int{1}}}},
		{"duplicate case name", []Case{ok, ok}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatalf("plan accepted an invalid envelope: %+v", got)
			}
		})
	}
	if _, err := plan(Scenario{Cases: make([]Case, 20)}); err == nil {
		t.Fatal("20 cases should pass the count check and fail on the blank name")
	}
}

// Cases are independent: the same declaration byte may appear more than once.
func TestPlanCasesAreIndependent(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{Name: "first", Byte: 0x60, Classes: []int{1}},
		{Name: "second", Byte: 0x60, Classes: []int{2, 3}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Results[0].Relayed != 1 || report.Results[1].Relayed != 0 {
		t.Fatalf("cases interfered: %+v", report.Results)
	}
}
