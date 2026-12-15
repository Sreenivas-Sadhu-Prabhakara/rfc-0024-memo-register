package main

import (
	"bytes"
	"strings"
	"testing"
)

func one(t *testing.T, rep ErrorReport) Result {
	t.Helper()
	r, err := plan(Scenario{Reports: []ErrorReport{rep}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 1 {
		t.Fatalf("expected one result, got %d", len(r.Results))
	}
	return r.Results[0]
}

func fragmentReport(bits int) ErrorReport {
	return ErrorReport{
		Name:        "illegal op code",
		Condition:   "a",
		OpCode:      21,
		CommandBits: 80,
		Arguments: []Argument{
			{Name: "op code in error"},
			{Name: "part of message following op code", Bits: bits},
		},
	}
}

// RFC 117 caps the message fragment for condition (a) at "a maximum of 72
// bits". 72 goes through whole; 73 loses its last bit.
func TestSeventyTwoBitFragmentCap(t *testing.T) {
	for _, tc := range []struct {
		supplied    int
		counted     int
		truncated   bool
		truncatedBy int
		total       int
		fits        bool
	}{
		{supplied: 0, counted: 0, total: 8, fits: true},
		{supplied: 71, counted: 71, total: 79, fits: true},
		{supplied: 72, counted: 72, total: 80, fits: true},
		{supplied: 73, counted: 72, truncated: true, truncatedBy: 1, total: 80, fits: true},
		{supplied: 144, counted: 72, truncated: true, truncatedBy: 72, total: 80, fits: true},
	} {
		row := one(t, fragmentReport(tc.supplied))
		frag := row.Arguments[1]
		if frag.Cap != 72 || frag.Supplied != tc.supplied || frag.Bits != tc.counted {
			t.Fatalf("%d bits supplied: cap %d supplied %d counted %d", tc.supplied, frag.Cap, frag.Supplied, frag.Bits)
		}
		if frag.Truncated != tc.truncated || frag.TruncatedBy != tc.truncatedBy {
			t.Fatalf("%d bits supplied: truncated %v by %d", tc.supplied, frag.Truncated, frag.TruncatedBy)
		}
		if row.TotalBits != tc.total || row.Fits != tc.fits || row.Overflow != 0 {
			t.Fatalf("%d bits supplied: total %d fits %v overflow %d", tc.supplied, row.TotalBits, row.Fits, row.Overflow)
		}
		wantTruncated := 0
		if tc.truncated {
			wantTruncated = 1
		}
		if row.Truncated != wantTruncated {
			t.Fatalf("%d bits supplied: %d truncated arguments", tc.supplied, row.Truncated)
		}
	}
	// The op code argument is a fixed 8 bits, so (a) at the full 72 bit
	// fragment lands exactly on the 80 bit text portion.
	row := one(t, fragmentReport(72))
	if row.Arguments[0].Bits != 8 || row.Arguments[0].Truncated || row.Arguments[0].Cap != 0 {
		t.Fatal("op code argument should be a fixed 8 bits", row.Arguments[0])
	}
	if len(row.Omitted) != 0 {
		t.Fatal("nothing was omitted", row.Omitted)
	}
}

// Condition (h) carries the command in error plus 64 bits of socket numbers
// and 8 bits of status, so the command's own length decides the boundary.
func TestEightyBitBudgetBoundary(t *testing.T) {
	report := func(commandBits int) ErrorReport {
		return ErrorReport{
			Name:        "request on an unestablished connection",
			Condition:   "h",
			OpCode:      11,
			CommandBits: commandBits,
			Arguments: []Argument{
				{Name: "the command in error"},
				{Name: "socket numbers for the connection"},
				{Name: "status of the connection"},
			},
		}
	}
	for _, tc := range []struct {
		commandBits, total, overflow int
		fits                         bool
	}{
		{commandBits: 8, total: 80, fits: true},
		{commandBits: 9, total: 81, overflow: 1},
		{commandBits: 40, total: 112, overflow: 32},
	} {
		row := one(t, report(tc.commandBits))
		if row.BudgetBits != 80 || row.TotalBits != tc.total || row.Fits != tc.fits || row.Overflow != tc.overflow {
			t.Fatalf("command of %d bits: budget %d total %d fits %v overflow %d", tc.commandBits, row.BudgetBits, row.TotalBits, row.Fits, row.Overflow)
		}
		if row.Impossible {
			t.Fatalf("condition (h) can fit an op-code-only command, so it is not structurally impossible")
		}
	}
	r, err := plan(Scenario{Reports: []ErrorReport{report(8), report(9)}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Overflowing != 1 || r.WithTruncation != 0 {
		t.Fatalf("overflowing %d truncated %d", r.Overflowing, r.WithTruncation)
	}
}

// All thirteen letters, their descriptions, and which side of the line they
// fall on: seven from Document No. 1, six RFC 117 proposes.
func TestThirteenConditionsAndProvenance(t *testing.T) {
	want := []struct {
		letter      string
		official    bool
		description string
	}{
		{"a", true, "Illegal op code."},
		{"b", true, "End of message encountered before all expected parameters."},
		{"c", true, "Bad socket polarity within commands."},
		{"d", true, "Link number not in the range of 0 <= L < 32."},
		{"e", true, "A request (other than RTS/STR) on a non-existent socket."},
		{"f", true, "A request (ALL, GVB, RET, INR, INS) on a non-existent link number."},
		{"g", true, "Transmit over non-existent link number."},
		{"h", false, "A request (GVB, RET, INR, INS) on an existent link, but connection is not established."},
		{"i", false, "Transmit over an existent link, but connection is not established."},
		{"j", false, "ALL or GVB on a send connection."},
		{"k", false, "RET on a receive connection."},
		{"l", false, "An attempt to send more than the allocated number of bits or messages."},
		{"m", false, "ECO, ERP, ERR commands do not have the defined number of bits of data."},
	}
	if len(want) != 13 {
		t.Fatal("RFC 117 lists thirteen conditions")
	}
	reports := make([]ErrorReport, 0, len(want))
	for _, w := range want {
		reports = append(reports, ErrorReport{Name: "report " + w.letter, Condition: w.letter, OpCode: 1, CommandBits: 8})
	}
	r, err := plan(Scenario{Reports: reports})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Conditions) != 13 || len(r.Results) != 13 {
		t.Fatalf("conditions %d results %d", len(r.Conditions), len(r.Results))
	}
	for i, w := range want {
		provenance := "RFC 117 proposal"
		if w.official {
			provenance = "Document No. 1"
		}
		c := r.Conditions[i]
		if c.Letter != w.letter || c.Description != w.description || c.Official != w.official || c.Provenance != provenance {
			t.Fatalf("condition table row %d: %+v", i, c)
		}
		if len(c.Arguments) == 0 {
			t.Fatalf("condition (%s) has no suggested arguments", c.Letter)
		}
		row := r.Results[i]
		if row.Condition != w.letter || row.Description != w.description || row.Official != w.official || row.Provenance != provenance {
			t.Fatalf("result row %d: %+v", i, row)
		}
		// No arguments were supplied, so every suggested one is omitted.
		if len(row.Suggested) != len(c.Arguments) || len(row.Omitted) != len(c.Arguments) || row.TotalBits != 0 || !row.Fits {
			t.Fatalf("result row %d argument accounting: %+v", i, row)
		}
	}
	if r.ConditionsOfficial != 7 || r.ConditionsProposed != 6 {
		t.Fatalf("taxonomy counts: %d official, %d proposed", r.ConditionsOfficial, r.ConditionsProposed)
	}
	if r.ReportsOfficial != 7 || r.ReportsProposed != 6 {
		t.Fatalf("report counts: %d official, %d proposed", r.ReportsOfficial, r.ReportsProposed)
	}
}

// Counts by provenance follow the conditions the reports name, not the order
// they arrive in.
func TestCountsByProvenance(t *testing.T) {
	r, err := plan(Scenario{Reports: []ErrorReport{
		{Name: "one", Condition: "k", OpCode: 10, CommandBits: 40, Arguments: []Argument{{Name: "the command in error"}, {Name: "socket numbers for the connection"}}},
		{Name: "two", Condition: "a", OpCode: 21, CommandBits: 80, Arguments: []Argument{{Name: "op code in error"}, {Name: "part of message following op code", Bits: 96}}},
		{Name: "three", Condition: "c", OpCode: 1, CommandBits: 72, Arguments: []Argument{{Name: "the command in error"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.ReportsOfficial != 2 || r.ReportsProposed != 1 {
		t.Fatalf("report counts: %d official, %d proposed", r.ReportsOfficial, r.ReportsProposed)
	}
	// "one" overflows (40 + 64 = 104), "two" truncates but still fits.
	if r.Overflowing != 1 || r.WithTruncation != 1 {
		t.Fatalf("overflowing %d truncated %d", r.Overflowing, r.WithTruncation)
	}
	if r.Results[0].TotalBits != 104 || r.Results[0].Overflow != 24 || r.Results[0].Fits {
		t.Fatalf("RET on a receive connection: %+v", r.Results[0])
	}
	if r.Results[1].TotalBits != 80 || !r.Results[1].Fits || r.Results[1].Truncated != 1 {
		t.Fatalf("truncated fragment still fits: %+v", r.Results[1])
	}
	if r.Results[2].TotalBits != 72 || !r.Results[2].Fits {
		t.Fatalf("command in error of 72 bits: %+v", r.Results[2])
	}
	if r.BudgetBits != 80 || r.FragmentCap != 72 {
		t.Fatalf("budget %d cap %d", r.BudgetBits, r.FragmentCap)
	}
}

// Condition (l) suggests a link number, a message fragment, bits sent, bits
// allocated and messages allocated: 8 + 32 + 32 + 16 = 88 bits of fixed
// arguments before a single bit of message. No input fits it in 80.
func TestStructurallyImpossibleCondition(t *testing.T) {
	r, err := plan(Scenario{Reports: []ErrorReport{{Name: "over allocation", Condition: "l", OpCode: 9, CommandBits: 48, Arguments: []Argument{
		{Name: "link number"},
		{Name: "number of bits sent"},
		{Name: "number of bits allocated"},
		{Name: "number of messages allocated"},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Results[0].TotalBits != 88 || r.Results[0].Overflow != 8 || r.Results[0].Fits {
		t.Fatalf("condition (l) with no fragment: %+v", r.Results[0])
	}
	if !r.Results[0].Impossible {
		t.Fatal("condition (l) cannot fit its suggested arguments under any input")
	}
	if len(r.Impossible) != 1 || r.Impossible[0] != "l" {
		t.Fatalf("conditions unable to fit: %v", r.Impossible)
	}
	for _, c := range r.Conditions {
		if c.Impossible != (c.Letter == "l") {
			t.Fatalf("condition (%s) impossible=%v minimum=%d", c.Letter, c.Impossible, c.MinimumBits)
		}
		if c.MinimumBits < 0 {
			t.Fatalf("condition (%s) minimum %d", c.Letter, c.MinimumBits)
		}
	}
	// (i) sits exactly on the budget before any message fragment, so it is
	// not impossible, but one bit of message overflows it.
	row := one(t, ErrorReport{Name: "unestablished transmit", Condition: "i", OpCode: 0, CommandBits: 32, Arguments: []Argument{
		{Name: "link number"},
		{Name: "beginning of message", Bits: 1},
		{Name: "socket numbers for the connection"},
		{Name: "status of the connection"},
	}})
	if row.Impossible || row.TotalBits != 81 || row.Overflow != 1 {
		t.Fatalf("condition (i) with one bit of message: %+v", row)
	}
}

func TestRejections(t *testing.T) {
	good := func() ErrorReport { return fragmentReport(16) }
	many := make([]ErrorReport, 21)
	for i := range many {
		many[i] = good()
	}
	twenty := many[:20]

	for _, tc := range []struct {
		name    string
		reports []ErrorReport
		want    string
	}{
		{"no reports", nil, "at least one"},
		{"empty report list", []ErrorReport{}, "at least one"},
		{"twenty one reports", many, "at most 20"},
		{"blank name", []ErrorReport{{Name: "", Condition: "a"}}, "name of 1..100"},
		{"whitespace name", []ErrorReport{{Name: "   ", Condition: "a"}}, "name of 1..100"},
		{"over long name", []ErrorReport{{Name: strings.Repeat("x", 101), Condition: "a"}}, "name of 1..100"},
		{"condition before a", []ErrorReport{{Name: "x", Condition: "A"}}, "not one of RFC 117's a..m"},
		{"condition after m", []ErrorReport{{Name: "x", Condition: "n"}}, "not one of RFC 117's a..m"},
		{"empty condition", []ErrorReport{{Name: "x", Condition: ""}}, "not one of RFC 117's a..m"},
		{"negative op code", []ErrorReport{{Name: "x", Condition: "a", OpCode: -1}}, "op code -1 is outside"},
		{"op code over 255", []ErrorReport{{Name: "x", Condition: "a", OpCode: 256}}, "op code 256 is outside"},
		{"negative command length", []ErrorReport{{Name: "x", Condition: "b", CommandBits: -1}}, "command length -1 bits is outside"},
		{"absurd command length", []ErrorReport{{Name: "x", Condition: "b", CommandBits: 4097}}, "command length 4097 bits is outside"},
		{"undefined argument", []ErrorReport{{Name: "x", Condition: "b", CommandBits: 8, Arguments: []Argument{{Name: "socket numbers for the connection"}}}}, "defines no argument"},
		{"argument from another condition", []ErrorReport{{Name: "x", Condition: "a", Arguments: []Argument{{Name: "beginning of message", Bits: 8}}}}, "defines no argument"},
		{"misspelled argument", []ErrorReport{{Name: "x", Condition: "b", CommandBits: 8, Arguments: []Argument{{Name: "command in error"}}}}, "defines no argument"},
		{"duplicate argument", []ErrorReport{{Name: "x", Condition: "b", CommandBits: 8, Arguments: []Argument{{Name: "the command in error"}, {Name: "the command in error"}}}}, "given twice"},
		{"bit length on a fixed width argument", []ErrorReport{{Name: "x", Condition: "a", Arguments: []Argument{{Name: "op code in error", Bits: 8}}}}, "must not carry a bit length"},
		{"bit length on the command argument", []ErrorReport{{Name: "x", Condition: "b", CommandBits: 8, Arguments: []Argument{{Name: "the command in error", Bits: 8}}}}, "must not carry a bit length"},
		{"negative fragment", []ErrorReport{fragmentReport(-1)}, "supplies -1 bits"},
		{"fragment over the bound", []ErrorReport{fragmentReport(4097)}, "supplies 4097 bits"},
	} {
		r, err := plan(Scenario{Reports: tc.reports})
		if err == nil {
			t.Fatalf("%s: expected an error, got %+v", tc.name, r)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: error %q does not mention %q", tc.name, err, tc.want)
		}
		if len(r.Results) != 0 || len(r.Conditions) != 0 {
			t.Fatalf("%s: a rejection must return an empty report, got %+v", tc.name, r)
		}
	}

	// The boundaries themselves are accepted.
	for _, reports := range [][]ErrorReport{
		twenty,
		{fragmentReport(0)},
		{fragmentReport(4096)},
		{{Name: strings.Repeat("x", 100), Condition: "m", OpCode: 0, CommandBits: 0}},
		{{Name: "x", Condition: "m", OpCode: 255, CommandBits: 4096, Arguments: []Argument{{Name: "the command in error"}}}},
	} {
		if _, err := plan(Scenario{Reports: reports}); err != nil {
			t.Fatalf("boundary input rejected: %v", err)
		}
	}
}

// An overflow, a truncation and a proposed condition are findings, not errors.
func TestFindingsAreNotErrors(t *testing.T) {
	r, err := plan(Scenario{Reports: []ErrorReport{
		{Name: "overflow", Condition: "l", OpCode: 9, CommandBits: 48, Arguments: []Argument{
			{Name: "link number"},
			{Name: "beginning of message", Bits: 1024},
			{Name: "number of bits sent"},
			{Name: "number of bits allocated"},
			{Name: "number of messages allocated"},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	row := r.Results[0]
	if row.TotalBits != 160 || row.Overflow != 80 || row.Fits || row.Truncated != 1 || !row.Impossible || row.Official {
		t.Fatalf("%+v", row)
	}
	if len(row.Notes) < 3 {
		t.Fatalf("expected truncation, overflow and proposal notes: %v", row.Notes)
	}
}

func TestHTMLEscaping(t *testing.T) {
	var buf bytes.Buffer
	r, err := plan(Scenario{Reports: []ErrorReport{{Name: `<script>"x"</script>`, Condition: "a", OpCode: 1, CommandBits: 8}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := page.Execute(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "<script>") {
		t.Fatal("report name was not escaped")
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Fatal("expected the escaped name in the page")
	}
	for _, want := range []string{"Document No.&nbsp;1", "RFC 117 proposal", "80 bits", "Illegal op code."} {
		if !strings.Contains(out, want) {
			t.Fatalf("page does not mention %q", want)
		}
	}
}
