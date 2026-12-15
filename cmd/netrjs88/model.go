package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// aenWidth is the NCP "another eighth name" field width this lab assumes: 8
// bits, so an aen is 0..255 and a base A is usable only while A+5 fits.
const aenWidth = 8
const maxAEN = 1<<aenWidth - 1

const (
	limitStream   = 900
	limitOperator = 130
)

type channelSpec struct {
	Channel   string
	Offset    int
	Direction string
	Lifetime  string
	Limit     int
}

// channels are RFC 88's five standard remote-site channels, in the note's own
// order. Offsets are relative to the base aen A; A+4 is deliberately absent.
var channels = []channelSpec{
	{"operator_input", 0, "input to CCN", "open throughout the session", limitOperator},
	{"operator_output", 1, "output from CCN", "open throughout the session", limitOperator},
	{"card_reader", 2, "input to CCN", "open only while the stream is active", limitStream},
	{"printer", 3, "output from CCN", "open only while the stream is active", limitStream},
	{"punch", 5, "output from CCN", "open only while the stream is active", limitStream},
}

func channelNames() string {
	names := make([]string, len(channels))
	for i, c := range channels {
		names[i] = c.Channel
	}
	return strings.Join(names, ", ")
}

func specFor(name string) (channelSpec, bool) {
	for _, c := range channels {
		if c.Channel == name {
			return c, true
		}
	}
	return channelSpec{}, false
}

type Block struct {
	Channel string `json:"channel"`
	Bytes   int    `json:"bytes"`
}
type Session struct {
	Name        string         `json:"name"`
	User        int            `json:"user"`
	BaseAEN     int            `json:"base_aen"`
	MarkingBits int            `json:"marking_bits"`
	Buffers     map[string]int `json:"buffers"`
	Blocks      []Block        `json:"blocks"`
}
type Scenario struct {
	Sessions []Session `json:"sessions"`
}

type Oversized struct {
	Block   int    `json:"block"`
	Channel string `json:"channel"`
	Bytes   int    `json:"bytes"`
	Limit   int    `json:"limit_bytes"`
}
type ChannelRow struct {
	Channel    string `json:"channel"`
	Socket     string `json:"ccn_socket"`
	AEN        int    `json:"aen"`
	Offset     string `json:"aen_offset"`
	Direction  string `json:"direction"`
	Lifetime   string `json:"lifetime"`
	Limit      int    `json:"block_limit_bytes"`
	MinBuffer  int    `json:"minimum_allocation_bytes"`
	Declared   int    `json:"declared_allocation_bytes"`
	BufferOK   bool   `json:"allocation_meets_minimum"`
	Blocks     int    `json:"blocks"`
	TotalBytes int    `json:"total_bytes"`
	Oversized  int    `json:"oversized_blocks"`
}
type Result struct {
	Name           string       `json:"name"`
	User           int          `json:"user"`
	BaseAEN        int          `json:"base_aen"`
	AllocatedAENs  string       `json:"allocated_aens"`
	Channels       []ChannelRow `json:"channels"`
	UnassignedAEN  int          `json:"unassigned_aen"`
	UnassignedNote string       `json:"unassigned_note"`
	MarkingBits    int          `json:"marking_bits"`
	MarkingAligned bool         `json:"marking_multiple_of_8"`
	Oversized      []Oversized  `json:"oversized_block_findings"`
	UnderAllocated []string     `json:"under_allocated_channels"`
	Blocks         int          `json:"blocks"`
	TotalBytes     int          `json:"total_bytes"`
	Clean          bool         `json:"clean"`
}
type Report struct {
	Results []Result `json:"results"`
}

func (r Result) MarkingText() string {
	if r.MarkingAligned {
		return fmt.Sprintf("%d bits, a multiple of 8", r.MarkingBits)
	}
	return fmt.Sprintf("%d bits, NOT a multiple of 8", r.MarkingBits)
}

func plan(s Scenario) (Report, error) {
	if len(s.Sessions) < 1 || len(s.Sessions) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 sessions, got %d", len(s.Sessions))
	}
	report := Report{Results: []Result{}}
	total := 0
	for _, session := range s.Sessions {
		if strings.TrimSpace(session.Name) == "" {
			return Report{}, fmt.Errorf("session name must not be blank")
		}
		if session.MarkingBits < 0 {
			return Report{}, fmt.Errorf("session %q: marking must not be negative, got %d", session.Name, session.MarkingBits)
		}
		if session.BaseAEN < 0 || session.BaseAEN+5 > maxAEN {
			return Report{}, fmt.Errorf("session %q: base aen %d leaves no room for A..A+5 in a %d-bit aen field (0..%d)", session.Name, session.BaseAEN, aenWidth, maxAEN)
		}
		total += len(session.Blocks)
		if total > 500 {
			return Report{}, fmt.Errorf("expected at most 500 blocks in total, got %d", total)
		}
		// Sorted so an unknown allocation key reports the same way every run.
		keys := make([]string, 0, len(session.Buffers))
		for name := range session.Buffers {
			keys = append(keys, name)
		}
		sort.Strings(keys)
		for _, name := range keys {
			if _, ok := specFor(name); !ok {
				return Report{}, fmt.Errorf("session %q: unknown channel %q in buffers; expected one of %s", session.Name, name, channelNames())
			}
		}

		row := Result{
			Name:           session.Name,
			User:           session.User,
			BaseAEN:        session.BaseAEN,
			AllocatedAENs:  fmt.Sprintf("%d..%d", session.BaseAEN, session.BaseAEN+5),
			MarkingBits:    session.MarkingBits,
			MarkingAligned: session.MarkingBits%8 == 0,
			UnassignedAEN:  session.BaseAEN + 4,
			UnassignedNote: "allocated by the CCN incoming logger as one of the six consecutive aens, but RFC 88 assigns no channel to A+4",
			Oversized:      []Oversized{},
			UnderAllocated: []string{},
			Channels:       []ChannelRow{},
		}
		index := map[string]int{}
		for i, c := range channels {
			index[c.Channel] = i
			declared := session.Buffers[c.Channel]
			row.Channels = append(row.Channels, ChannelRow{
				Channel:   c.Channel,
				Socket:    fmt.Sprintf("(%d,%d)", session.User, session.BaseAEN+c.Offset),
				AEN:       session.BaseAEN + c.Offset,
				Offset:    offsetText(c.Offset),
				Direction: c.Direction,
				Lifetime:  c.Lifetime,
				Limit:     c.Limit,
				MinBuffer: c.Limit,
				Declared:  declared,
				BufferOK:  declared >= c.Limit,
			})
		}
		for i, b := range session.Blocks {
			spec, ok := specFor(b.Channel)
			if !ok {
				return Report{}, fmt.Errorf("session %q block %d: unknown channel %q; expected one of %s", session.Name, i+1, b.Channel, channelNames())
			}
			if b.Bytes < 1 {
				return Report{}, fmt.Errorf("session %q block %d: block length must be at least 1 byte, got %d", session.Name, i+1, b.Bytes)
			}
			cell := &row.Channels[index[b.Channel]]
			cell.Blocks++
			cell.TotalBytes += b.Bytes
			row.Blocks++
			row.TotalBytes += b.Bytes
			if b.Bytes > spec.Limit {
				cell.Oversized++
				row.Oversized = append(row.Oversized, Oversized{Block: i + 1, Channel: b.Channel, Bytes: b.Bytes, Limit: spec.Limit})
			}
		}
		for _, c := range row.Channels {
			if !c.BufferOK {
				row.UnderAllocated = append(row.UnderAllocated, c.Channel)
			}
		}
		row.Clean = len(row.Oversized) == 0 && len(row.UnderAllocated) == 0 && row.MarkingAligned
		report.Results = append(report.Results, row)
	}
	return report, nil
}

func offsetText(offset int) string {
	if offset == 0 {
		return "A"
	}
	return fmt.Sprintf("A+%d", offset)
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 88 · NETRJS session planner</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}.bad{color:#9b1c1c}.ok{color:#0f6b34}</style>
<h1>RFC 88 · NETRJS session planner</h1>
<p>In 1971 a programmer at a remote ARPA Network host had no terminal wired to UCLA's IBM 360. NETRJS let a program there <em>pretend</em> to be a remote batch terminal: it fed punched-card jobs into a simulated card reader, and the printed and punched output came back over the network. Five network connections, called channels, stood in for the five pieces of equipment a real remote site would have had: an operator console in and out, a card reader, a line printer and a card punch.</p>
<p>Each channel is a separate connection, labelled input or output <em>as CCN sees it</em>. The text of one network message is a block. A block may run up to 900 bytes, except on the two operator channels, where it may not exceed 130 bytes. The receiver must have at least that much buffer space allocated: 900 bytes for reader, printer and punch while they are open, 130 bytes for the operator channels, which stay open for the whole session. Users were also urged to make their marking a multiple of 8 bits so messages land on a byte boundary.</p>
<p>A session starts with an initial RFC from the user's logger to CCN socket (0,5) — user 0 is the incoming logger and aen 5 means NETRJS. CCN allocates six consecutive aens, A through A+5, replies with socket (U,A) and closes the initial connection. The remote site then sends SIGNON with its 8-character terminal-id; an unrecognised id, or no free Line Handler, is refused by simply closing the operator input channel. SIGNOFF lets the current job output drain, then ends the session.</p>
<p><strong>Six aens are allocated, but RFC 88 names only five channels.</strong> A+4 is listed below as allocated-but-unassigned. The note gives it no purpose, and this lab invents none.</p>
<p>This planner takes a session's base aen A, user number U, declared marking, per-channel buffer allocations and a list of blocks, then computes the socket table and checks each block against the limit for its channel class.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>User {{.User}} · base aen A = {{.BaseAEN}} · aens allocated {{.AllocatedAENs}} · blocks {{.Blocks}} · total {{.TotalBytes}} bytes · marking {{.MarkingText}} · {{if .Clean}}<span class="ok">no findings</span>{{else}}<span class="bad">findings below</span>{{end}}</p>
<table><thead><tr><th>Channel</th><th>CCN socket</th><th>aen</th><th>Direction (re CCN)</th><th>Open</th><th>Block limit</th><th>Minimum / declared allocation</th><th>Blocks</th><th>Bytes</th><th>Oversized</th></tr></thead><tbody>
{{range .Channels}}<tr><td>{{.Channel}}</td><td>{{.Socket}}</td><td>{{.AEN}} ({{.Offset}})</td><td>{{.Direction}}</td><td>{{.Lifetime}}</td><td>{{.Limit}} bytes</td><td>{{.MinBuffer}} / {{.Declared}} {{if .BufferOK}}<span class="ok">ok</span>{{else}}<span class="bad">under-allocated</span>{{end}}</td><td>{{.Blocks}}</td><td>{{.TotalBytes}}</td><td>{{if .Oversized}}<span class="bad">{{.Oversized}}</span>{{else}}0{{end}}</td></tr>{{end}}
<tr><td>(none)</td><td>({{.User}},{{.UnassignedAEN}})</td><td>{{.UnassignedAEN}} (A+4)</td><td colspan="7">{{.UnassignedNote}}</td></tr></tbody></table>
{{if .Oversized}}<p class="bad">Oversized blocks: {{range .Oversized}}block {{.Block}} on {{.Channel}} is {{.Bytes}} bytes against a {{.Limit}}-byte limit. {{end}}</p>{{end}}
{{if .UnderAllocated}}<p class="bad">Allocations below the minimum: {{range .UnderAllocated}}{{.}} {{end}}</p>{{end}}
{{if not .MarkingAligned}}<p class="bad">Marking of {{.MarkingBits}} bits is not a multiple of 8, so messages do not arrive at CCN on a byte boundary.</p>{{end}}
</article>{{end}}
<p>Oversized blocks, under-allocated buffers and a marking that is not a multiple of 8 are reported as findings, not errors: RFC 88 states the limits but this lab does not pretend to know what CCN would have done. Unknown channels, non-positive block lengths, a negative marking and a base aen whose A+5 does not fit the assumed 8-bit aen field are rejected outright.</p>
<p>This models only the note's checkable arithmetic: socket assignment, block size limits, buffer minimums and marking alignment. It implements no NCP, no RFC/ALL flow control, no block format (BCBYTE, CHECK, DEVBYTE, record compression), no RJS, no SIGNON/SIGNOFF exchange and no actual job submission. Educational model, not historical compliance.</p>
<p>NETRJS as described here was short-lived: <strong>RFC 88 was obsoleted by RFC 189</strong>, which restated the protocol for the then-current network conventions. RFC Editor lists RFC 88 with status UNKNOWN and stream Legacy, with no updates; an errata page is listed, and it does not alter the rules checked here.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc88.txt">Official RFC 88</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
