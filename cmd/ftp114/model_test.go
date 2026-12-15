package main

import (
	"fmt"
	"strings"
	"testing"
)

// conforming is the baseline every case starts from: a Retrieve request with a
// path name, no filler, both NUL positions zero.
func conforming() Transaction {
	return Transaction{
		Name:             "case",
		TypeByte:         0o122,
		DataTypeByte:     0o101,
		DataCount:        96,
		DataBitsSupplied: 96,
		DataField:        "udd\x1fproj\x1ffoo",
	}
}

// one lays out a single transaction and fails the test if plan() rejects it.
func one(t *testing.T, tr Transaction) TransactionReport {
	t.Helper()
	r, err := plan(Scenario{Transactions: []Transaction{tr}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r.Transactions[0]
}

// found reports whether any finding mentions substr.
func found(got TransactionReport, substr string) bool {
	for _, f := range got.Findings {
		if strings.Contains(f, substr) {
			return true
		}
	}
	return false
}

// RFC 114 section III.1B states the descriptor field is 72 bits. The lab adds
// the declared field widths up instead of hardcoding that, so the sum must
// come to 72 and every field must land at the offset the diagram shows.
func TestDescriptorWidthIsComputedAndEquals72(t *testing.T) {
	fields, total := layout()
	if total != 72 {
		t.Fatalf("declared field widths add up to %d bits, want 72", total)
	}
	if total != statedDescriptorBits {
		t.Fatalf("computed width %d does not match the RFC's stated %d", total, statedDescriptorBits)
	}
	// 24 + 8 + 8 + 24 + 8, summed from the constants rather than the walk.
	if codeBits+fillerCountBits+firstNULBits+dataCountBits+secondNULBits != 72 {
		t.Fatal("the field width constants themselves do not sum to 72")
	}
	want := []Field{
		{Name: "code (transaction type, data type, extension)", Offset: 0, Width: 24},
		{Name: "filler count", Offset: 24, Width: 8},
		{Name: "NUL", Offset: 32, Width: 8},
		{Name: "data count", Offset: 40, Width: 24},
		{Name: "NUL", Offset: 64, Width: 8},
	}
	if len(fields) != len(want) {
		t.Fatalf("got %d descriptor fields, want %d", len(fields), len(want))
	}
	for i, f := range fields {
		if f != want[i] {
			t.Errorf("field %d = %+v, want %+v", i, f, want[i])
		}
	}
	got := one(t, conforming())
	if got.DescriptorBits != 72 {
		t.Errorf("reported descriptor bits = %d, want 72", got.DescriptorBits)
	}
	// The data field begins just past the descriptor, and the filler just
	// past the data.
	if got.Fields[5].Name != "data" || got.Fields[5].Offset != 72 {
		t.Errorf("data field = %+v, want it at bit 72", got.Fields[5])
	}
	if got.Fields[6].Name != "filler" || got.Fields[6].Offset != 72+96 {
		t.Errorf("filler field = %+v, want it at bit %d", got.Fields[6], 72+96)
	}
	r, err := plan(Scenario{Transactions: []Transaction{conforming()}})
	if err != nil {
		t.Fatal(err)
	}
	if r.DescriptorBitsComputed != 72 || !r.DescriptorBitsAsStated {
		t.Fatalf("report descriptor width = %d (matches=%v)", r.DescriptorBitsComputed, r.DescriptorBitsAsStated)
	}
}

// The filler count field is 8 bits, so "the number of bits of filler shall not
// exceed 255 bits".
func TestFillerCountBound(t *testing.T) {
	tr := conforming()
	tr.FillerCount = maxFillerBits
	got := one(t, tr)
	if got.FillerBits != 255 {
		t.Fatalf("filler bits = %d, want 255", got.FillerBits)
	}
	tr.FillerCount = maxFillerBits + 1
	if _, err := plan(Scenario{Transactions: []Transaction{tr}}); err == nil {
		t.Fatal("filler count 256 must be rejected: the field is 8 bits")
	}
}

// The data count field is 24 bits, so the data is limited to (2^24-1) bits. A
// zero count is legal: data and filler fields are "variable length (including
// zero)".
func TestDataCountBounds(t *testing.T) {
	tr := conforming()
	tr.DataCount, tr.DataBitsSupplied = maxDataBits, maxDataBits
	got := one(t, tr)
	if got.DataBits != 16777215 || maxDataBits != 1<<24-1 {
		t.Fatalf("data bits = %d, want 16777215 (2^24-1)", got.DataBits)
	}
	if got.TotalBits != 72+16777215 {
		t.Fatalf("total bits = %d, want %d", got.TotalBits, 72+16777215)
	}
	tr.DataCount, tr.DataBitsSupplied = maxDataBits+1, maxDataBits+1
	if _, err := plan(Scenario{Transactions: []Transaction{tr}}); err == nil {
		t.Fatal("data count 2^24 must be rejected: the field is 24 bits")
	}

	zero := conforming()
	zero.TypeByte = 0o053 // successful terminate, no data field syntax
	zero.DataCount, zero.DataBitsSupplied, zero.DataField = 0, 0, ""
	got = one(t, zero)
	if got.DataBits != 0 || got.TotalBits != 72 || !got.Clean {
		t.Fatalf("zero data count = %+v, want 0 data bits, 72 total, no findings", got)
	}
}

// Total length is (72 + data + filler) bits. Worked by hand: a part_of_file
// transfer carrying 1000 data bits and 24 filler bits is
// 72 + 1000 + 24 = 1096 bits, of which 1000 count as information.
func TestTotalLengthIdentity(t *testing.T) {
	tr := Transaction{
		Name:             "1000 data bits with 24 of filler",
		TypeByte:         0o054,
		DataTypeByte:     0o102,
		DataCount:        1000,
		DataBitsSupplied: 1000,
		FillerCount:      24,
	}
	got := one(t, tr)
	if got.TotalBits != 1096 {
		t.Fatalf("total bits = %d, want 1096", got.TotalBits)
	}
	if got.DescriptorBits+got.DataBits+got.FillerBits != got.TotalBits {
		t.Fatalf("72 + %d + %d != %d", got.DataBits, got.FillerBits, got.TotalBits)
	}
	// The filler is not information, so it is excluded from the data count.
	if got.DataBits != 1000 {
		t.Fatalf("data bits = %d, want 1000 with the filler excluded", got.DataBits)
	}
}

// Every transaction type byte in section III.2A must decode to its name, and
// the lab's table must agree with the octal and hex the RFC prints.
func TestEveryTransactionTypeDecodes(t *testing.T) {
	for _, tc := range []struct {
		b                int
		name, category   string
		glyph            string
		octal, hexString string
	}{
		{0o111, "Identify", "request", "I", "111", "49"},
		{0o122, "Retrieve", "request", "R", "122", "52"},
		{0o123, "Store", "request", "S", "123", "53"},
		{0o101, "Append", "request", "A", "101", "41"},
		{0o104, "Delete", "request", "D", "104", "44"},
		{0o116, "Rename", "request", "N", "116", "4E"},
		{0o120, "addname", "request", "P", "120", "50"},
		{0o115, "deletename", "request", "M", "115", "4D"},
		{0o114, "Lookup", "request", "L", "114", "4C"},
		{0o117, "Open", "request", "O", "117", "4F"},
		{0o103, "Close", "request", "C", "103", "43"},
		{0o105, "Execute", "request", "E", "105", "45"},
		{0o074, "ready-to-receive", "response", "<", "074", "3C"},
		{0o076, "ready-to-send", "response", ">", "076", "3E"},
		{0o052, "complete_file", "transfer", "*", "052", "2A"},
		{0o043, "heading", "transfer", "#", "043", "23"},
		{0o054, "part_of_file", "transfer", ",", "054", "2C"},
		{0o056, "last_part", "transfer", ".", "056", "2E"},
		{0o053, "successful", "terminate", "+", "053", "2B"},
		{0o055, "unsuccessful", "terminate", "-", "055", "2D"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, ok := decodeType(tc.b)
			if !ok {
				t.Fatalf("byte %d (octal %03o) did not decode", tc.b, tc.b)
			}
			if code.Name != tc.name || code.Category != tc.category || code.Glyph != tc.glyph {
				t.Errorf("decoded %q/%q/%q, want %q/%q/%q", code.Name, code.Category, code.Glyph, tc.name, tc.category, tc.glyph)
			}
			if code.Octal != tc.octal || code.Hex != tc.hexString {
				t.Errorf("codes octal %s hex %s, want octal %s hex %s", code.Octal, code.Hex, tc.octal, tc.hexString)
			}
			// The octal and hex columns must describe the byte the lab uses.
			if fmt.Sprintf("%03o", code.Byte) != tc.octal || strings.ToUpper(fmt.Sprintf("%02X", code.Byte)) != tc.hexString {
				t.Errorf("byte %d does not match its printed octal/hex %s/%s", code.Byte, tc.octal, tc.hexString)
			}
			tr := conforming()
			tr.TypeByte = tc.b
			tr.DataField = "udd\x1fproj\x1ffoo"
			if code.Shape == shapeRename || code.Shape == shapeFilenames {
				tr.DataField = "udd\x1fproj\x1ffoo\x1dnewname"
			}
			if got := one(t, tr); got.Type.Name != tc.name {
				t.Errorf("report decoded %q, want %q", got.Type.Name, tc.name)
			}
		})
	}
	if len(typeTable()) != 20 {
		t.Fatalf("type table has %d rows, want the 20 the RFC prints", len(typeTable()))
	}
}

// part_of_file prints the glyph ' but the codes octal 054 / hex 2C, which are
// the comma. This lab implements the numeric codes and says so rather than
// silently picking one. complete_file prints octal 052 with no hex at all.
func TestSourceInconsistenciesAreReportedNotHidden(t *testing.T) {
	code, ok := decodeType(0o054)
	if !ok {
		t.Fatal("part_of_file did not decode")
	}
	if code.Byte != 0x2c || code.Glyph != "," {
		t.Fatalf("part_of_file = byte %#x glyph %q, want the numeric codes (0x2c, comma)", code.Byte, code.Glyph)
	}
	// The apostrophe the RFC prints is a different byte entirely.
	if _, ok := decodeType(0o047); ok {
		t.Fatal("octal 047, the apostrophe, must not decode as part_of_file")
	}
	if !strings.Contains(code.Note, "self-inconsistent") {
		t.Fatalf("part_of_file note = %q, want it to state the document is self-inconsistent", code.Note)
	}
	tr := conforming()
	tr.TypeByte = 0o054
	tr.DataField = ""
	got := one(t, tr)
	// The inconsistency is a finding, not an error, so the sample can show it.
	if got.Clean || !found(got, "source inconsistency in the part_of_file row") {
		t.Fatalf("findings = %v, want the part_of_file inconsistency reported", got.Findings)
	}

	complete, ok := decodeType(0o052)
	if !ok {
		t.Fatal("complete_file did not decode")
	}
	if !strings.Contains(complete.Note, "leaves the hexadecimal column blank") {
		t.Fatalf("complete_file note = %q, want the missing hex column recorded", complete.Note)
	}
}

func TestUnknownTransactionTypeRejected(t *testing.T) {
	for _, b := range []int{0, 1, 0o047, 0o130, 0x7a, 255} {
		tr := conforming()
		tr.TypeByte = b
		_, err := plan(Scenario{Transactions: []Transaction{tr}})
		if err == nil {
			t.Fatalf("transaction type byte %d (octal %03o) must be rejected", b, b)
		}
		if !strings.Contains(err.Error(), "not one of the types RFC 114") {
			t.Errorf("error = %q, want it to name the undefined type", err)
		}
	}
}

// Section III.2B.1 gives a data field syntax for most requests. A mismatch is
// a finding, not an error.
func TestDataFieldShapes(t *testing.T) {
	const gs = "\x1d"
	for _, tc := range []struct {
		name  string
		b     int
		data  string
		shape string
		want  string // "" means no finding
	}{
		{"Identify with a path name", 0o111, "udd" + "\x1f" + "user", shapePath, ""},
		{"Retrieve with a path name", 0o122, "foo", shapePath, ""},
		{"Store with a path name", 0o123, "foo", shapePath, ""},
		{"Append with a path name", 0o101, "foo", shapePath, ""},
		{"Delete with a path name", 0o104, "foo", shapePath, ""},
		{"Open with a path name", 0o117, "foo", shapePath, ""},
		{"Lookup with a path name", 0o114, "foo", shapePath, ""},
		{"Execute with a path name", 0o105, "foo", shapePath, ""},
		{"Retrieve with an empty data field", 0o122, "", shapePath, "the data field is empty"},
		{"Retrieve carrying a stray GS", 0o122, "foo" + gs + "bar", shapePath, "carries a GS separator"},
		{"Rename with its GS separator", 0o116, "old" + gs + "new", shapeRename, ""},
		{"Rename lacking its GS separator", 0o116, "oldname", shapeRename, "1 GS-separated part(s)"},
		{"Rename with an empty new name", 0o116, "old" + gs, shapeRename, "GS-separated part(s)"},
		{"Rename with two GS separators", 0o116, "old" + gs + "a" + gs + "b", shapeRename, "3 GS-separated part(s)"},
		{"addname with a file name list", 0o120, "old" + gs + "a\x1eb", shapeFilenames, ""},
		{"deletename lacking its GS separator", 0o115, "old", shapeFilenames, "1 GS-separated part(s)"},
		{"Close has no stated data field syntax", 0o103, "", "", ""},
		{"a response may carry an empty data field", 0o074, "", "", ""},
		{"a terminate may carry an empty data field", 0o053, "", "", ""},
		{"a transfer has no stated data field syntax", 0o043, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := conforming()
			tr.TypeByte, tr.DataField = tc.b, tc.data
			got := one(t, tr)
			if got.ShapeExpected != tc.shape {
				t.Errorf("expected shape = %q, want %q", got.ShapeExpected, tc.shape)
			}
			if tc.want == "" {
				if !got.Clean {
					t.Fatalf("findings = %v, want none", got.Findings)
				}
				return
			}
			if got.Clean || !found(got, tc.want) {
				t.Fatalf("findings = %v, want one containing %q", got.Findings, tc.want)
			}
		})
	}
	// A shape mismatch must not stop the report: the generator exits zero.
	bad, good := conforming(), conforming()
	bad.Name, bad.TypeByte, bad.DataField = "bad", 0o116, "oldname"
	good.Name = "good"
	r, err := plan(Scenario{Transactions: []Transaction{bad, good}})
	if err != nil {
		t.Fatalf("a shape mismatch must not be a plan error: %v", err)
	}
	if r.Findings != 1 {
		t.Fatalf("transactions with findings = %d, want 1", r.Findings)
	}
}

func TestNULPositionsMustBeZero(t *testing.T) {
	for _, tc := range []struct{ first, second int }{{1, 0}, {0, 1}, {255, 0}, {0, 255}, {7, 7}} {
		tr := conforming()
		tr.FirstNUL, tr.SecondNUL = tc.first, tc.second
		_, err := plan(Scenario{Transactions: []Transaction{tr}})
		if err == nil {
			t.Fatalf("NUL positions %d/%d must be rejected", tc.first, tc.second)
		}
		if !strings.Contains(err.Error(), "both must be zero") {
			t.Errorf("error = %q, want it to say the NUL bytes must be zero", err)
		}
	}
	if got := one(t, conforming()); !got.Clean {
		t.Fatalf("zero NUL positions must be accepted, findings: %v", got.Findings)
	}
}

func TestPlanRejections(t *testing.T) {
	many := make([]Transaction, maxTransactions+1)
	for i := range many {
		many[i] = conforming()
	}
	mutate := func(f func(*Transaction)) Scenario {
		tr := conforming()
		f(&tr)
		return Scenario{Transactions: []Transaction{tr}}
	}
	for _, tc := range []struct {
		name string
		in   Scenario
		want string
	}{
		{"no transactions", Scenario{}, "at least one transaction"},
		{"empty transaction list", Scenario{Transactions: []Transaction{}}, "at least one transaction"},
		{"more than twenty transactions", Scenario{Transactions: many}, "at most 20 transactions"},
		{"blank name", mutate(func(t *Transaction) { t.Name = "" }), "needs a name"},
		{"whitespace name", mutate(func(t *Transaction) { t.Name = "   " }), "needs a name"},
		{"over-long name", mutate(func(t *Transaction) { t.Name = strings.Repeat("x", maxNameBytes+1) }), "needs a name"},
		{"filler count above 255", mutate(func(t *Transaction) { t.FillerCount = 256 }), "filler count 256 exceeds 255"},
		{"data count above 2^24-1", mutate(func(t *Transaction) { t.DataCount, t.DataBitsSupplied = 1<<24, 1<<24 }), "exceeds 16777215"},
		{"negative filler count", mutate(func(t *Transaction) { t.FillerCount = -1 }), "cannot be negative"},
		{"negative data count", mutate(func(t *Transaction) { t.DataCount = -1 }), "cannot be negative"},
		{"negative supplied data bits", mutate(func(t *Transaction) { t.DataBitsSupplied = -1 }), "cannot be negative"},
		{"undefined transaction type byte", mutate(func(t *Transaction) { t.TypeByte = 0o130 }), "not one of the types RFC 114"},
		{"supplied data bits below the count", mutate(func(t *Transaction) { t.DataBitsSupplied = 8 }), "8 data bits were supplied but the data count says 96"},
		{"supplied data bits above the count", mutate(func(t *Transaction) { t.DataBitsSupplied = 104 }), "104 data bits were supplied but the data count says 96"},
		{"non-zero first NUL", mutate(func(t *Transaction) { t.FirstNUL = 1 }), "both must be zero"},
		{"non-zero second NUL", mutate(func(t *Transaction) { t.SecondNUL = 1 }), "both must be zero"},
		{"data type byte out of range", mutate(func(t *Transaction) { t.DataTypeByte = 256 }), "must each be 0..255"},
		{"negative data type byte", mutate(func(t *Transaction) { t.DataTypeByte = -1 }), "must each be 0..255"},
		{"extension byte out of range", mutate(func(t *Transaction) { t.ExtensionByte = 1 << 20 }), "must each be 0..255"},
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
	// Exactly twenty transactions is the limit, not one past it.
	if _, err := plan(Scenario{Transactions: many[:maxTransactions]}); err != nil {
		t.Fatalf("%d transactions must be accepted: %v", maxTransactions, err)
	}
}

// Every declared count is bounded before any arithmetic runs, so the widest
// total the lab can produce is 72 + (2^24-1) + 255 bits. All bit arithmetic is
// int64, which that cannot overflow.
func TestBitArithmeticCannotOverflow(t *testing.T) {
	tr := conforming()
	tr.DataCount, tr.DataBitsSupplied, tr.FillerCount = maxDataBits, maxDataBits, maxFillerBits
	got := one(t, tr)
	const widest int64 = 72 + maxDataBits + maxFillerBits
	if got.TotalBits != widest {
		t.Fatalf("widest total = %d, want %d", got.TotalBits, widest)
	}
	if widest != 16777542 {
		t.Fatalf("widest total constant = %d, want 16777542", widest)
	}
	// Twenty of the widest transactions still fit comfortably in int64.
	many := make([]Transaction, maxTransactions)
	for i := range many {
		many[i] = tr
		many[i].Name = fmt.Sprintf("widest %d", i)
	}
	r, err := plan(Scenario{Transactions: many})
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalBits != widest*int64(maxTransactions) {
		t.Fatalf("total bits = %d, want %d", r.TotalBits, widest*int64(maxTransactions))
	}
}

func TestGlyphRendering(t *testing.T) {
	for _, tc := range []struct {
		b    int
		want string
	}{{0, "NUL"}, {0o101, `'A'`}, {0o102, `'B'`}, {0x20, `' '`}, {0x7e, `'~'`}, {0x7f, "octal 177"}, {255, "octal 377"}} {
		if got := glyph(tc.b); got != tc.want {
			t.Errorf("glyph(%d) = %q, want %q", tc.b, got, tc.want)
		}
	}
}

func TestHTMLEscapesNames(t *testing.T) {
	tr := conforming()
	tr.Name = `<script>alert(1)</script>`
	r, err := plan(Scenario{Transactions: []Transaction{tr}})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := page.Execute(&out, r); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>alert") {
		t.Fatal("transaction name was not escaped")
	}
	if !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("escaped name missing from the report")
	}
}
