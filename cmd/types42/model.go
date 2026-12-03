package main

import (
	"encoding/hex"
	"fmt"
	"html/template"
	"strings"
	"unicode/utf8"
)

type LocalType struct {
	Number     uint16 `json:"number"`
	Name       string `json:"name"`
	Validation string `json:"validation"`
}
type Host struct {
	Name  string      `json:"name"`
	Types []LocalType `json:"types"`
}
type Message struct {
	Name       string `json:"name"`
	Sender     string `json:"sender"`
	Receiver   string `json:"receiver"`
	MessageHex string `json:"message_hex"`
}
type Scenario struct {
	Hosts    []Host    `json:"hosts"`
	Messages []Message `json:"messages"`
}
type Result struct {
	Name           string  `json:"name"`
	TypeHex        string  `json:"type_hex,omitempty"`
	LocalNumber    *uint16 `json:"local_number,omitempty"`
	Scope          string  `json:"scope,omitempty"`
	Owner          string  `json:"owner,omitempty"`
	Representation string  `json:"representation,omitempty"`
	HeaderBytes    int     `json:"header_bytes"`
	PayloadHex     string  `json:"payload_hex"`
	Status         string  `json:"status"`
	Issue          string  `json:"issue,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

func label(s string) bool { return s != "" && s == strings.TrimSpace(s) && len(s) <= 100 }
func validate(row Result, payload []byte, rule string) Result {
	row.Status = "validated"
	switch rule {
	case "ascii7":
		for _, b := range payload {
			if b > 127 {
				row.Status = "invalid payload"
				row.Issue = "payload contains a byte outside 7-bit ASCII"
				break
			}
		}
	case "utf8":
		if !utf8.Valid(payload) {
			row.Status = "invalid payload"
			row.Issue = "payload is not valid UTF-8"
		}
	case "opaque":
		row.Status = "unchecked"
		row.Issue = "opaque payload is preserved without validation"
	}
	return row
}
func decode(m Message, hosts map[string]map[uint16]LocalType) Result {
	row := Result{Name: m.Name, Status: "malformed"}
	packet, e := hex.DecodeString(m.MessageHex)
	if e != nil {
		row.Issue = "message_hex must be even-length hexadecimal"
		return row
	}
	if len(packet) == 0 {
		row.Issue = "missing type byte"
		return row
	}
	row.TypeHex = fmt.Sprintf("%02X", packet[0])
	switch packet[0] {
	case 0, 1:
		row.Scope = "receiver-local"
		row.Owner = m.Receiver
		if packet[0] == 1 {
			row.Scope = "sender-local"
			row.Owner = m.Sender
		}
		if len(packet) < 2 {
			row.Issue = "local type prefix requires a second byte"
			return row
		}
		id := uint16(packet[1])
		row.LocalNumber = &id
		row.HeaderBytes = 2
		payload := packet[2:]
		row.PayloadHex = strings.ToUpper(hex.EncodeToString(payload))
		if id == 0 {
			row.Representation = "user-specified local zero"
			return validate(row, payload, "opaque")
		}
		local, ok := hosts[row.Owner][id]
		if !ok {
			row.Status = "unsupported"
			row.Issue = "local number is not registered at the selected owner"
			return row
		}
		row.Representation = local.Name
		return validate(row, payload, local.Validation)
	case 2:
		row.Scope = "shared-example"
		row.Representation = "7-bit ASCII example"
		row.HeaderBytes = 1
		payload := packet[1:]
		row.PayloadHex = strings.ToUpper(hex.EncodeToString(payload))
		return validate(row, payload, "ascii7")
	default:
		row.Scope = "shared-example"
		row.HeaderBytes = 1
		row.PayloadHex = strings.ToUpper(hex.EncodeToString(packet[1:]))
		row.Status = "unsupported"
		row.Issue = "no validator or translator is implemented for this type byte"
		return row
	}
}
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Hosts) == 0 || len(s.Hosts) > 20 || len(s.Messages) == 0 || len(s.Messages) > 100 {
		return r, fmt.Errorf("expected 1–20 hosts and 1–100 messages")
	}
	hosts := map[string]map[uint16]LocalType{}
	for _, h := range s.Hosts {
		if !label(h.Name) || len(h.Types) > 100 {
			return Report{}, fmt.Errorf("invalid host label or too many local types")
		}
		if _, ok := hosts[h.Name]; ok {
			return Report{}, fmt.Errorf("duplicate host name")
		}
		hosts[h.Name] = map[uint16]LocalType{}
		for _, v := range h.Types {
			if v.Number == 0 || v.Number > 255 || !label(v.Name) {
				return Report{}, fmt.Errorf("local definitions need number 1..255 and a trimmed name")
			}
			if _, ok := hosts[h.Name][v.Number]; ok {
				return Report{}, fmt.Errorf("duplicate local number at host")
			}
			if v.Validation != "ascii7" && v.Validation != "utf8" && v.Validation != "opaque" {
				return Report{}, fmt.Errorf("unsupported local validation rule")
			}
			hosts[h.Name][v.Number] = v
		}
	}
	names := map[string]bool{}
	for _, m := range s.Messages {
		if !label(m.Name) || names[m.Name] || len(m.MessageHex) > 8192 {
			return Report{}, fmt.Errorf("message names must be unique and frames at most 4096 bytes")
		}
		names[m.Name] = true
		if _, ok := hosts[m.Sender]; !ok {
			return Report{}, fmt.Errorf("unknown sender")
		}
		if _, ok := hosts[m.Receiver]; !ok {
			return Report{}, fmt.Errorf("unknown receiver")
		}
		r.Results = append(r.Results, decode(m, hosts))
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 42 · Message type namespaces</title>
<style>body{font:18px system-ui;max-width:1200px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}a{color:#075fa3}td{overflow-wrap:anywhere}</style>
<h1>RFC 42 · Message type namespaces</h1>
<p>An educational interpretation of a possible convention: type byte 00 selects the receiver's local registry, 01 selects the sender's registry, and the next byte names a local type. Local zero passes bytes unchanged and unchecked. Type 02 uses this lab's ASCII validator.</p>
<p>The RFC presents these numbers as possible examples, not agreed network-wide type assignments. Validation rules and registries below are supplied for this exercise. No payload conversion occurs.</p>
<table><thead><tr><th>Message</th><th>Type / local number</th><th>Scope / owner</th><th>Representation</th><th>Payload hex</th><th>Status / issue</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.TypeHex}}{{if .LocalNumber}} / {{.LocalNumber}}{{end}}</td><td>{{.Scope}} / {{.Owner}}</td><td>{{.Representation}}</td><td>{{.PayloadHex}}</td><td>{{.Status}}{{if .Issue}} / {{.Issue}}{{end}}</td></tr>{{end}}</tbody></table>
<p>“Validated” means only the selected byte-syntax check passed. “Unchecked” preserves an opaque payload without asserting validity. Unsupported types never fall back to a guessed encoding. Translation tables are never loaded or executed.</p>
<p>This is not a complete historical NCP or standards-compliance implementation. It models no negotiation, message boundaries, transport, framing outside the supplied bytes, or production interoperability.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc42.txt">Official RFC 42</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/types42">Source, tests and instructions</a></p></html>
`))
