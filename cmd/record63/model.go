package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 63 is Cerf's belated report, dated 31 July 1970, of the Network Working
// Group meeting hosted at Lincoln Labs on 8 May 1970. Its second topic,
// "Records, Messages, and Format in HOST-HOST information exchange", produced
// three decisions:
//
//	a) Records may begin anywhere within a message.
//	b) The first 8 bits of a record are reserved for type information.
//	c) The first transmission on a connection starts a record.
//
// The meeting then permuted the type byte proposed in NWG/RFC #42 into six
// values. Types 4 and 5, YOUR Local and MY Local, are each "followed by
// another type byte". Type 0 means an arbitrarily long record follows and
// that no further type bytes will be present.
//
// This lab inspects one record: it reads the type byte off the front,
// consumes the second type byte a local type carries, and reports the
// remaining payload untouched.

// recordTypes holds the six agreed type names, indexed by type byte value.
var recordTypes = []string{"bits", "ascii8", "ebcdic", "ascii7", "your-local", "my-local"}

// Case is one named record presented to the inspector. Record holds the
// record's leading bytes as decimal octets, type byte first.
type Case struct {
	Name   string `json:"name"`
	Record []int  `json:"record"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// inspect is the preserved exercise: name the record type and return the
// payload that follows it, consuming a second type byte for a local type.
func inspect(b []byte) (string, []byte, error) {
	if len(b) == 0 {
		return "", nil, fmt.Errorf("missing type")
	}
	n := int(b[0])
	if n > 5 {
		return "", nil, fmt.Errorf("unknown type")
	}
	skip := 1
	if n >= 4 {
		if len(b) < 2 {
			return "", nil, fmt.Errorf("missing local type")
		}
		skip = 2
	}
	return recordTypes[n], append([]byte{}, b[skip:]...), nil
}

// maxRecord bounds one case's record so a scenario cannot ask for an
// unbounded copy; the 64 KiB input cap already bounds the whole document.
const maxRecord = 1024

// recordBytes converts a case's decimal octets, rejecting values that are not
// bytes at all.
func recordBytes(record []int) ([]byte, error) {
	if len(record) > maxRecord {
		return nil, fmt.Errorf("a record of %d octets exceeds the %d octet limit", len(record), maxRecord)
	}
	out := make([]byte, len(record))
	for i, v := range record {
		if v < 0 || v > 255 {
			return nil, fmt.Errorf("octet %d is %d, which is not a value in 0..255", i+1, v)
		}
		out[i] = byte(v)
	}
	return out, nil
}

type Result struct {
	Name   string `json:"name"`
	Record []int  `json:"record"`
	// TypeByte and Type are absent when the record was not inspected.
	TypeByte *int   `json:"type_byte,omitempty"`
	Type     string `json:"type,omitempty"`
	// LocalType is the second type byte a type 4 or 5 record carries.
	LocalType *int  `json:"local_type_byte,omitempty"`
	Payload   []int `json:"payload"`
	// PayloadText reads the payload as printable ASCII, escaping the rest.
	PayloadText string `json:"payload_text"`
	Error       string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// payloadText renders a payload the way the original lab printed it, as a
// string, but with anything outside printable ASCII escaped.
func payloadText(b []byte) string {
	var out strings.Builder
	for _, c := range b {
		if c >= 0x20 && c < 0x7f {
			out.WriteByte(c)
			continue
		}
		fmt.Fprintf(&out, `\x%02x`, c)
	}
	return out.String()
}

func octets(v []int) string {
	if len(v) == 0 {
		return "(none)"
	}
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = fmt.Sprint(n)
	}
	return strings.Join(parts, " ")
}

func (r Result) RecordText() string    { return octets(r.Record) }
func (r Result) PayloadOctets() string { return octets(r.Payload) }

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Record: c.Record, Payload: []int{}}
		if row.Record == nil {
			row.Record = []int{}
		}
		// A record the inspector refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		raw, err := recordBytes(c.Record)
		if err == nil {
			var name string
			var payload []byte
			name, payload, err = inspect(raw)
			if err == nil {
				typeByte := int(raw[0])
				row.TypeByte = &typeByte
				row.Type = name
				if typeByte >= 4 {
					local := int(raw[1])
					row.LocalType = &local
				}
				for _, b := range payload {
					row.Payload = append(row.Payload, int(b))
				}
				row.PayloadText = payloadText(payload)
			}
		}
		if err != nil {
			row.Error = fmt.Sprintf("the record was not inspected: %v", err)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 63 &middot; Record type byte inspector</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 63 &middot; Record type byte inspector</h1>
<p>RFC 63 is Vint Cerf's belated report, written on 31 July 1970, of a Network Working Group meeting hosted at Lincoln Labs on 8 May 1970. One of the three topics was records, messages and format in host-to-host information exchange, and it turned into a long discussion of NWG/RFC #42, which had proposed that every message be preceded by an 8-bit type byte declaring the format of what followed.</p>
<p>The meeting decided that records may begin anywhere within a message, that the first 8 bits of a record are reserved for type information, and that the first transmission on a connection starts a record. It also settled that messages and records are independent of the flow-control protocol: receiving a message carries no semantic importance, while receiving a record may start an interpretation process. Type 0 was agreed to mean that an arbitrarily long record follows and that no further type bytes will be present. RFC #42's proposals were then permuted into six values:</p>
<table><thead><tr><th scope="col">Type byte</th><th scope="col">Name here</th><th scope="col">RFC 63 wording</th></tr></thead><tbody>
<tr><td>0</td><td><code>bits</code></td><td>bit string of arbitrary length follows</td></tr>
<tr><td>1</td><td><code>ascii8</code></td><td>8-bit ASCII follows</td></tr>
<tr><td>2</td><td><code>ebcdic</code></td><td>EBCDIC follows</td></tr>
<tr><td>3</td><td><code>ascii7</code></td><td>MOD 33 TTY 7-bit ASCII</td></tr>
<tr><td>4</td><td><code>your-local</code></td><td>YOUR Local, followed by another type byte</td></tr>
<tr><td>5</td><td><code>my-local</code></td><td>MY Local, followed by another type byte</td></tr>
</tbody></table>
<p>This lab inspects one record at a time. It reads the type byte off the front, names the type, consumes the second type byte that a local type carries, and reports everything after that as the payload, byte for byte. A record whose type byte is not one of the six, or a local record that stops before its second type byte arrives, is refused and reported as a rejection below. Each row is one named record from the committed sample input.</p>
<table><thead><tr><th scope="col">Case</th><th scope="col">Record octets</th><th scope="col">Type byte</th><th scope="col">Type</th><th scope="col">Second type byte</th><th scope="col">Payload octets</th><th scope="col">Payload as ASCII</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}{{if .Error}}<br><strong>Rejected:</strong> {{.Error}}{{end}}</td><td><code>{{.RecordText}}</code></td><td>{{if .TypeByte}}{{.TypeByte}}{{else}}&mdash;{{end}}</td><td>{{if .Type}}<code>{{.Type}}</code>{{else}}&mdash;{{end}}</td><td>{{if .LocalType}}{{.LocalType}}{{else}}&mdash;{{end}}</td><td><code>{{.PayloadOctets}}</code></td><td>{{if .PayloadText}}<code>{{.PayloadText}}</code>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
<p>The payload is never translated, only passed through: the ASCII column is one reading of the bytes and means nothing for a bit string or an EBCDIC record, and bytes outside printable ASCII are shown escaped as <code>\xNN</code>. A local type's second byte is reported but not interpreted, because RFC 63 leaves its meaning to the pair of hosts that agreed on it.</p>
<p>This inspects the front of a single record. It does not discover record lengths, which RFC 63 does not define, does not find where one record ends and the next begins inside a message, does not translate EBCDIC or validate character encodings, and does not parse a stream or a connection. The 1970 meeting report is an administrative note; the inspector is an educational reading of its type table, not a transport implementation or standards compliance.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc63.txt">Official RFC 63</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
