package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 74 is White's October 1970 specification for reaching UCSB's On-Line
// System (OLS) across the network. Data arriving over the Input Connection is
// a stream of one-byte key codes passed straight to OLS, with two exceptions:
// the first byte is discarded as the Host-Host message type, and the second is
// not passed to OLS at all. The Interface examines that second byte as a
// declaration of which of the three classes of OLS output the user cannot
// process and therefore does not want relayed:
//
//	Bit 0 = 1: suppress all alphanumeric output.
//	Bit 1 = 1: suppress all curvilinear output.
//	Bit 2 = 1: suppress all special character output.
//	Bits 3-7:  not examined, should be zeros.
//
// Bytes are eight bits numbered 0-7 from the left, so bit 0 is the 0x80 place.
// Once made, the declaration prevails for the life of the connection. The note
// gives the teletype case as its example: a user capable of displaying only
// alphameric output "might specify x'60' and thereby suppress all else".
//
// This lab reads one declaration byte and reports, for each output class asked
// about, whether the Interface would relay that class over the Output
// Connection or suppress it locally.

// outputClasses names the three classes of OLS output, indexed by class number
// minus one. That index is also the suppression bit number for the class.
var outputClasses = []string{"alphanumeric", "curvilinear", "special character"}

// enabled is the preserved exercise: under this declaration byte, is output
// class 1..3 relayed? Bit 0 is the high-order bit, so class n tests 0x80>>(n-1).
func enabled(mask byte, class int) (bool, error) {
	if class < 1 || class > 3 {
		return false, fmt.Errorf("output class %d is not one of the three RFC 74 classes 1..3", class)
	}
	return mask&(byte(0x80)>>uint(class-1)) == 0, nil
}

// Case is one named declaration byte together with the output classes to
// evaluate against it. Byte is the second byte of the Input Connection, given
// as a decimal octet.
type Case struct {
	Name    string `json:"name"`
	Byte    int    `json:"byte"`
	Classes []int  `json:"classes"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Decision is the Interface's verdict for one output class.
type Decision struct {
	Class      int    `json:"class"`
	Output     string `json:"output"`
	Bit        int    `json:"bit"`
	Suppressed bool   `json:"suppressed"`
	Relayed    bool   `json:"relayed"`
}

type Result struct {
	Name string `json:"name"`
	Byte int    `json:"byte"`
	// Hex and Bits render the accepted declaration byte in the note's own
	// notation; they are empty when the case was refused.
	Hex  string `json:"hex,omitempty"`
	Bits string `json:"bits,omitempty"`
	// Unexamined holds bits 3-7, which RFC 74 says are not examined and should
	// be zeros. UnexaminedSet reports when they are not zeros.
	Unexamined    string     `json:"unexamined_bits,omitempty"`
	UnexaminedSet bool       `json:"unexamined_bits_set"`
	Decisions     []Decision `json:"decisions"`
	Relayed       int        `json:"relayed_classes"`
	Error         string     `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// decide evaluates one declaration byte against the requested output classes.
func decide(octet int, classes []int) ([]Decision, error) {
	if octet < 0 || octet > 255 {
		return nil, fmt.Errorf("declaration byte %d is not an octet in 0..255", octet)
	}
	if len(classes) < 1 || len(classes) > len(outputClasses) {
		return nil, fmt.Errorf("ask about between 1 and %d output classes, got %d", len(outputClasses), len(classes))
	}
	mask := byte(octet)
	seen := map[int]bool{}
	out := []Decision{}
	for _, class := range classes {
		if seen[class] {
			return nil, fmt.Errorf("output class %d is listed twice", class)
		}
		seen[class] = true
		relayed, err := enabled(mask, class)
		if err != nil {
			return nil, err
		}
		out = append(out, Decision{
			Class:      class,
			Output:     outputClasses[class-1],
			Bit:        class - 1,
			Suppressed: !relayed,
			Relayed:    relayed,
		})
	}
	return out, nil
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
		row := Result{Name: c.Name, Byte: c.Byte, Decisions: []Decision{}}
		// A refused case is reported in place rather than failing the run, so the
		// committed sample can show on the page what the validation rejects.
		decisions, err := decide(c.Byte, c.Classes)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Hex = fmt.Sprintf("x'%02X'", c.Byte)
			row.Bits = fmt.Sprintf("%08b", c.Byte)
			row.Unexamined = row.Bits[3:]
			row.UnexaminedSet = c.Byte&0x1f != 0
			row.Decisions = decisions
			for _, d := range decisions {
				if d.Relayed {
					row.Relayed++
				}
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 74 &middot; OLS output class suppression</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 74 &middot; OLS output class suppression</h1>
<p>RFC 74 tells programmers how to reach UCSB's On-Line System across the network. A user opens two connections to an intermediary process called the Interface. Key codes travel over the Input Connection and displays come back over the Output Connection. Nearly every byte the user sends is handed to OLS untouched, but the second one is not: the Interface keeps it as a declaration of which classes of output the user cannot cope with and therefore does not want sent at all.</p>
<p>OLS produces three classes of output: alphanumeric records, curvilinear records of X-Y coordinates, and special character records of short vector moves. Each gets one bit of the declaration byte, counting from the left, and setting a bit suppresses that class. Bits 3 to 7 are not examined and should be zeros. The declaration is made once and holds for the life of the connection, so a teletype user who can only print letters and digits sends <code>x'60'</code> &mdash; bits 1 and 2 set &mdash; and the Interface discards the curvilinear and special character output locally instead of pushing it across the network to be thrown away.</p>
<p>This lab takes one declaration byte per named case and reports, for each output class asked about, which bit governs it and whether the Interface would relay or suppress that class.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>
{{else}}<p>Declaration byte: <code>{{.Hex}}</code> &middot; decimal {{.Byte}} &middot; bits <code>{{.Bits}}</code> &middot; classes relayed: {{.Relayed}} of {{len .Decisions}} asked about</p>
<p>Bits 3-7 are <code>{{.Unexamined}}</code>{{if .UnexaminedSet}}, which RFC 74 says should be zeros; the Interface does not examine them, so they suppress nothing{{else}}, the zeros RFC 74 expects{{end}}.</p>
<table>
<thead><tr><th scope="col">Output class</th><th scope="col">OLS output</th><th scope="col">Suppression bit</th><th scope="col">Bit value</th><th scope="col">Interface relays it</th></tr></thead>
<tbody>
{{range .Decisions}}<tr><td>{{.Class}}</td><td>{{.Output}}</td><td>bit {{.Bit}}</td><td>{{if .Suppressed}}1 (suppress){{else}}0{{end}}</td><td>{{if .Relayed}}yes{{else}}no, suppressed locally{{end}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>This reads the declaration byte only. It does not log in to OLS, open sockets, send key codes, parse the variable-length output records, or render anything. The companion labs for <a href="https://www.rfc-editor.org/rfc/rfc86.txt">RFC 86</a> and <a href="https://www.rfc-editor.org/rfc/rfc94.txt">RFC 94</a> cover the later network graphics stream and the critique of it. This is an educational reading of a 1970 site-access note, not a protocol implementation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
