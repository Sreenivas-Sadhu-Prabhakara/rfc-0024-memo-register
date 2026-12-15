package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 64 argues against marking. Marking suits the sending Host: the sending
// IMP pads the leader out to that Host's word length and marks the first bit
// of text with a 1, so text starts on a word boundary there. It does not suit
// a receiving Host of a different word length, which must detect the first 1
// after the leader and shift the whole message, and it puts useless bits on
// the wire. Elie's remedy is a counter to 32 in the Host-Imp interface: after
// the 32 bit leader the text simply begins at the receiving Host's next word
// boundary, and the padding is never transmitted.
//
// This lab keeps the exercise the pre-upgrade lab computed: given a leader
// width and a host word length, how many padding bits sit between the end of
// the leader and the first bit of text. All arithmetic is on uint32, which
// covers every word length and leader width the validation admits.

const (
	// maxWordBits is the host word length bound the pre-upgrade lab used.
	maxWordBits = 1024
	// maxLeaderBits keeps leader + padding well inside uint32.
	maxLeaderBits = 1 << 20
)

// Case is one named leader-into-host-word measurement.
type Case struct {
	Name       string `json:"name"`
	LeaderBits uint32 `json:"leader_bits"`
	WordBits   uint32 `json:"word_bits"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name       string `json:"name"`
	LeaderBits uint32 `json:"leader_bits"`
	WordBits   uint32 `json:"word_bits"`
	// PaddingBits is the preserved computation: bits wasted between the
	// leader and the first bit of text.
	PaddingBits uint32 `json:"padding_bits"`
	// TextStartBit is the zero-based bit offset the text begins at.
	TextStartBit uint32 `json:"text_start_bit"`
	// LeaderWords is how many whole host words the padded leader occupies.
	LeaderWords uint32 `json:"leader_words"`
	Error       string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// padding reports the bits between the end of a leader of bits width and the
// receiving host's next word boundary, for a host word length of word bits.
func padding(bits, word uint32) (uint32, error) {
	if word < 1 || word > maxWordBits {
		return 0, fmt.Errorf("host word length must be 1..%d bits, got %d", maxWordBits, word)
	}
	if bits > maxLeaderBits {
		return 0, fmt.Errorf("leader must be at most %d bits, got %d", maxLeaderBits, bits)
	}
	return (word - bits%word) % word, nil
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
		row := Result{Name: c.Name, LeaderBits: c.LeaderBits, WordBits: c.WordBits}
		// A case the arithmetic refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		p, err := padding(c.LeaderBits, c.WordBits)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.PaddingBits = p
			row.TextStartBit = c.LeaderBits + p
			row.LeaderWords = row.TextStartBit / c.WordBits
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 64 &middot; Leader padding at a host word boundary</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 64 &middot; Leader padding at a host word boundary</h1>
<p>In July 1970 M. Elie of UCLA asked the network to get rid of marking. Marking let the text of a message begin on a word boundary by padding out the last word of the leader and setting a single 1 bit in front of the text. That suited the sending Host. It did not suit a receiving Host with a different word length, which had to find the first 1 after the leader and then shift the whole message &mdash; about 12 microseconds per double word on UCLA's 32 bit Sigma 7, roughly 1.5 milliseconds for a full regular message, around a third of the cost of translating it into the local character code. The padding bits also went over the wire for nothing: a one character text from the Sigma 7 cost 112 transmitted bits to carry 8 bits of information.</p>
<p>Elie's remedy was a counter to 32 added to the Host-Imp interface at both ends. Once 32 bits of leader have passed, the interface forces a word-complete signal, the unused bits in the last leader word are never transmitted, and the text simply begins at the first bit of the receiving Host's next word.</p>
<p>This lab computes that boundary. For each named case it takes a leader width and a receiving host's word length and reports the padding bits between the end of the leader and the first bit of text, the bit offset the text starts at, and how many whole host words the padded leader occupies. The padding is <code>(word - leader mod word) mod word</code>, on unsigned 32 bit arithmetic. It is zero exactly when the leader already ends on a word boundary, as it does on the sending Sigma 7 itself.</p>
<table>
<thead><tr><th scope="col">Case</th><th scope="col">Leader bits</th><th scope="col">Host word bits</th><th scope="col">Padding bits</th><th scope="col">Text starts at bit</th><th scope="col">Leader words</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.LeaderBits}}</td><td>{{.WordBits}}</td>{{if .Error}}<td colspan="3">Rejected: {{.Error}}</td>{{else}}<td>{{.PaddingBits}}</td><td>{{.TextStartBit}}</td><td>{{.LeaderWords}}</td>{{end}}</tr>
{{end}}</tbody>
</table>
<p>This is arithmetic only. It does not build the interface counters Elie sketched, transmit any bits, decode a real leader, or benchmark the shifting cost the note measures on the Sigma 7, and it makes no claim to reproduce the wire diagrams on pages 5 and 6 of the archived text, which are not in the machine-readable version. An educational reading of a 1970 design note, not standards compliance or a production recommendation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
