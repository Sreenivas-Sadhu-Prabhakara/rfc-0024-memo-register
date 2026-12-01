package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Envelope struct {
	Name         string  `json:"name"`
	Code         *uint16 `json:"code"`
	DeclaredBits *uint32 `json:"declared_bits"`
	CommandBits  string  `json:"command_bits"`
}
type Scenario struct {
	Envelopes []Envelope `json:"envelopes"`
}
type Entry struct {
	Class   string
	Meaning string
}

var codebook = map[uint16]Entry{
	0x00: {"unspecified", "no error subtype supplied"},
	0x01: {"resource", "resource does not exist"},
	0x02: {"resource", "resource capacity exhausted; source suggests a later attempt"},
	0x10: {"status", "resume conflicts with an unblocked connection"},
	0x11: {"status", "suspend notice is invalid"},
	0x12: {"status", "assignment precedes readiness"},
	0x13: {"status", "traffic arrived while blocked"},
	0x20: {"content", "operation code is unrecognized"},
	0x21: {"content", "traffic arrived without a connection"},
	0x22: {"content", "connection request is invalid"},
	0x23: {"content", "close request is invalid"},
	0x24: {"content", "resume refers to no connection"},
	0x25: {"content", "final-end request is invalid"},
	0x26: {"content", "end-found notice is invalid"},
	0x27: {"content", "ready notice is invalid"},
	0x28: {"content", "assignment refers to no connection"},
}

type Result struct {
	Name          string   `json:"name"`
	CodeHex       string   `json:"code_hex"`
	Class         string   `json:"class"`
	Meaning       string   `json:"meaning"`
	Assigned      bool     `json:"assigned"`
	DeclaredBits  uint32   `json:"declared_bits"`
	ActualBits    uint32   `json:"actual_bits"`
	LengthMatches bool     `json:"length_matches"`
	Issues        []string `json:"issues"`
}
type Report struct {
	Results []Result `json:"results"`
	Passing int      `json:"passing"`
	Review  int      `json:"review"`
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Envelopes) == 0 || len(s.Envelopes) > 100 {
		return r, fmt.Errorf("expected 1–100 envelopes")
	}
	seen := map[string]bool{}
	for _, v := range s.Envelopes {
		if v.Name == "" || v.Name != strings.TrimSpace(v.Name) || len(v.Name) > 100 || seen[v.Name] {
			return Report{}, fmt.Errorf("names must be unique trimmed 1–100 byte labels")
		}
		seen[v.Name] = true
		if v.Code == nil || *v.Code > 255 || v.DeclaredBits == nil || *v.DeclaredBits > 65535 {
			return Report{}, fmt.Errorf("%s: explicit 8-bit code and 16-bit declared length required", v.Name)
		}
		if len(v.CommandBits) > 65535 {
			return Report{}, fmt.Errorf("%s: command exceeds 65535 bits", v.Name)
		}
		for _, bit := range v.CommandBits {
			if bit != '0' && bit != '1' {
				return Report{}, fmt.Errorf("%s: command_bits must contain only 0 and 1", v.Name)
			}
		}
		entry, ok := codebook[*v.Code]
		if !ok {
			entry = Entry{"unassigned", "no assignment in the specific-value list"}
		}
		row := Result{Name: v.Name, CodeHex: fmt.Sprintf("%02X", *v.Code), Class: entry.Class, Meaning: entry.Meaning, Assigned: ok, DeclaredBits: *v.DeclaredBits, ActualBits: uint32(len(v.CommandBits)), LengthMatches: *v.DeclaredBits == uint32(len(v.CommandBits)), Issues: []string{}}
		if !ok {
			row.Issues = append(row.Issues, "unassigned code")
		}
		if !row.LengthMatches {
			row.Issues = append(row.Issues, "declared bit length differs from supplied command")
		}
		if len(row.Issues) == 0 {
			r.Passing++
		} else {
			r.Review++
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Funcs(template.FuncMap{"issues": func(v []string) string {
	if len(v) == 0 {
		return "none"
	}
	return strings.Join(v, "; ")
}}).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 40 · Error envelope inspector</title>
<style>body{font:18px system-ui;max-width:1150px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}a{color:#075fa3}</style>
<h1>RFC 40 · Error envelope inspector</h1>
<p>Check an 8-bit error code and a 16-bit command-length field against a supplied string of command bits. Code inputs are decimal integers; the report renders hexadecimal.</p>
<p><strong>Checks pass: {{.Passing}} · Need review: {{.Review}}</strong></p>
<table><thead><tr><th>Envelope</th><th>Hex code</th><th>Class / meaning</th><th>Declared / actual bits</th><th>Issues</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.CodeHex}}</td><td>{{.Class}} / {{.Meaning}}</td><td>{{.DeclaredBits}} / {{.ActualBits}}</td><td>{{issues .Issues}}</td></tr>{{end}}</tbody></table>
<p>Source caveat: the resource summary range is printed as “10-0F”, inconsistent with the specific entries. This lab uses only the specific-value list; it does not silently treat the summary as corrected.</p>
<p>Passing means only code assignment and bit-count checks pass. Zero-length commands are accepted for this exercise, without claiming a historical command is valid. The retry wording for code 02 describes the source; no retry is scheduled or recommended automatically.</p>
<p>Educational inspector, not an NCP implementation or standards-compliance claim. It neither encodes an ERR wire message nor assumes byte order, padding, or byte alignment. Queries and host status are outside this lab.</p>
<p>Static Go-generated report; no live backend. Historical suggestions are not production recommendations.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc40.txt">Official RFC 40</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/envelope40">Source, tests and instructions</a></p></html>
`))
