package main

import (
	"encoding/hex"
	"fmt"
	"html/template"
	"strings"
)

// RFC 66 is the original Initial Connection Protocol. A using process attaches
// a receive socket US and calls socket 1 in the serving Host. If the serving
// Host accepts, Crocker writes, "it will send exactly an even 32 bit number
// over the connection and close the connection. This even 32 bit number is the
// name of a receive socket in the serving Host. This socket and the next higher
// numbered socket are reserved for contact with the user." The note's own
// diagram calls that number SS and adds "Note that SS must be even."
//
// This lab validates that reply and nothing else: the serving Host's answer
// must be exactly four octets wide and even, and from it the lab derives the
// reserved partner socket SS+1.

// Case is one named server reply, given as hex octets.
type Case struct {
	Name  string `json:"name"`
	Reply string `json:"reply"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name string `json:"name"`
	// Reply is echoed exactly as supplied, so the page shows the bytes read.
	Reply   string `json:"reply"`
	Octets  int    `json:"octets"`
	Receive uint32 `json:"receive_socket"`
	Send    uint32 `json:"send_socket"`
	Pair    string `json:"reserved_pair"`
	Error   string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// sockets validates the serving Host's reply and derives the reserved pair.
// Because SS must be even, SS+1 can never wrap a 32-bit socket number.
func sockets(b []byte) (uint32, uint32, error) {
	if len(b) != 4 {
		return 0, 0, fmt.Errorf("require four bytes")
	}
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	if n%2 != 0 {
		return 0, 0, fmt.Errorf("require even receive socket")
	}
	return n, n + 1, nil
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
		row := Result{Name: c.Name, Reply: c.Reply}
		// A reply the validator refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		b, err := hex.DecodeString(strings.ReplaceAll(c.Reply, " ", ""))
		if err != nil {
			row.Error = fmt.Sprintf("reply is not hex octets: %v", err)
			r.Results = append(r.Results, row)
			continue
		}
		row.Octets = len(b)
		receive, send, err := sockets(b)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Receive, row.Send = receive, send
			row.Pair = fmt.Sprintf("%d and %d", receive, send)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 66 &middot; Initial Connection Protocol server-socket reply</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 66 &middot; Initial Connection Protocol server-socket reply</h1>
<p><strong>RFC 66 is superseded.</strong> It was updated by <strong>RFC 80</strong> and <strong>RFC 93</strong>, and then <strong>obsoleted by RFC 123</strong>. It is read here as a historical document, not as a protocol recommendation.</p>
<p>Steve Crocker wrote RFC 66 on 26 August 1970 to report back from a meeting at BBN on third level protocol. Its first half is the original Initial Connection Protocol, the dial-up sequence that puts a process at one site in touch with the logger at another. A using process attaches a receive socket <code>US</code> and asks for socket 1 in the serving Host. The serving Host may refuse with a <code>CLS</code>. If it accepts, Crocker writes, it "will send exactly an even 32 bit number over the connection and close the connection. This even 32 bit number is the name of a receive socket in the serving Host. This socket and the next higher numbered socket are reserved for contact with the user." The diagram names that number <code>SS</code> and adds: "Note that SS must be even." Both hosts then tear down the socket 1 connection and open the reserved pair in each direction. The note's second half, an initial network standard console of 7-bit ASCII in 8-bit fields, is outside this lab.</p>
<p>This lab is a validator for that one reply and nothing else. Each named case supplies the octets the serving Host sent, written as hex. The reply is accepted only if it is <strong>exactly four octets</strong> wide and the 32-bit number it carries, read most significant octet first, is <strong>even</strong>. From an accepted reply the lab derives the reserved partner socket <code>SS+1</code> and reports the pair. Because <code>SS</code> must be even, <code>SS+1</code> always fits in 32 bits, so the pair can never wrap.</p>
<table>
<thead><tr><th scope="col">Case</th><th scope="col">Reply octets</th><th scope="col">Octets</th><th scope="col">Receive socket SS</th><th scope="col">Send socket SS+1</th><th scope="col">Verdict</th></tr></thead>
<tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td><code>{{.Reply}}</code></td><td>{{.Octets}}</td><td>{{if .Error}}&mdash;{{else}}{{.Receive}}{{end}}</td><td>{{if .Error}}&mdash;{{else}}{{.Send}}{{end}}</td><td>{{if .Error}}<strong>Rejected:</strong> {{.Error}}{{else}}Reserved pair {{.Pair}}{{end}}</td></tr>
{{end}}</tbody>
</table>
<p>Socket zero is accepted: the check is width and parity, not allocation policy, and RFC 66 states no lower bound on <code>SS</code>. A five-octet reply is rejected here on width, even though a leading message data type code of zero is exactly the framing RFC 93 later prescribed; this lab deliberately reads RFC 66 as it was written in 1970.</p>
<p>Three later labs in this repository descend from this one and are not repeated here. <code>cmd/icp80</code> walks RFC 80's restatement and its shorter variant through the full message sequence. <code>cmd/datatype93</code> takes up the ambiguity RFC 93 closed, whether the even 32-bit number is preceded by a message data type code. <code>cmd/allocate79</code> works through the conflict RFC 79 reported in RFC 66's ordering, an <code>ALL</code> sent before the connection is open.</p>
<p>Nothing else in the protocol is modelled: no logger, no Network Control Program, no link numbers, no <code>RTS</code>/<code>STR</code>/<code>CLS</code>/<code>ALL</code> sequencing, no refusal path, no console encoding and no credentials. A malformed scenario envelope fails the run; a reply the validator refuses is reported in its own row so a rejection is visible here. An errata entry is listed for RFC 66; it is editorial, a spelling correction, and does not affect anything computed above.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
