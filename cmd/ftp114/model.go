package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 114 section III.1 makes the protocol transaction-oriented. A transaction
// has three fields: a descriptor, then variable length (including zero) data
// and filler. The descriptor runs
//
//	<code 24 bits><filler count 8 bits><NUL 8 bits><data count 24 bits><NUL 8 bits>
//
// and the RFC states it is 72 bits wide, so the total length of a transaction
// is (72 + data + filler) bits. This lab adds the declared field widths up and
// then checks the sum against the figure the RFC states, so the layout checks
// itself instead of trusting a 72 typed in by hand.
const (
	codeBits        = 24
	fillerCountBits = 8
	firstNULBits    = 8
	dataCountBits   = 24
	secondNULBits   = 8

	// RFC 114 section III.1B: "a 72-bit descriptor field".
	statedDescriptorBits = 72

	// The filler count field is 8 bits, so the filler "shall not exceed 255
	// bits"; the data count field is 24 bits, so the data is limited to
	// (2^24-1) information bits, filler excluded.
	maxFillerBits = 255
	maxDataBits   = 1<<24 - 1

	maxByteValue    = 255 // the code field's three bytes are 8 bits each
	maxTransactions = 20  // this lab's own bound
	maxNameBytes    = 100 // this lab's own bound

	// GS, the ASCII group separator (octal 035), separates a path name from a
	// name or a list of file names in the request data fields of section
	// III.2B.1.
	groupSeparator = "\x1d"
)

// All bit arithmetic below is int64. Every declared count is range-checked
// before it is used, so the largest total this lab can compute is
// 72 + 16777215 + 255 = 16777542 bits, far below the int64 range.

// Data field shapes RFC 114 section III.2B.1 gives for request transactions.
const (
	shapePath      = "<path name>"
	shapeRename    = "<path name> GS <name>"
	shapeFilenames = "<path name> GS <filenames>"
)

// Field is one laid-out field of a transaction, in bits.
type Field struct {
	Name   string `json:"name"`
	Offset int64  `json:"bit_offset"`
	Width  int64  `json:"bit_width"`
}

// TypeCode is one row of the transaction type table in section III.2A. Glyph,
// Octal and Hex are the three code columns the RFC prints; Note records where
// those columns disagree with each other.
type TypeCode struct {
	Byte     int    `json:"byte"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Glyph    string `json:"glyph"`
	Octal    string `json:"octal"`
	Hex      string `json:"hex"`
	Shape    string `json:"data_field_shape,omitempty"`
	Note     string `json:"note,omitempty"`
}

// partOfFileNote records a real transcription defect in the published table.
// The part_of_file row prints the glyph ' but the codes octal 054 and hex 2C,
// which are the comma; the apostrophe is octal 047 and hex 27. The glyph and
// the numeric codes cannot both be right. This lab implements the numeric
// codes, so part_of_file is byte 0x2C, the comma.
const partOfFileNote = "the RFC prints the glyph ' but the codes octal 054 and hex 2C, which are the comma; the apostrophe is octal 047 (hex 27). The document is self-inconsistent here. This lab implements the numeric codes, so part_of_file is the comma, byte 0x2C"

// completeFileNote records the other gap in the same table: the complete_file
// row prints an octal code and leaves the hexadecimal column blank.
const completeFileNote = "the RFC prints octal 052 and leaves the hexadecimal column blank; octal 052 is hex 2A"

// typeTable returns the transaction type codes of section III.2A in the order
// the RFC prints them.
func typeTable() []TypeCode {
	return []TypeCode{
		{Byte: 0o111, Name: "Identify", Category: "request", Glyph: "I", Octal: "111", Hex: "49", Shape: shapePath},
		{Byte: 0o122, Name: "Retrieve", Category: "request", Glyph: "R", Octal: "122", Hex: "52", Shape: shapePath},
		{Byte: 0o123, Name: "Store", Category: "request", Glyph: "S", Octal: "123", Hex: "53", Shape: shapePath},
		{Byte: 0o101, Name: "Append", Category: "request", Glyph: "A", Octal: "101", Hex: "41", Shape: shapePath},
		{Byte: 0o104, Name: "Delete", Category: "request", Glyph: "D", Octal: "104", Hex: "44", Shape: shapePath},
		{Byte: 0o116, Name: "Rename", Category: "request", Glyph: "N", Octal: "116", Hex: "4E", Shape: shapeRename},
		{Byte: 0o120, Name: "addname", Category: "request", Glyph: "P", Octal: "120", Hex: "50", Shape: shapeFilenames},
		{Byte: 0o115, Name: "deletename", Category: "request", Glyph: "M", Octal: "115", Hex: "4D", Shape: shapeFilenames},
		{Byte: 0o114, Name: "Lookup", Category: "request", Glyph: "L", Octal: "114", Hex: "4C", Shape: shapePath},
		{Byte: 0o117, Name: "Open", Category: "request", Glyph: "O", Octal: "117", Hex: "4F", Shape: shapePath},
		{Byte: 0o103, Name: "Close", Category: "request", Glyph: "C", Octal: "103", Hex: "43"},
		{Byte: 0o105, Name: "Execute", Category: "request", Glyph: "E", Octal: "105", Hex: "45", Shape: shapePath},
		{Byte: 0o074, Name: "ready-to-receive", Category: "response", Glyph: "<", Octal: "074", Hex: "3C"},
		{Byte: 0o076, Name: "ready-to-send", Category: "response", Glyph: ">", Octal: "076", Hex: "3E"},
		{Byte: 0o052, Name: "complete_file", Category: "transfer", Glyph: "*", Octal: "052", Hex: "2A", Note: completeFileNote},
		{Byte: 0o043, Name: "heading", Category: "transfer", Glyph: "#", Octal: "043", Hex: "23"},
		{Byte: 0o054, Name: "part_of_file", Category: "transfer", Glyph: ",", Octal: "054", Hex: "2C", Note: partOfFileNote},
		{Byte: 0o056, Name: "last_part", Category: "transfer", Glyph: ".", Octal: "056", Hex: "2E"},
		{Byte: 0o053, Name: "successful", Category: "terminate", Glyph: "+", Octal: "053", Hex: "2B"},
		{Byte: 0o055, Name: "unsuccessful", Category: "terminate", Glyph: "-", Octal: "055", Hex: "2D"},
	}
}

// decodeType looks a transaction type byte up in the section III.2A table.
func decodeType(b int) (TypeCode, bool) {
	for _, t := range typeTable() {
		if t.Byte == b {
			return t, true
		}
	}
	return TypeCode{}, false
}

// Transaction is one transaction presented for encoding and decoding. Close is
// the only request RFC 114 gives no data field syntax for, so it has no shape.
type Transaction struct {
	Name string `json:"name"`
	// TypeByte, DataTypeByte and ExtensionByte are the three 8-bit bytes of
	// the code field: transaction type, data type, extension of data type.
	TypeByte      int `json:"transaction_type_byte"`
	DataTypeByte  int `json:"data_type_byte"`
	ExtensionByte int `json:"extension_byte"`
	// DataCount is the declared count of information bits, filler excluded.
	DataCount int `json:"data_count_bits"`
	// FillerCount is the declared count of filler bits at the transaction's
	// end.
	FillerCount int `json:"filler_count_bits"`
	// DataBitsSupplied is how many data bits were actually handed over; it
	// must agree with the declared data count.
	DataBitsSupplied int `json:"data_bits_supplied"`
	// DataField is the data field rendered as text, used only to check the
	// request shapes of section III.2B.1. GS is the ASCII group separator
	// (octal 035, "\u001d"). The bit count is never derived from it: RFC 114's
	// count is declared, not measured.
	DataField string `json:"data_field"`
	// FirstNUL and SecondNUL are the values held in the descriptor's two NUL
	// byte positions. Both must be zero.
	FirstNUL  int `json:"first_nul"`
	SecondNUL int `json:"second_nul"`
}

// Scenario is a set of transactions laid out against the section III.1
// descriptor format. No connection is opened and no file is transferred.
type Scenario struct {
	Transactions []Transaction `json:"transactions"`
}

type TransactionReport struct {
	Name     string `json:"name"`
	TypeByte int    `json:"transaction_type_byte"`
	// Type is the decoded section III.2A row.
	Type           TypeCode `json:"transaction_type"`
	DataTypeByte   int      `json:"data_type_byte"`
	DataTypeGlyph  string   `json:"data_type"`
	ExtensionByte  int      `json:"extension_byte"`
	ExtensionGlyph string   `json:"extension"`
	Fields         []Field  `json:"fields"`
	DescriptorBits int64    `json:"descriptor_bits"`
	DataBits       int64    `json:"data_bits"`
	FillerBits     int64    `json:"filler_bits"`
	TotalBits      int64    `json:"total_transaction_bits"`
	// ShapeExpected is the data field syntax the RFC gives for this request
	// type, empty when it gives none.
	ShapeExpected string `json:"expected_data_field_shape,omitempty"`
	// Findings are things worth reporting that are not errors: a data field
	// that does not match the shape the RFC gives, and the source's own
	// inconsistencies.
	Findings []string `json:"findings,omitempty"`
	Clean    bool     `json:"clean"`
}

type Report struct {
	DescriptorBitsComputed int64 `json:"computed_descriptor_bits"`
	// DescriptorBitsAsStated records whether the declared field widths add up
	// to the 72 bits RFC 114 section III.1B states.
	DescriptorBitsAsStated bool                `json:"computed_descriptor_bits_matches_rfc"`
	DescriptorFields       []Field             `json:"descriptor_fields"`
	TypeTable              []TypeCode          `json:"transaction_type_table"`
	Transactions           []TransactionReport `json:"transactions"`
	TotalDataBits          int64               `json:"total_data_bits"`
	TotalFillerBits        int64               `json:"total_filler_bits"`
	TotalBits              int64               `json:"total_bits"`
	Findings               int                 `json:"transactions_with_findings"`
}

// layout places the descriptor's fixed fields in order and returns them with
// the bit offset just past the last one, which is where the data field begins.
func layout() ([]Field, int64) {
	widths := []Field{
		{Name: "code (transaction type, data type, extension)", Width: codeBits},
		{Name: "filler count", Width: fillerCountBits},
		{Name: "NUL", Width: firstNULBits},
		{Name: "data count", Width: dataCountBits},
		{Name: "NUL", Width: secondNULBits},
	}
	var at int64
	fields := make([]Field, 0, len(widths)+2)
	for _, f := range widths {
		f.Offset = at
		at += f.Width
		fields = append(fields, f)
	}
	return fields, at
}

// glyph renders a code byte the way the RFC's table does where it can.
func glyph(b int) string {
	switch {
	case b == 0:
		return "NUL"
	case b >= 0x20 && b <= 0x7e:
		return fmt.Sprintf("%q", rune(b))
	default:
		return fmt.Sprintf("octal %03o", b)
	}
}

// checkShape compares a data field against the syntax RFC 114 section
// III.2B.1 gives for a request type, returning a finding or "".
func checkShape(shape, data string) string {
	switch shape {
	case shapePath:
		if data == "" {
			return fmt.Sprintf("the data field is empty, but this request carries %s", shape)
		}
		if strings.Contains(data, groupSeparator) {
			return fmt.Sprintf("the data field carries a GS separator, but this request carries %s alone", shape)
		}
	case shapeRename, shapeFilenames:
		parts := strings.Split(data, groupSeparator)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Sprintf("the data field has %d GS-separated part(s), but this request carries %s", len(parts), shape)
		}
	}
	return ""
}

func plan(s Scenario) (Report, error) {
	fields, descriptorBits := layout()
	r := Report{
		DescriptorBitsComputed: descriptorBits,
		DescriptorBitsAsStated: descriptorBits == statedDescriptorBits,
		DescriptorFields:       fields,
		TypeTable:              typeTable(),
		Transactions:           []TransactionReport{},
	}
	if len(s.Transactions) == 0 {
		return Report{}, fmt.Errorf("provide at least one transaction")
	}
	if len(s.Transactions) > maxTransactions {
		return Report{}, fmt.Errorf("provide at most %d transactions, got %d", maxTransactions, len(s.Transactions))
	}
	if descriptorBits != statedDescriptorBits {
		return Report{}, fmt.Errorf("the declared descriptor field widths add up to %d bits, but RFC 114 states %d", descriptorBits, statedDescriptorBits)
	}
	for i, t := range s.Transactions {
		if strings.TrimSpace(t.Name) == "" || len(t.Name) > maxNameBytes {
			return Report{}, fmt.Errorf("transaction %d needs a name of 1..%d bytes", i+1, maxNameBytes)
		}
		if t.FillerCount < 0 || t.DataCount < 0 || t.DataBitsSupplied < 0 {
			return Report{}, fmt.Errorf("transaction %q: bit counts cannot be negative", t.Name)
		}
		if t.FillerCount > maxFillerBits {
			return Report{}, fmt.Errorf("transaction %q: filler count %d exceeds %d, and the filler count field is %d bits", t.Name, t.FillerCount, maxFillerBits, fillerCountBits)
		}
		if t.DataCount > maxDataBits {
			return Report{}, fmt.Errorf("transaction %q: data count %d exceeds %d (2^%d-1), and the data count field is %d bits", t.Name, t.DataCount, maxDataBits, dataCountBits, dataCountBits)
		}
		if t.DataBitsSupplied != t.DataCount {
			return Report{}, fmt.Errorf("transaction %q: %d data bits were supplied but the data count says %d", t.Name, t.DataBitsSupplied, t.DataCount)
		}
		if t.FirstNUL != 0 || t.SecondNUL != 0 {
			return Report{}, fmt.Errorf("transaction %q: the descriptor's NUL byte positions hold %d and %d; both must be zero", t.Name, t.FirstNUL, t.SecondNUL)
		}
		if t.DataTypeByte < 0 || t.DataTypeByte > maxByteValue || t.ExtensionByte < 0 || t.ExtensionByte > maxByteValue {
			return Report{}, fmt.Errorf("transaction %q: the data type and extension bytes must each be 0..%d", t.Name, maxByteValue)
		}
		code, known := decodeType(t.TypeByte)
		if !known {
			return Report{}, fmt.Errorf("transaction %q: transaction type byte %d (octal %03o) is not one of the types RFC 114 section III.2A defines", t.Name, t.TypeByte, t.TypeByte)
		}
		row := inspect(t, code, fields, descriptorBits)
		r.Transactions = append(r.Transactions, row)
		r.TotalDataBits += row.DataBits
		r.TotalFillerBits += row.FillerBits
		r.TotalBits += row.TotalBits
		if !row.Clean {
			r.Findings++
		}
	}
	return r, nil
}

// inspect lays one transaction out and records its findings. A data field that
// does not match the RFC's shape, and the source's own inconsistencies, are
// reported rather than returned as errors, so the committed sample can show
// them and the generator still exits zero.
func inspect(t Transaction, code TypeCode, fields []Field, descriptorBits int64) TransactionReport {
	out := TransactionReport{
		Name:           t.Name,
		TypeByte:       t.TypeByte,
		Type:           code,
		DataTypeByte:   t.DataTypeByte,
		DataTypeGlyph:  glyph(t.DataTypeByte),
		ExtensionByte:  t.ExtensionByte,
		ExtensionGlyph: glyph(t.ExtensionByte),
		DescriptorBits: descriptorBits,
		DataBits:       int64(t.DataCount),
		FillerBits:     int64(t.FillerCount),
		ShapeExpected:  code.Shape,
	}
	// The RFC's own identity: (72 + data + filler) bits.
	out.TotalBits = descriptorBits + out.DataBits + out.FillerBits

	out.Fields = append(out.Fields, fields...)
	out.Fields = append(out.Fields,
		Field{Name: "data", Offset: descriptorBits, Width: out.DataBits},
		Field{Name: "filler", Offset: descriptorBits + out.DataBits, Width: out.FillerBits},
	)

	if finding := checkShape(code.Shape, t.DataField); finding != "" {
		out.Findings = append(out.Findings, finding)
	}
	if code.Note != "" {
		out.Findings = append(out.Findings, fmt.Sprintf("source inconsistency in the %s row: %s", code.Name, code.Note))
	}
	out.Clean = len(out.Findings) == 0
	return out
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 114 &middot; FTP transaction descriptor encoder and decoder</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{color:#8b1a1a}.note{color:#7a4a00}</style>
<h1>RFC 114 &middot; FTP transaction descriptor encoder and decoder</h1>
<p>A. K. Bhushan of MIT Project MAC published <em>A File Transfer Protocol</em> on 16 April 1971. <strong>This is the ancestor of FTP.</strong> It is the first RFC to describe moving named files between hosts instead of logging in to them, and the document calls itself a &ldquo;first cut&rdquo; at a protocol that would let users at any host use the file system of every cooperating host. The retrieve, store, append, delete, rename, lookup and execute requests on this page are the direct forebears of the commands an FTP client still sends today.</p>

<h2>How a transaction is laid out</h2>
<p>The protocol is transaction-oriented. A transaction has three fields: a <strong>descriptor</strong>, then variable length (including zero) <strong>data</strong> and <strong>filler</strong>. The total length of a transaction is <code>(72 + data + filler)</code> bits. The descriptor is</p>
<p><code>&lt;code 24 bits&gt;&lt;filler count 8 bits&gt;&lt;NUL 8 bits&gt;&lt;data count 24 bits&gt;&lt;NUL 8 bits&gt;</code></p>
<p>This lab adds those declared widths up rather than hardcoding the answer, then checks the sum against the figure the RFC states. Computed descriptor width: <strong>{{.DescriptorBitsComputed}} bits</strong> &mdash; {{if .DescriptorBitsAsStated}}matches the 72 bits RFC 114 section III.1B states{{else}}<span class="bad">does not match the 72 bits RFC 114 section III.1B states</span>{{end}}.</p>
<table><thead><tr><th scope="col">Descriptor field</th><th scope="col">Bit offset</th><th scope="col">Bit width</th></tr></thead><tbody>
{{range .DescriptorFields}}<tr><td>{{.Name}}</td><td>{{.Offset}}</td><td>{{.Width}}</td></tr>
{{end}}</tbody></table>
<p>The <strong>code field is three 8-bit bytes</strong>: the first is the transaction type, the second the data type, the third an extension of the data type. The <strong>filler count</strong> is a binary count of the filler bits (not information) at the end of a transaction; the field is 8 bits wide, so the filler <strong>shall not exceed 255 bits</strong>. The <strong>data count</strong> is a binary count of the information bits in the data field, filler excluded; the field is 24 bits wide, so the data is <strong>limited to 2<sup>24</sup>&minus;1 bits</strong>.</p>
<p>The <strong>two NUL bytes are themselves fillers inside the descriptor</strong>. They carry no value and must be zero. They are there so the count information falls at convenient word boundaries for machines of different word lengths &mdash; and 72 bits was chosen because it is the least common multiple of 6, 8, 9, 18, 24 and 30, the byte sizes in common use on ARPA network hosts.</p>
<p>RFC 114 defines <strong>network ASCII as 7-bit ASCII in an 8-bit field with the leftmost bit zero</strong>. That matches the convention in <code>cmd/interrupt103</code> (RFC 103) and is the <em>opposite</em> of the local MIT&ndash;Multics agreement modelled in <code>cmd/netascii89</code> (RFC 89), which set the high bit instead.</p>

<h2>Transaction types</h2>
<p>Decoded from the table in section III.2A. Rows marked in brown disagree with themselves in the source; see the note on each.</p>
<table><thead><tr><th scope="col">Transaction type</th><th scope="col">Category</th><th scope="col">ASCII</th><th scope="col">Octal</th><th scope="col">Hex</th><th scope="col">Data field</th></tr></thead><tbody>
{{range .TypeTable}}<tr{{if .Note}} class="note"{{end}}><td>{{.Name}}</td><td>{{.Category}}</td><td><code>{{.Glyph}}</code></td><td>{{.Octal}}</td><td>{{.Hex}}</td><td>{{if .Shape}}<code>{{.Shape}}</code>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
{{range .TypeTable}}{{if .Note}}<p class="note"><strong>{{.Name}}:</strong> {{.Note}}.</p>
{{end}}{{end}}
<p>The <code>part_of_file</code> row is a genuine defect in the published document, not a transcription this lab introduced: the glyph column and the numeric columns cannot both be right. <strong>This lab implements the numeric codes</strong> &mdash; octal 054, hex 2C, the comma &mdash; because two of the three printed columns agree on that value and the numeric codes are what an encoder would put on the wire. An implementer who chose the apostrophe instead would be equally defensible, and would not interoperate with this one.</p>

<h2>Results</h2>
<p>Transactions: <strong>{{len .Transactions}}</strong> &middot; with findings: <strong>{{.Findings}}</strong> &middot; total data bits: <strong>{{.TotalDataBits}}</strong> &middot; total filler bits: <strong>{{.TotalFillerBits}}</strong> &middot; total bits: <strong>{{.TotalBits}}</strong></p>
{{range .Transactions}}<article><h3>{{.Name}}</h3>
<p>Transaction type <code>{{.Type.Glyph}}</code> (octal {{.Type.Octal}}, hex {{.Type.Hex}}) decodes to <strong>{{.Type.Name}}</strong>, a {{.Type.Category}} &middot; data type {{.DataTypeGlyph}} &middot; extension {{.ExtensionGlyph}}</p>
<p>Descriptor {{.DescriptorBits}} bits + data {{.DataBits}} bits + filler {{.FillerBits}} bits = <strong>{{.TotalBits}} bits</strong>{{if .ShapeExpected}} &middot; expected data field: <code>{{.ShapeExpected}}</code>{{end}} &middot; {{if .Clean}}<strong>no findings</strong>{{else}}<strong class="bad">{{len .Findings}} finding(s)</strong>{{end}}</p>
{{if .Findings}}<ul>{{range .Findings}}<li class="bad">{{.}}</li>{{end}}</ul>{{end}}
<table><thead><tr><th scope="col">Field</th><th scope="col">Bit offset</th><th scope="col">Bit width</th></tr></thead><tbody>
{{range .Fields}}<tr><td>{{.Name}}</td><td>{{.Offset}}</td><td>{{.Width}}</td></tr>
{{end}}</tbody></table></article>
{{end}}
<p>This lab encodes and decodes descriptors on paper. There is no NCP, no connection is ever opened, and no file is transferred: the data field is a declared bit count, not bytes this program reads or writes. The access control, file attribute, heading, error recovery and initial connection material of RFC 114 is out of scope. Data field shapes are checked only for the request types the RFC gives a syntax for.</p>
<p>Static saved Go output, not a live backend. Run the CLI for your own input.</p>
<p>Historical document, not a production protocol recommendation.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc114.txt">Official RFC 114</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
