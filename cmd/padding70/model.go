package main

import (
	"fmt"
	"html/template"
	"math/bits"
	"strings"
)

// RFC 70 observes that the padding on a message is a string of the form 10*:
// a single 1 bit followed by zeros. Finding the position of that 1 bit is the
// "unpleasant coding task" the note sets out to improve on. Its arithmetic
// answer, under two's complement, is that W AND -W isolates the low-order 1
// bit while W AND W-1 removes it.
//
// This lab keeps the exercise the pre-upgrade lab computed: the isolation
// W AND -W, written on unsigned words as w & (^w + 1), rejecting a zero word
// as RFC 70 does when it says "let W be a non-zero word". The note's other
// method for locating the bit once isolated, division by a good divisor p
// with a mod(2^k, p) lookup table, is not implemented.

// wordBits is the width low() works in. RFC 70 is written for an arbitrary
// word length n; this lab fixes n at 64.
const wordBits = 64

// Case is one named word to isolate the low-order 1 bit of.
type Case struct {
	Name string `json:"name"`
	Word uint64 `json:"word"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name string `json:"name"`
	Word uint64 `json:"word"`
	// LowBit is the preserved computation: W AND -W, the low-order 1 bit on
	// its own.
	LowBit uint64 `json:"low_bit"`
	// BitIndex is k in RFC 70's diagram x....x10....0, counting from the low
	// end, and so also the word's trailing-zero count and the number of pad
	// zeros that follow the marker.
	BitIndex int `json:"bit_index"`
	// Cleared is RFC 70's other form, W AND W-1: the word with the low-order
	// 1 bit removed.
	Cleared uint64 `json:"cleared"`
	// DataBits is n-k-1, the width of the x....x field above the marker.
	DataBits int    `json:"data_bits"`
	Error    string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// low isolates the least-significant set bit of w. Preserved from the
// pre-upgrade lab unchanged: W AND -W, written without unary minus because w
// is unsigned.
func low(w uint64) (uint64, error) {
	if w == 0 {
		return 0, fmt.Errorf("zero word: RFC 70 isolates the low-order bit of a non-zero word only")
	}
	return w & (^w + 1), nil
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed, overlong or duplicate name", i+1)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Word: c.Word}
		// A word the arithmetic refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		v, err := low(c.Word)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.LowBit = v
			row.BitIndex = bits.TrailingZeros64(v)
			row.Cleared = c.Word & (c.Word - 1)
			row.DataBits = wordBits - row.BitIndex - 1
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 70 &middot; Isolating the low-order bit of a padding string</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 70 &middot; Isolating the low-order bit of a padding string</h1>
<p>On 15 October 1970 S. Crocker of UCLA wrote that the padding on a message is a string of the form <code>10*</code>: one 1 bit followed by zeros. For a Host whose word length is 16, 32, 48 bits and so on, that string necessarily sits in the last word received from the Imp. For a Host whose word length is at least 16 bits but not a multiple of 16, the 1 bit falls in either the last word or the one before it &mdash; and if it falls in the one before it, the last word is all zero. Either way a receiving Host has to find which bit the 1 is, which Crocker calls an unpleasant coding task. The obvious method is to test the low-order bit and shift right while it is zero, one bit at a time.</p>
<p>The note's better method is arithmetic. Under two's complement, for a non-zero word <code>W</code> of the form <code>x....x10....0</code>, combining <code>W</code>, <code>W-1</code>, <code>-W</code> and the complement of <code>W</code> with AND, OR and exclusive OR yields useful forms: <code>W AND W-1</code> removes the low-order 1 bit, and <code>W AND -W</code> isolates it, leaving <code>0....010....0</code>. RFC 70 then turns to the separate question of naming the position of a bit already isolated &mdash; repeated shifting, floating normalization hardware such as the PDP-10's JFFO instruction, or division by a well-chosen divisor <code>p</code> with a <code>mod(2^k, p)</code> lookup table, which is what most of the note is about.</p>
<p>This lab implements the arithmetic isolation only. For each named case it computes <code>w &amp; (^w + 1)</code>, the <code>W AND -W</code> form written on unsigned 64 bit words, and reports the isolated bit, its index <code>k</code> counted from the low end (which is also the word's trailing-zero count and the number of pad zeros after the marker), the word with that bit removed by <code>W AND W-1</code>, and the width <code>n-k-1</code> of the <code>x....x</code> field above the marker for <code>n</code> = 64. A zero word is rejected: RFC 70's derivation assumes a non-zero <code>W</code>, and a word of all zeros has no low-order 1 bit to find.</p>
<table>
<thead><tr><th scope="col">Case</th><th scope="col">Word</th><th scope="col">Isolated low bit</th><th scope="col">Bit index k</th><th scope="col">Word with the bit removed</th><th scope="col">Data bits above the marker</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.Word}}</td>{{if .Error}}<td colspan="4">Rejected: {{.Error}}</td>{{else}}<td>{{.LowBit}}</td><td>{{.BitIndex}}</td><td>{{.Cleared}}</td><td>{{.DataBits}}</td>{{end}}</tr>
{{end}}</tbody>
</table>
<p>This is arithmetic only. It does not implement the division and table look-up method that fills most of RFC 70, does not compute R(p) or search for good divisors, does not read a real Imp message or strip its padding, and does not model a Host word length other than 64. Unsigned 64 bit arithmetic intentionally wraps, which is exactly what makes <code>^w + 1</code> the two's complement negation the note assumes. An educational reading of a 1970 design note, not standards compliance or a production recommendation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
