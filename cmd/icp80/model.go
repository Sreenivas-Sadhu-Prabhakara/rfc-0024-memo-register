package main

import (
	"fmt"
	"html/template"
	"math"
	"slices"
	"sort"
	"strings"
)

type Trace struct {
	Name     string   `json:"name"`
	Variant  string   `json:"variant"`
	US       uint64   `json:"us"`
	Serv     uint64   `json:"serv"`
	SS       uint64   `json:"ss"`
	Messages []string `json:"messages"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Step struct {
	Position    int    `json:"position"`
	Message     string `json:"message"`
	Meaning     string `json:"meaning"`
	Established bool   `json:"established_before_message"`
	Note        string `json:"note"`
}
type Result struct {
	Name       string   `json:"name"`
	Variant    string   `json:"variant"`
	US         uint64   `json:"us"`
	Serv       uint64   `json:"serv"`
	SS         uint64   `json:"ss"`
	UserPair   string   `json:"user_pair"`
	ServerPair string   `json:"server_pair"`
	Logger     bool     `json:"logger_special_case"`
	SSEven     bool     `json:"ss_even"`
	Expected   []string `json:"expected_sequence"`
	Steps      []Step   `json:"steps"`
	Violations []string `json:"violations"`
	Verdict    string   `json:"verdict"`
}
type Report struct {
	Results []Result `json:"results"`
}

const maxSocket = math.MaxUint32

var meanings = map[string]string{
	"ALL": "allocate: grants buffer space on an established connection",
	"CLS": "close: releases the link 1 control connection",
	"RTS": "request-to-send: calls a remote socket and names the receive link",
	"SS":  "the even 32-bit server receive socket, sent as data on link P",
	"STR": "sender-to-receiver: completes a connection in the other direction",
}

var sequences = map[string][]string{
	"rfc66-restated": {"RTS", "STR", "ALL", "SS", "CLS", "STR", "RTS", "STR", "RTS"},
	"rfc80-variant":  {"RTS", "STR", "CLS", "STR", "RTS", "STR", "RTS"},
}

// Restatement steps 3 (ALL) and 4 (SS) are the two the RFC 80 variant deletes.
var deleted = map[string]int{"ALL": 3, "SS": 4}

func keys[V any](m map[string]V) string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// A socket reserves itself and the next higher socket; maxSocket has no successor.
func pairText(v uint64) string {
	if v >= maxSocket {
		return fmt.Sprintf("%d and %d (outside the 32-bit socket space)", v, v+1)
	}
	return fmt.Sprintf("%d and %d", v, v+1)
}

func (r Result) ExpectedText() string { return strings.Join(r.Expected, " ") }
func (r Result) ActualText() string {
	out := make([]string, 0, len(r.Steps))
	for _, s := range r.Steps {
		out = append(out, s.Message)
	}
	return strings.Join(out, " ")
}
func (s Step) State() string {
	if s.Established {
		return "established"
	}
	return "not yet established"
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Traces) < 1 || len(s.Traces) > 20 {
		return r, fmt.Errorf("expected 1..20 traces")
	}
	seen := map[string]bool{}
	for _, t := range s.Traces {
		if t.Name == "" || strings.TrimSpace(t.Name) != t.Name || len(t.Name) > 100 || seen[t.Name] {
			return Report{}, fmt.Errorf("trace names must be unique, trimmed and 1..100 bytes")
		}
		seen[t.Name] = true
		expected, ok := sequences[t.Variant]
		if !ok {
			return Report{}, fmt.Errorf("trace %q: unknown variant %q; accepted: %s", t.Name, t.Variant, keys(sequences))
		}
		if len(t.Messages) < 1 || len(t.Messages) > 40 {
			return Report{}, fmt.Errorf("trace %q: expected 1..40 messages", t.Name)
		}
		for _, f := range []struct {
			name  string
			value uint64
		}{{"us", t.US}, {"serv", t.Serv}, {"ss", t.SS}} {
			if f.value > maxSocket {
				return Report{}, fmt.Errorf("trace %q: %s = %d does not fit an unsigned 32-bit number", t.Name, f.name, f.value)
			}
		}
		for i, m := range t.Messages {
			if _, ok := meanings[m]; !ok {
				return Report{}, fmt.Errorf("trace %q: unknown message %q at position %d; accepted: %s", t.Name, m, i+1, keys(meanings))
			}
		}
		row := Result{
			Name: t.Name, Variant: t.Variant, US: t.US, Serv: t.Serv, SS: t.SS,
			UserPair: pairText(t.US), ServerPair: pairText(t.SS),
			Logger: t.Serv == 0, SSEven: t.SS%2 == 0,
			Expected: expected, Steps: []Step{}, Violations: []string{},
		}
		if !row.SSEven {
			row.Violations = append(row.Violations, fmt.Sprintf("SS = %d is odd; RFC 80 requires exactly an even 32 bit number", t.SS))
		}
		if t.SS == maxSocket {
			row.Violations = append(row.Violations, fmt.Sprintf("SS = %d leaves no room for SS + 1 inside the 32-bit socket space", t.SS))
		}
		if t.US == maxSocket {
			row.Violations = append(row.Violations, fmt.Sprintf("US = %d leaves no room for US + 1 inside the 32-bit socket space", t.US))
		}
		if t.US <= t.SS+1 && t.SS <= t.US+1 {
			row.Violations = append(row.Violations, fmt.Sprintf("reserved pairs collide: user pair %s overlaps server pair %s", row.UserPair, row.ServerPair))
		}
		established := false
		for i, m := range t.Messages {
			step := Step{Position: i + 1, Message: m, Meaning: meanings[m], Established: established}
			var notes []string
			if n, ok := deleted[m]; ok && t.Variant == "rfc80-variant" {
				notes = append(notes, fmt.Sprintf("RFC 66 step %d, deleted by the RFC 80 variant", n))
				row.Violations = append(row.Violations, fmt.Sprintf("%s at position %d is restatement step %d, which the RFC 80 variant deletes", m, i+1, n))
			}
			if m == "ALL" && !established {
				notes = append(notes, "sent before the connection is established")
				row.Violations = append(row.Violations, fmt.Sprintf("ALL at position %d is sent before the connection is established, the technical error RFC 80 reports in RFC 66", i+1))
			}
			if m == "STR" && !established {
				established = true
				notes = append(notes, "completes the connection to socket 1 in the serving host")
			}
			step.Note = strings.Join(notes, "; ")
			row.Steps = append(row.Steps, step)
		}
		if !slices.Equal(t.Messages, expected) {
			row.Violations = append(row.Violations, fmt.Sprintf("declared variant %s expects %s, trace sends %s", t.Variant, row.ExpectedText(), row.ActualText()))
		}
		row.Verdict = "conforms"
		if len(row.Violations) > 0 {
			row.Verdict = "rejected"
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 80 &middot; Initial Connection Protocol socket assignment</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}p.warn{background:#fff3cd;border:1px solid #d9b441;padding:.8rem}</style>
<h1>RFC 80 &middot; Initial Connection Protocol socket assignment</h1>
<p class="warn"><strong>RFC 80 was obsoleted by RFC 123</strong>, and was updated by RFC 93 before that. It is a superseded 1970 proposal by E. Harslem and J. Heafner of RAND, preserved here for study. Nothing on this page is a current protocol recommendation.</p>
<p>An Initial Connection Protocol is the opening handshake of the old ARPANET host-to-host protocol. A using process attaches a receive socket, called US, and calls socket number 1 of process SERV in the serving host over link 1. SERV is a process-name parameter; RFC 80 argues it should be a parameter rather than fixed, with SERV = 0 kept as the special case for the logger. If the serving process accepts, it picks a socket pair for this user and sends back exactly an even 32 bit number, SS. That socket and the next higher numbered socket, SS + 1, are reserved for the using process, and the user side likewise reserves US and US + 1. One pair carries each direction of the duplex connection.</p>
<p>RFC 80 restates the RFC 66 protocol and then offers a shorter variant. The restatement is nine messages: RTS, STR, ALL, SS, CLS, then the two STR/RTS exchanges that bring up the duplex pair. The variant deletes restatement steps 3 and 4 &mdash; the ALL and the explicit SS &mdash; so the user is never told which server socket it was given; it simply listens on US and US + 1 and rejects spurious calls. That saves two network messages. RFC 80 also records a technical error in RFC 66 as diagrammed: both server and user send ALL messages before the connections are established, which is inconsistent with Network Document No. 1.</p>
<p>This validator takes named traces, each giving US, SERV and SS plus the message sequence and the variant it claims to follow, and checks: SS is even; SS + 1 and US + 1 exist inside the 32-bit socket space; the two reserved pairs do not collide; whether SERV = 0 puts the trace in the logger special case; whether the message sequence matches the declared variant, which for the variant means the deleted steps are absent; and whether any ALL is sent before the connection is established.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Declared variant: {{.Variant}} &middot; US: {{.US}} &middot; SERV: {{.Serv}} &middot; SS: {{.SS}}</p>
<p>User reserved pair: {{.UserPair}} &middot; Server reserved pair: {{.ServerPair}} &middot; SS even: {{.SSEven}} &middot; {{if .Logger}}SERV = 0, the logger special case{{else}}SERV names a service process, not the logger{{end}}</p>
<p>Verdict: <strong>{{.Verdict}}</strong></p>
{{if .Violations}}<ul>{{range .Violations}}<li>{{.}}</li>{{end}}</ul>{{else}}<p>No violations recorded against the checked rules.</p>{{end}}
<p>Sequence expected for {{.Variant}}: {{.ExpectedText}}<br>Sequence sent: {{.ActualText}}</p>
<table><thead><tr><th>Step</th><th>Message</th><th>Meaning</th><th>Connection when sent</th><th>Note</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Position}}</td><td>{{.Message}}</td><td>{{.Meaning}}</td><td>{{.State}}</td><td>{{.Note}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>The connection column reports the state before that message was sent. The connection to socket 1 is treated as established by the first STR, the one the serving process sends when it accepts the call, so an ALL at an earlier position is the error RFC 80 reports. A trace that breaks an ICP rule is reported as a rejection with reasons, not as a failure of the tool.</p>
<p>Checked rules only. This model does not implement the Network Control Program, Network Document No. 1, link assignment, refusal paths, the spurious-call rejection the variant relies on, or the data-reconfiguration and Form Machine halves of RFC 80. The socket values in the samples are illustrative, not a historical capture, and conformance here is an educational judgement about these rules, not historical compliance.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc80.txt">Official RFC 80</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
