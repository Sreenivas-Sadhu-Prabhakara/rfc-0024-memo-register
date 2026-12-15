package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"html/template"
	"strings"
)

type Message struct {
	Name   string `json:"name"`
	Octets string `json:"octets"`
	Claim  string `json:"claimed_reading"`
}
type Scenario struct {
	Messages []Message `json:"messages"`
}
type Reading struct {
	Reading        string   `json:"reading"`
	Expected       int      `json:"expected_octets"`
	LengthExact    bool     `json:"length_exact"`
	Trailing       int      `json:"trailing_octets"`
	Decodable      bool     `json:"decodable"`
	Socket         *uint32  `json:"socket,omitempty"`
	SocketEven     *bool    `json:"socket_even,omitempty"`
	Code           *uint8   `json:"data_type_code,omitempty"`
	CodeZero       *bool    `json:"data_type_code_is_zero,omitempty"`
	SelfConsistent bool     `json:"self_consistent"`
	Findings       []string `json:"findings"`
}
type Result struct {
	Name        string    `json:"name"`
	Octets      string    `json:"octets"`
	Spaced      string    `json:"octets_spaced"`
	Count       int       `json:"octet_count"`
	Claim       string    `json:"claimed_reading"`
	Readings    []Reading `json:"readings"`
	Consistent  []string  `json:"self_consistent_readings"`
	Ambiguous   bool      `json:"ambiguous"`
	Prescribed  string    `json:"rfc93_prescribes"`
	ClaimAgrees bool      `json:"claim_agrees_with_rfc93"`
	ClaimNote   string    `json:"claim_note"`
	Verdict     string    `json:"verdict"`
}
type Report struct {
	Results []Result `json:"results"`
}

// RFC 93 recommends RFC 66 and RFC 80 be amended to the typed reading.
const prescribed = "typed"

const maxOctets = 16

// A reading is a data type code prefix of this many octets, then the 32-bit number.
var readings = []struct {
	Name   string
	Prefix int
}{{"bare-32", 0}, {"typed", 1}}

func octetText(n int) string {
	if n == 1 {
		return "1 octet"
	}
	return fmt.Sprintf("%d octets", n)
}

func known(name string) bool {
	for _, r := range readings {
		if r.Name == name {
			return true
		}
	}
	return false
}

func (r Reading) SocketText() string {
	if r.Socket == nil {
		return "not recoverable"
	}
	return fmt.Sprintf("%d (0x%08x)", *r.Socket, *r.Socket)
}
func (r Reading) ParityText() string {
	if r.SocketEven == nil {
		return "unavailable"
	}
	if *r.SocketEven {
		return "even, as the ICP requires"
	}
	return "odd, which the ICP forbids"
}
func (r Reading) CodeText() string {
	if r.Code == nil {
		return "no data type code in this reading"
	}
	if *r.CodeZero {
		return "0x00, the only code currently defined"
	}
	return fmt.Sprintf("0x%02x, not the only defined code, zero", *r.Code)
}
func (r Reading) LengthText() string {
	if r.LengthExact {
		return fmt.Sprintf("%s, exactly as this reading requires", octetText(r.Expected))
	}
	if !r.Decodable {
		return fmt.Sprintf("too short: this reading needs %s", octetText(r.Expected))
	}
	return fmt.Sprintf("wrong length: this reading needs %s, leaving %s unaccounted for", octetText(r.Expected), octetText(r.Trailing))
}
func (r Reading) FindingsText() string {
	if len(r.Findings) == 0 {
		return "none"
	}
	return strings.Join(r.Findings, "; ")
}
func (r Result) ConsistentText() string {
	if len(r.Consistent) == 0 {
		return "none"
	}
	return strings.Join(r.Consistent, ", ")
}

func decode(name string, prefix int, octets []byte) Reading {
	expected := prefix + 4
	r := Reading{
		Reading: name, Expected: expected,
		LengthExact: len(octets) == expected, Decodable: len(octets) >= expected,
		Findings: []string{},
	}
	if r.Decodable {
		r.Trailing = len(octets) - expected
	}
	if !r.Decodable {
		r.Findings = append(r.Findings, fmt.Sprintf("%s is too short for the %s reading, which needs exactly %d", octetText(len(octets)), name, expected))
		return r
	}
	if !r.LengthExact {
		r.Findings = append(r.Findings, fmt.Sprintf("%s is the wrong length for the %s reading, which needs exactly %d, leaving %s unaccounted for", octetText(len(octets)), name, expected, octetText(r.Trailing)))
	}
	socket := binary.BigEndian.Uint32(octets[prefix : prefix+4])
	even := socket%2 == 0
	r.Socket, r.SocketEven = &socket, &even
	if !even {
		r.Findings = append(r.Findings, fmt.Sprintf("socket %d is odd; the ICP calls for exactly an even 32 bit number", socket))
	}
	zero := true
	if prefix == 1 {
		code := octets[0]
		zero = code == 0
		r.Code, r.CodeZero = &code, &zero
		if !zero {
			r.Findings = append(r.Findings, fmt.Sprintf("data type code 0x%02x is not zero, the only code currently defined", code))
		}
	}
	r.SelfConsistent = even && zero
	return r
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Messages) < 1 || len(s.Messages) > 20 {
		return r, fmt.Errorf("expected 1..20 messages")
	}
	seen := map[string]bool{}
	for _, m := range s.Messages {
		if m.Name == "" || strings.TrimSpace(m.Name) != m.Name || len(m.Name) > 100 || seen[m.Name] {
			return Report{}, fmt.Errorf("message names must be unique, trimmed and 1..100 bytes")
		}
		seen[m.Name] = true
		if !known(m.Claim) {
			return Report{}, fmt.Errorf("message %q: unknown claimed reading %q; accepted: bare-32, typed", m.Name, m.Claim)
		}
		if m.Octets == "" {
			return Report{}, fmt.Errorf("message %q: octet string is empty", m.Name)
		}
		octets, err := hex.DecodeString(m.Octets)
		if err != nil {
			return Report{}, fmt.Errorf("message %q: malformed hex octets %q: %w", m.Name, m.Octets, err)
		}
		if len(octets) > maxOctets {
			return Report{}, fmt.Errorf("message %q: %d octets exceeds the %d-octet limit", m.Name, len(octets), maxOctets)
		}
		row := Result{
			Name: m.Name, Octets: m.Octets, Count: len(octets), Claim: m.Claim,
			Spaced:     strings.ToUpper(fmt.Sprintf("% x", octets)),
			Readings:   []Reading{},
			Consistent: []string{},
			Prescribed: prescribed, ClaimAgrees: m.Claim == prescribed,
		}
		for _, reading := range readings {
			got := decode(reading.Name, reading.Prefix, octets)
			row.Readings = append(row.Readings, got)
			if got.SelfConsistent {
				row.Consistent = append(row.Consistent, reading.Name)
			}
		}
		row.Ambiguous = len(row.Consistent) == len(readings)
		switch {
		case row.Ambiguous:
			row.Verdict = fmt.Sprintf("ambiguous: these octets yield a legal even socket under both readings, %d under bare-32 and %d under typed", *row.Readings[0].Socket, *row.Readings[1].Socket)
		case len(row.Consistent) == 1:
			row.Verdict = fmt.Sprintf("unambiguous: only the %s reading is self-consistent", row.Consistent[0])
		default:
			row.Verdict = "no reading is self-consistent; these octets are not a legal ICP socket message either way"
		}
		if row.ClaimAgrees {
			row.ClaimNote = fmt.Sprintf("the sender claims the %s reading, which is the reading RFC 93 recommends RFC 66 and RFC 80 be amended to require", m.Claim)
		} else {
			row.ClaimNote = fmt.Sprintf("the sender claims the %s reading; RFC 93 recommends the %s reading, so the claim disagrees with RFC 93", m.Claim, prescribed)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 93 &middot; Initial Connection Protocol message framing</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df;vertical-align:top}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}p.warn{background:#fff3cd;border:1px solid #d9b441;padding:.8rem}code{background:#e6edf4;padding:0 .2rem}</style>
<h1>RFC 93 &middot; Initial Connection Protocol message framing</h1>
<p class="warn"><strong>RFC 93 updates RFC 66 and RFC 80.</strong> A. McKenzie of BBN wrote this one-page correction in January 1971. Status UNKNOWN, stream Legacy; it is not obsoleted and is not itself updated, and no errata are listed. It is a historical document, not a current protocol recommendation.</p>
<h2>The ambiguity, in plain language</h2>
<p>In the Initial Connection Protocol, a program that wants a service calls socket number 1 of the serving process. The server answers over that connection with the socket number it has set aside for the caller. RFC 66 and RFC 80 both describe what comes back as <em>exactly an even 32 bit number</em> &mdash; four octets, nothing else said.</p>
<p>The problem is what the receiver should do with the very first octet it sees. The Host-Host Protocol, Document No. 1, provides for an eight-bit <em>message data type</em> code at the front of a message, but it does not plainly insist on one. So two honest implementers could read the same specification two ways: one sends four octets and nothing more, and the other sends five &mdash; a type code, then the four. A receiver built for one reading and a sender built for the other do not interoperate, and nothing in either RFC says which is right.</p>
<p>Only one ICP had been written up in the Network Working Group literature at the time, UCSB's in RFC 74. Its implementers read the Host-Host Protocol as demanding the code, and so transmit a code of zero. Steve Crocker confirmed in private communication that the Host-Host Protocol was intended to require a data type code. RFC 93 therefore recommends that RFC 66 and RFC 80 be amended to show the even 32 bit number preceded by a message data type code of zero, zero being the only code currently defined.</p>
<h2>What this tool does</h2>
<p>Each named message below is a string of octets and a claim about which reading its sender believes in. The tool decodes the octets under <strong>both</strong> readings and reports, for each: whether the length is right (four octets bare, five typed), the socket number that reading recovers, whether that number is even as the ICP requires, and whether the leading octet is zero, the only defined code. The 32-bit number is read most significant octet first.</p>
<p>A reading is called <em>self-consistent</em> when it recovers a complete, even 32-bit socket and &mdash; under the typed reading &mdash; a data type code of zero. Trailing octets it cannot account for are reported as a wrong length but do not by themselves break the reading, because a receiver implementing it stops once it has its number. That tolerance is what lets a message be legal under both readings at once, which is exactly the hazard RFC 93 closes.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Octets: <code>{{.Spaced}}</code> ({{.Count}} octets) &middot; Sender claims: {{.Claim}} &middot; RFC 93 prescribes: {{.Prescribed}}</p>
<p>Verdict: <strong>{{.Verdict}}</strong></p>
<p>Self-consistent readings: {{.ConsistentText}} &middot; Ambiguous: {{.Ambiguous}} &middot; Claim agrees with RFC 93: {{.ClaimAgrees}}</p>
<p>{{.ClaimNote}}.</p>
<table><thead><tr><th>Reading</th><th>Length</th><th>Socket recovered</th><th>Parity</th><th>Leading octet</th><th>Self-consistent</th><th>Findings</th></tr></thead><tbody>
{{range .Readings}}<tr><td>{{.Reading}}</td><td>{{.LengthText}}</td><td>{{.SocketText}}</td><td>{{.ParityText}}</td><td>{{.CodeText}}</td><td>{{.SelfConsistent}}</td><td>{{.FindingsText}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>A message that is odd, mis-typed, the wrong length or ambiguous is a finding here, not a tool error. Malformed input &mdash; no messages, more than twenty, a blank name, non-hex or an odd number of hex digits, an empty octet string, more than sixteen octets, or a claimed reading other than bare-32 or typed &mdash; exits nonzero instead.</p>
<p>Framing only. The Network Control Program, Host-Host Protocol Document No. 1, link assignment and the ICP message sequence itself are not implemented; the socket-pair and sequence rules of RFC 80 are covered separately by this repository's RFC 80 lab. Zero is the only data type code RFC 93 reports as defined, so no other code is given a meaning here &mdash; a non-zero leading octet is only reported as not being that code. The sample octets are illustrative, not a historical capture. Educational model, not historical compliance.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc93.txt">Official RFC 93</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
