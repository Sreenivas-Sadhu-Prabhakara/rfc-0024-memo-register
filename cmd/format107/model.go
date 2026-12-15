package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 107 section II fixes the message format. A connection carries a byte
// stream whose byte size S is declared in the STR that created it, repeated in
// every message, and constant for the connection's life, with 1 <= S <= 255.
// The fields run: a 32 bit leader, M1 (8 bits, zero), S (8 bits), C (16 bits,
// the text byte count), M2 (8 bits, zero), the text of C bytes each S bits
// wide, then M3 (zero or more zero bits, which may fill the message out to a
// word boundary), then padding.
//
// The RFC states that the text field starts 72 bits after the start of the
// message. This lab adds the fixed field widths up to reach that offset and
// then asserts the sum is 72, so the layout checks itself rather than trusting
// a constant typed in by hand.
const (
	leaderBits = 32
	m1Bits     = 8
	sBits      = 8
	cBits      = 16
	m2Bits     = 8

	// RFC 107 section II: the text field starts 72 bits in.
	statedTextOffset = 72

	minByteSize = 1     // 1 <= S
	maxByteSize = 255   // S <= 255, and S is an 8 bit field
	maxCount    = 65535 // C is a 16 bit field
	maxWordBits = 256   // this lab's own bound on a host word size
	// Byte size and byte count are read as 16 bit quantities before the RFC
	// range checks run, so the C x S product is at most 65535*65535 < 2^32.
	// All bit arithmetic below is int64, which that cannot overflow.
	maxDeclared  = 65535
	maxMessages  = 20
	maxNameBytes = 100
)

// Field is one laid-out field of a message, in bits.
type Field struct {
	Name   string `json:"name"`
	Offset int64  `json:"bit_offset"`
	Width  int64  `json:"bit_width"`
}

// Message is one message presented against the connection's format.
type Message struct {
	Name string `json:"name"`
	// ByteSize is the S the message carries; it must match the STR byte size.
	ByteSize int `json:"byte_size"`
	// ByteCount is C, the number of text bytes the message claims.
	ByteCount int `json:"byte_count"`
	// TextBytes is how many text bytes were actually supplied; it must agree
	// with C.
	TextBytes int `json:"text_bytes_supplied"`
	M1        int `json:"m1"`
	M2        int `json:"m2"`
	// M3Bits is how many M3 bits the message carries, M3Value their value.
	M3Bits  int `json:"m3_bits"`
	M3Value int `json:"m3_value"`
}

// Scenario is a connection declaration plus the messages laid out against it.
type Scenario struct {
	// STRByteSize is the byte size S declared in the STR that created the
	// connection. No STR is sent and no connection is opened.
	STRByteSize int `json:"str_byte_size"`
	// WordBits is the host word size M3 may fill out to.
	WordBits int       `json:"word_bits"`
	Messages []Message `json:"messages"`
}

type MessageReport struct {
	Name     string `json:"name"`
	ByteSize int    `json:"byte_size"`
	// ByteCount is C. Zero is legal: RFC 107 says a zero C serves no purpose
	// but is explicitly permitted, and still uses up resource allocation.
	ByteCount      int     `json:"byte_count"`
	Fields         []Field `json:"fields"`
	TextOffset     int64   `json:"text_bit_offset"`
	TextOffsetIs72 bool    `json:"text_offset_is_72"`
	TextBits       int64   `json:"text_bits"`
	// FlowControlBits is C x S. RFC 107 section V counts only the text; the
	// leader and the other fixed-format fields are not counted.
	FlowControlBits   int64    `json:"flow_control_bits"`
	TotalBits         int64    `json:"total_message_bits"`
	TextBytesSupplied int      `json:"text_bytes_supplied"`
	M3Bits            int      `json:"m3_bits"`
	M3Needed          int64    `json:"m3_bits_to_word_boundary"`
	WordAligned       bool     `json:"word_aligned"`
	SizeInRange       bool     `json:"byte_size_in_range"`
	SizeMatchesSTR    bool     `json:"byte_size_matches_str"`
	Violations        []string `json:"violations,omitempty"`
	Conforming        bool     `json:"conforming"`
}

type Report struct {
	STRByteSize          int             `json:"str_byte_size"`
	WordBits             int             `json:"word_bits"`
	TextOffsetComputed   int64           `json:"computed_text_bit_offset"`
	TextOffsetAsStated   bool            `json:"computed_text_offset_matches_rfc"`
	Messages             []MessageReport `json:"messages"`
	TotalFlowControlBits int64           `json:"total_flow_control_bits"`
	Conforming           int             `json:"conforming_messages"`
}

// layout places the fixed-format fields in order and returns them with the bit
// offset just past the last one, which is where the text begins.
func layout() ([]Field, int64) {
	widths := []Field{
		{Name: "leader", Width: leaderBits},
		{Name: "M1", Width: m1Bits},
		{Name: "S (byte size)", Width: sBits},
		{Name: "C (byte count)", Width: cBits},
		{Name: "M2", Width: m2Bits},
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

func plan(s Scenario) (Report, error) {
	fixed, textOffset := layout()
	r := Report{
		STRByteSize:        s.STRByteSize,
		WordBits:           s.WordBits,
		TextOffsetComputed: textOffset,
		TextOffsetAsStated: textOffset == statedTextOffset,
		Messages:           []MessageReport{},
	}
	if len(s.Messages) == 0 {
		return Report{}, fmt.Errorf("provide at least one message")
	}
	if len(s.Messages) > maxMessages {
		return Report{}, fmt.Errorf("provide at most %d messages, got %d", maxMessages, len(s.Messages))
	}
	if s.STRByteSize < minByteSize || s.STRByteSize > maxByteSize {
		return Report{}, fmt.Errorf("connection STR byte size %d is outside RFC 107's 1..255", s.STRByteSize)
	}
	if s.WordBits < 1 || s.WordBits > maxWordBits {
		return Report{}, fmt.Errorf("word size %d is outside this lab's 1..%d bits", s.WordBits, maxWordBits)
	}
	for i, m := range s.Messages {
		if strings.TrimSpace(m.Name) == "" || len(m.Name) > maxNameBytes {
			return Report{}, fmt.Errorf("message %d needs a name of 1..%d bytes", i+1, maxNameBytes)
		}
		if m.ByteCount < 0 || m.ByteCount > maxCount {
			return Report{}, fmt.Errorf("message %q: byte count %d is outside 0..%d, and C is a 16 bit field", m.Name, m.ByteCount, maxCount)
		}
		if m.TextBytes < 0 {
			return Report{}, fmt.Errorf("message %q: supplied text byte count %d is negative", m.Name, m.TextBytes)
		}
		if m.M3Bits < 0 {
			return Report{}, fmt.Errorf("message %q: M3 bit count %d is negative", m.Name, m.M3Bits)
		}
		if m.ByteSize < 0 || m.ByteSize > maxDeclared || m.M3Bits > maxDeclared {
			return Report{}, fmt.Errorf("message %q: declared byte size or M3 width is too large to represent", m.Name)
		}
		r.Messages = append(r.Messages, inspect(s, m, fixed, textOffset))
		r.TotalFlowControlBits += r.Messages[len(r.Messages)-1].FlowControlBits
		if r.Messages[len(r.Messages)-1].Conforming {
			r.Conforming++
		}
	}
	return r, nil
}

// inspect lays one message out and records its violations. A message that
// breaks the format is reported, not an error: the generator still exits zero
// so the committed sample can show a rejection.
func inspect(s Scenario, m Message, fixed []Field, textOffset int64) MessageReport {
	out := MessageReport{
		Name:              m.Name,
		ByteSize:          m.ByteSize,
		ByteCount:         m.ByteCount,
		TextOffset:        textOffset,
		TextOffsetIs72:    textOffset == statedTextOffset,
		TextBytesSupplied: m.TextBytes,
		M3Bits:            m.M3Bits,
		SizeInRange:       m.ByteSize >= minByteSize && m.ByteSize <= maxByteSize,
		SizeMatchesSTR:    m.ByteSize == s.STRByteSize,
	}
	// C <= 65535 and S <= 65535 were checked in plan(), so this product is
	// below 2^32 and cannot overflow int64.
	out.FlowControlBits = int64(m.ByteCount) * int64(m.ByteSize)
	out.TextBits = out.FlowControlBits
	textEnd := textOffset + out.TextBits
	out.M3Needed = (int64(s.WordBits) - textEnd%int64(s.WordBits)) % int64(s.WordBits)
	out.TotalBits = textEnd + int64(m.M3Bits)
	out.WordAligned = out.TotalBits%int64(s.WordBits) == 0

	out.Fields = append(out.Fields, fixed...)
	out.Fields = append(out.Fields,
		Field{Name: "text", Offset: textOffset, Width: out.TextBits},
		Field{Name: "M3", Offset: textEnd, Width: int64(m.M3Bits)},
	)

	if !out.TextOffsetIs72 {
		out.Violations = append(out.Violations, fmt.Sprintf("the fixed fields add up to %d bits, but RFC 107 puts the text at %d", textOffset, statedTextOffset))
	}
	if !out.SizeInRange {
		out.Violations = append(out.Violations, fmt.Sprintf("byte size %d is outside RFC 107's 1 <= S <= 255", m.ByteSize))
	}
	if !out.SizeMatchesSTR {
		out.Violations = append(out.Violations, fmt.Sprintf("byte size %d does not match the %d declared in the STR, and S is constant for the life of the connection", m.ByteSize, s.STRByteSize))
	}
	if m.M1 != 0 {
		out.Violations = append(out.Violations, fmt.Sprintf("M1 is %d; it must contain zero", m.M1))
	}
	if m.M2 != 0 {
		out.Violations = append(out.Violations, fmt.Sprintf("M2 is %d; it must contain zero", m.M2))
	}
	if m.M3Value != 0 {
		out.Violations = append(out.Violations, fmt.Sprintf("M3 is %d; its bits must all be zero", m.M3Value))
	}
	if m.TextBytes != m.ByteCount {
		out.Violations = append(out.Violations, fmt.Sprintf("%d text bytes were supplied but C says %d", m.TextBytes, m.ByteCount))
	}
	out.Conforming = len(out.Violations) == 0
	return out
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 107 &middot; Host-host message format layout checker</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{color:#8b1a1a}</style>
<h1>RFC 107 &middot; Host-host message format layout checker</h1>
<p>The Host-Host Protocol Glitch Cleaning Committee met at UCLA on 8 and 9 March 1971. Before it, a connection was a stream of bits. After it, a connection is a stream of <em>bytes</em>, and the byte size <code>S</code> is declared in the STR command that creates the connection, repeated in every message on it, and constant for that connection's whole life, within <code>1 &lt;= S &lt;= 255</code>. This lab takes a connection declaration and some messages, lays each message out field by field, and says which ones conform.</p>
<p><strong>RFC 107 entirely supersedes RFC 102</strong>, the output of the committee's first meeting, and is an official modification of Document&nbsp;#1. This repository has a lab for RFC 102 at <code>cmd/glitch102</code>; read it as the superseded draft of what you see here, not as a parallel rule set. RFC 107 section III also <strong>removes the notion of message data types</strong>: no data type is defined at the second level at all, and third-level protocols may define one but cannot synchronise it on message boundaries. The data types that <code>cmd/datatype93</code> is about are therefore gone from the format this page checks.</p>
<h2>The message format</h2>
<p>Every message opens with the same five fixed fields, so the text always begins at the same place. This lab adds those widths up rather than hardcoding the answer, and then checks the sum against the figure RFC 107 states.</p>
<table><thead><tr><th scope="col">Field</th><th scope="col">Bit offset</th><th scope="col">Width</th><th scope="col">Must contain</th></tr></thead><tbody>
<tr><td>leader</td><td>0</td><td>32</td><td>&mdash;</td></tr>
<tr><td>M1</td><td>32</td><td>8</td><td>zero</td></tr>
<tr><td>S (byte size)</td><td>40</td><td>8</td><td>the STR's byte size, 1..255</td></tr>
<tr><td>C (byte count)</td><td>48</td><td>16</td><td>the number of text bytes</td></tr>
<tr><td>M2</td><td>64</td><td>8</td><td>zero</td></tr>
<tr><td>text</td><td>{{.TextOffsetComputed}}</td><td>C &times; S</td><td>C bytes, each S bits wide</td></tr>
<tr><td>M3</td><td>72 + C &times; S</td><td>zero or more</td><td>all zero; may fill out to a word boundary</td></tr>
<tr><td>padding</td><td>after M3</td><td>&mdash;</td><td>a one followed by zeroes</td></tr>
</tbody></table>
<p>Computed text offset: <strong>{{.TextOffsetComputed}} bits</strong> &mdash; {{if .TextOffsetAsStated}}matches the 72 bits RFC 107 states{{else}}<span class="bad">does not match the 72 bits RFC 107 states</span>{{end}}.</p>
<p>Two rules catch people out. A <strong>zero value in C is legal</strong>: RFC 107 says it serves no purpose but is explicitly permitted, has no meaning, and still uses up resource allocation, so this lab accepts it rather than rejecting it. And for <strong>flow control</strong> the length of a message is <code>C &times; S</code> only &mdash; the leader and the other fixed-format fields are not counted against the bit allocation.</p>
<h2>Connection</h2>
<p>STR byte size: <strong>{{.STRByteSize}}</strong> &middot; word size for M3 alignment: <strong>{{.WordBits}} bits</strong> &middot; messages: <strong>{{len .Messages}}</strong> &middot; conforming: <strong>{{.Conforming}}</strong> &middot; total flow-control bits: <strong>{{.TotalFlowControlBits}}</strong></p>
{{range .Messages}}<article><h3>{{.Name}}</h3>
<p>S {{.ByteSize}} &middot; C {{.ByteCount}} &middot; text bytes supplied {{.TextBytesSupplied}} &middot; flow-control bits (C &times; S) {{.FlowControlBits}} &middot; total message length {{.TotalBits}} bits &middot; {{if .Conforming}}<strong>conforms</strong>{{else}}<strong class="bad">rejected</strong>{{end}}</p>
<p>Text starts at bit {{.TextOffset}}{{if .TextOffsetIs72}} (72, as stated){{end}} &middot; M3 carries {{.M3Bits}} bits, {{.M3Needed}} needed to reach the next {{$.WordBits}} bit word boundary &middot; {{if .WordAligned}}word aligned{{else}}not word aligned{{end}}</p>
{{if .Violations}}<ul>{{range .Violations}}<li class="bad">{{.}}</li>{{end}}</ul>{{end}}
<table><thead><tr><th scope="col">Field</th><th scope="col">Bit offset</th><th scope="col">Bit width</th></tr></thead><tbody>
{{range .Fields}}<tr><td>{{.Name}}</td><td>{{.Offset}}</td><td>{{.Width}}</td></tr>
{{end}}</tbody></table></article>
{{end}}
<p>This lab validates and lays out messages on paper. There is no NCP, no connection is ever opened, and the STR byte size is an input declaration rather than a command this program sends or receives. It checks a layout; it moves no data.</p>
<p>Static saved Go output, not a live backend. Run the CLI for your own input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc107.txt">Official RFC 107</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
