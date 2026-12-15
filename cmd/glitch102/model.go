package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 102 is the output of the first meeting of the Host/Host Protocol Glitch
// Cleaning Committee (Crocker, 22-23 February 1971). It carries two kinds of
// statement, and the point of this lab is to keep them apart.
//
// Specific recommendations, where the committee reached consensus:
//
//  1. ECO and ERP should each be 8 bits long.
//  2. ERR should be 96 bits long.
//  3. Message Data Types should be eliminated; third-level protocol people
//     may reinstate such a mechanism.
//  4. The Cease mechanism should be discontinued.
//  5. A new pair of one byte commands RST (reset) and RRP (reset reply) is
//     added. RST signals the receiver to purge NCP table entries arising
//     from the sending Host; RRP acknowledges receipt. The Host sending the
//     RST may proceed after receiving either a RST or a RRP in return.
//  6. Connections should remain simplex; the committee recommends against
//     the full-duplex change suggested at Urbana.
//  7. Messages should be an integral number of bytes, with the byte count a
//     16-bit number following the leader and the byte size in the next 8-bit
//     field. Marking is abandoned and padding ignored. For flow control the
//     number of bits in a message is the byte count times the byte size; the
//     leader and other fixed-format fields are not counted.
//
// Unresolved alternative 1, where no consensus was reached: whether to limit
// the length of control messages, either (a) no special limit, about 1000
// bytes, or (b) 120 bytes. This lab reports a verdict under both.
//
// RFC 102 is entirely superseded by RFC 107. Nothing here is a production
// protocol recommendation.
const (
	// limitA is alternative (a), "no special limit ( ~ 1000 bytes)".
	limitA = 1000
	// limitB is alternative (b), "120 bytes".
	limitB = 120
	// maxBits is the largest message length the recommended fields can state:
	// the largest 16-bit byte count times the largest 8-bit byte size.
	maxBits = 65535 * 255
)

// settled holds the command lengths the committee agreed on, with the number of
// the recommendation that states each.
var settled = map[string]struct {
	bits int
	rec  int
}{
	"eco": {8, 1},
	"erp": {8, 1},
	"err": {96, 2},
	"rst": {8, 5},
	"rrp": {8, 5},
}

type Message struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	// Bits is the length the message states for itself. For a data message
	// recommendation 7 makes this the byte count times the byte size.
	Bits int `json:"bits"`
	// ByteCount and ByteSize, both present, mark a data message. Zero means
	// absent; recommendation 7 requires each message to state both.
	ByteCount int `json:"byte_count,omitempty"`
	ByteSize  int `json:"byte_size,omitempty"`
	// DataType names a Message Data Type the message carries, if any.
	DataType string `json:"data_type,omitempty"`
	// FullDuplex marks a message that asks for the full-duplex connections
	// suggested at Urbana.
	FullDuplex bool `json:"full_duplex,omitempty"`
}

type Exchange struct {
	Name string `json:"name"`
	// Sent is the command that opened the exchange; only RST opens one.
	Sent string `json:"sent"`
	// Reply is what came back, or empty if nothing did.
	Reply string `json:"reply"`
}

type Scenario struct {
	// Alternative picks the unresolved control-message length limit, "a" or
	// "b". The committee reached no consensus, so this is a choice the
	// operator makes, not a finding of RFC 102.
	Alternative string     `json:"alternative"`
	Messages    []Message  `json:"messages"`
	Exchanges   []Exchange `json:"exchanges,omitempty"`
}

type Check struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Bits    int    `json:"bits"`
	// Expected is the length a specific recommendation states for this
	// command, or zero where RFC 102 states none.
	Expected  int  `json:"expected_bits,omitempty"`
	Data      bool `json:"data_message"`
	ByteCount int  `json:"byte_count,omitempty"`
	ByteSize  int  `json:"byte_size,omitempty"`
	// FlowBits is the byte count times the byte size, for data messages only.
	FlowBits int `json:"flow_control_bits,omitempty"`
	// ControlBytes is the message's length in 8-bit bytes, for control
	// messages only; the unresolved limit is stated in bytes.
	ControlBytes int `json:"control_bytes,omitempty"`
	// WithinA and WithinB are the verdicts under the two unresolved
	// alternatives. Both are absent for a data message, which the control
	// message limit does not reach.
	WithinA *bool `json:"within_alternative_a,omitempty"`
	WithinB *bool `json:"within_alternative_b,omitempty"`
	// Findings record settled recommendations this message breaks. The
	// unresolved verdicts above are deliberately kept out of this list.
	Findings []string `json:"findings"`
	Conforms bool     `json:"conforms_to_settled_recommendations"`
}

// Verdict reports the control-message length verdict under one unresolved
// alternative, "a" or "b".
func (c Check) Verdict(alt string) string {
	within := c.WithinA
	if alt == "b" {
		within = c.WithinB
	}
	switch {
	case within == nil:
		return "not applicable"
	case *within:
		return "within"
	}
	return "over"
}

// Split reports whether the two unresolved alternatives disagree about this
// message, which is where the open question actually bites.
func (c Check) Split() bool {
	return c.WithinA != nil && c.WithinB != nil && *c.WithinA != *c.WithinB
}

type ExchangeResult struct {
	Name       string `json:"name"`
	Sent       string `json:"sent"`
	Reply      string `json:"reply"`
	MayProceed bool   `json:"may_proceed"`
	Note       string `json:"note"`
}

type Report struct {
	Alternative     string `json:"alternative"`
	AlternativeText string `json:"alternative_text"`
	LimitBytes      int    `json:"control_limit_bytes"`
	// Unresolved is always true: RFC 102 recorded no consensus on the limit.
	Unresolved bool             `json:"control_limit_unresolved"`
	Checks     []Check          `json:"checks"`
	Exchanges  []ExchangeResult `json:"exchanges"`
	Conforming int              `json:"conforming"`
	Flagged    int              `json:"flagged"`
	// SplitVerdicts counts messages the two alternatives disagree about.
	SplitVerdicts int `json:"split_verdicts"`
}

func validName(n string) bool {
	return n != "" && strings.TrimSpace(n) == n && len(n) <= 100
}

func plan(s Scenario) (Report, error) {
	r := Report{Alternative: s.Alternative, Unresolved: true, Checks: []Check{}, Exchanges: []ExchangeResult{}}
	switch s.Alternative {
	case "a":
		r.LimitBytes, r.AlternativeText = limitA, "(a) no special limit, about 1000 bytes"
	case "b":
		r.LimitBytes, r.AlternativeText = limitB, "(b) 120 bytes"
	default:
		return Report{}, fmt.Errorf("alternative must be %q or %q: RFC 102 left the control-message length limit unresolved", "a", "b")
	}
	if len(s.Messages) < 1 || len(s.Messages) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 messages, got %d", len(s.Messages))
	}
	if len(s.Exchanges) > 20 {
		return Report{}, fmt.Errorf("expected at most 20 RST exchanges, got %d", len(s.Exchanges))
	}
	seen := map[string]bool{}
	for _, m := range s.Messages {
		if !validName(m.Name) || seen[m.Name] {
			return Report{}, fmt.Errorf("message names must be unique, trimmed and 1..100 bytes: %q", m.Name)
		}
		seen[m.Name] = true
		cmd := strings.ToLower(strings.TrimSpace(m.Command))
		if cmd == "" || len(cmd) > 20 {
			return Report{}, fmt.Errorf("message %q: command name must be 1..20 bytes", m.Name)
		}
		if m.Bits < 1 || m.Bits > maxBits {
			return Report{}, fmt.Errorf("message %q: stated length must be 1..%d bits, got %d", m.Name, maxBits, m.Bits)
		}
		if m.ByteSize < 0 || m.ByteSize > 255 {
			return Report{}, fmt.Errorf("message %q: byte size must be 1..255 when stated, got %d", m.Name, m.ByteSize)
		}
		if m.ByteCount < 0 || m.ByteCount > 65535 {
			return Report{}, fmt.Errorf("message %q: byte count must fit the 16-bit field, got %d", m.Name, m.ByteCount)
		}
		c := Check{Name: m.Name, Command: m.Command, Bits: m.Bits, Findings: []string{}}
		if want, known := settled[cmd]; known {
			c.Expected = want.bits
			if m.Bits != want.bits {
				c.Findings = append(c.Findings, fmt.Sprintf("recommendation %d: %s should be %d bits long, not %d", want.rec, strings.ToUpper(cmd), want.bits, m.Bits))
			}
		}
		if cmd == "cease" {
			c.Findings = append(c.Findings, "recommendation 4: the Cease mechanism should be discontinued")
		}
		if m.DataType != "" {
			c.Findings = append(c.Findings, fmt.Sprintf("recommendation 3: Message Data Types should be eliminated at this level, so data type %q does not belong here; a third-level protocol may reinstate such a mechanism", m.DataType))
		}
		if m.FullDuplex {
			c.Findings = append(c.Findings, "recommendation 6: connections should remain simplex; the committee recommends against the full-duplex change suggested at Urbana")
		}
		switch {
		case m.ByteCount > 0 && m.ByteSize > 0:
			c.Data, c.ByteCount, c.ByteSize = true, m.ByteCount, m.ByteSize
			c.FlowBits = m.ByteCount * m.ByteSize
			if c.FlowBits != m.Bits {
				c.Findings = append(c.Findings, fmt.Sprintf("recommendation 7: for flow control the number of bits is the byte count times the byte size, %d x %d = %d, not the stated %d", m.ByteCount, m.ByteSize, c.FlowBits, m.Bits))
			}
		case m.ByteCount > 0 || m.ByteSize > 0:
			return Report{}, fmt.Errorf("message %q: recommendation 7 requires both a byte count and a byte size in each data message, got %d and %d", m.Name, m.ByteCount, m.ByteSize)
		default:
			c.ControlBytes = (m.Bits + 7) / 8
			if m.Bits%8 != 0 {
				c.Findings = append(c.Findings, fmt.Sprintf("recommendation 7: a control message should be an integral number of 8-bit bytes, and %d bits is not", m.Bits))
			}
			withinA, withinB := c.ControlBytes <= limitA, c.ControlBytes <= limitB
			c.WithinA, c.WithinB = &withinA, &withinB
			if withinA != withinB {
				r.SplitVerdicts++
			}
		}
		c.Conforms = len(c.Findings) == 0
		if c.Conforms {
			r.Conforming++
		} else {
			r.Flagged++
		}
		r.Checks = append(r.Checks, c)
	}
	for _, e := range s.Exchanges {
		if !validName(e.Name) {
			return Report{}, fmt.Errorf("exchange names must be trimmed and 1..100 bytes: %q", e.Name)
		}
		if strings.ToLower(strings.TrimSpace(e.Sent)) != "rst" {
			return Report{}, fmt.Errorf("exchange %q: only RST opens a reset exchange, got %q", e.Name, e.Sent)
		}
		reply := strings.ToLower(strings.TrimSpace(e.Reply))
		row := ExchangeResult{Name: e.Name, Sent: e.Sent, Reply: e.Reply}
		switch reply {
		case "rrp":
			row.MayProceed, row.Note = true, "RRP acknowledges receipt of the RST, so the sending Host may proceed"
		case "rst":
			row.MayProceed, row.Note = true, "a RST may be returned if the second Host comes up after the first, and the sending Host may proceed on either reply"
		case "":
			row.Note = "nothing was returned; recommendation 5 lets the sending Host proceed only after a RST or a RRP"
		default:
			row.Note = fmt.Sprintf("%q is neither a RST nor a RRP, so recommendation 5 does not let the sending Host proceed", e.Reply)
		}
		r.Exchanges = append(r.Exchanges, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 102 &middot; Glitch committee recommendation conformance</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}p.flag{background:#fff3cd;border-left:4px solid #b26a00;padding:.6rem 1rem}ul{margin:.3rem 0}</style>
<h1>RFC 102 &middot; Glitch committee recommendation conformance</h1>
<p class="flag"><strong>RFC 102 was entirely superseded by RFC 107.</strong> It is the output of the committee's first meeting only. The committee said it would canvas the network community, reconvene at UCLA on 8 March 1971 and then write a second document; RFC 107 is that document and is the authority. Read this lab as a reading of a historical draft, not as a protocol recommendation.</p>
<h2>What the committee settled, and what it did not</h2>
<p>At the NWG meeting in Urbana on 17-19 February 1971 a committee of nine, chaired by Steve Crocker, was asked which Host/Host protocol changes were immediately desirable. On some topics it reached consensus and issued a specific recommendation. On others it recorded the alternatives and no consensus at all. This checker reports the two separately, because collapsing them is how an open design question quietly becomes a decision nobody made.</p>
<p>The settled recommendations checked here: <code>ECO</code> and <code>ERP</code> are each 8 bits (1); <code>ERR</code> is 96 bits (2); Message Data Types are eliminated at this level, and a third-level protocol may reinstate such a mechanism (3); the Cease mechanism is discontinued (4); the one-byte pair <code>RST</code> and <code>RRP</code> is added, with RST purging the receiver's NCP table entries from the sending Host and the sender free to proceed on either a RST or a RRP in return (5); connections remain simplex, the committee recommending against the full-duplex change suggested at Urbana (6); and messages are an integral number of bytes, with a 16-bit byte count after the leader and an 8-bit byte size field, marking abandoned and padding ignored, the flow-control bit count being the byte count times the byte size and excluding the leader and other fixed-format fields (7).</p>
<p>The unresolved alternative checked here is the length of control messages: <strong>(a) no special limit, about 1000 bytes</strong>, or <strong>(b) 120 bytes</strong>. The committee reached no consensus. Every control message below therefore gets two verdicts, side by side, and neither is RFC 102's answer.</p>
<h2>Results</h2>
<p>Chosen alternative: <strong>{{.AlternativeText}}</strong>, a limit of {{.LimitBytes}} bytes &middot; Conforming to the settled recommendations: {{.Conforming}} &middot; Flagged: {{.Flagged}} &middot; Messages the two alternatives disagree about: {{.SplitVerdicts}}</p>
<table>
<thead><tr><th scope="col">Message</th><th scope="col">Command</th><th scope="col">Stated bits</th><th scope="col">Recommended bits</th><th scope="col">Flow-control bits</th><th scope="col">Control bytes</th><th scope="col">Unresolved (a): &le;1000 bytes{{if eq .Alternative "a"}} &mdash; chosen{{end}}</th><th scope="col">Unresolved (b): &le;120 bytes{{if eq .Alternative "b"}} &mdash; chosen{{end}}</th><th scope="col">Settled-recommendation findings</th></tr></thead>
<tbody>
{{range .Checks}}<tr><td>{{.Name}}{{if .Split}}<br><em>alternatives disagree</em>{{end}}</td><td><code>{{.Command}}</code></td><td>{{.Bits}}</td><td>{{if .Expected}}{{.Expected}}{{else}}&mdash; none stated{{end}}</td><td>{{if .Data}}{{.ByteCount}} &times; {{.ByteSize}} = {{.FlowBits}}{{else}}&mdash;{{end}}</td><td>{{if .Data}}&mdash;{{else}}{{.ControlBytes}}{{end}}</td><td>{{.Verdict "a"}}</td><td>{{.Verdict "b"}}</td><td>{{if .Conforms}}conforms{{else}}<ul>{{range .Findings}}<li>{{.}}</li>{{end}}</ul>{{end}}</td></tr>
{{end}}</tbody>
</table>
<p>The two verdict columns are the whole point. A message can conform to every settled recommendation and still be legal under one alternative and illegal under the other; that is an open question in the record, not a defect in the message. The findings column never carries a limit verdict.</p>
{{if .Exchanges}}<h2>Reset exchanges</h2>
<p>Recommendation 5 adds <code>RST</code> and <code>RRP</code>. The Host sending the RST may proceed after receiving <em>either</em> a RST or a RRP in return; a RST comes back when the second Host comes up after the first.</p>
<table>
<thead><tr><th scope="col">Exchange</th><th scope="col">Sent</th><th scope="col">Returned</th><th scope="col">May proceed</th><th scope="col">Why</th></tr></thead>
<tbody>
{{range .Exchanges}}<tr><td>{{.Name}}</td><td><code>{{.Sent}}</code></td><td>{{if .Reply}}<code>{{.Reply}}</code>{{else}}&mdash; nothing{{end}}</td><td>{{if .MayProceed}}yes{{else}}no{{end}}</td><td>{{.Note}}</td></tr>
{{end}}</tbody>
</table>{{end}}
<h2>Boundaries</h2>
<p>This is a conformance reading of stated lengths and fields. There is no NCP here: nothing opens a connection, allocates, purges a table or moves a byte. RFC 102's other unresolved alternatives, on where the first data byte begins and on the allocation mechanism, are recorded in the source but not checked, and recommendation 8 on console interrupt synchronization is third-level protocol matter the committee itself deferred. The sample input is ours, not the RFC's.</p>
<p>Static saved Go output, not a live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc102.txt">Official RFC 102</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
