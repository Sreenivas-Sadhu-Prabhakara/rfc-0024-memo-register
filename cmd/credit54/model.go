package main

import (
	"fmt"
	"html/template"
	"math"
	"strings"
)

// Credit is RFC 54's per-connection send counter: initialized to zero, raised
// by the receiving host's ALL command, lowered by the text length of each
// message sent, and never allowed below zero.
type Credit struct{ Bits uint64 }

func (c *Credit) Grant(n uint64) error {
	if n > math.MaxUint64-c.Bits {
		return fmt.Errorf("overflow")
	}
	c.Bits += n
	return nil
}
func (c *Credit) Send(n uint64) error {
	if n > c.Bits {
		return fmt.Errorf("insufficient credit")
	}
	c.Bits -= n
	return nil
}

type Op struct {
	Kind string `json:"kind"`
	Bits uint64 `json:"bits"`
}
type Case struct {
	Name string `json:"name"`
	Ops  []Op   `json:"ops"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Step struct {
	Index int `json:"index"`
	Op
	Before  uint64 `json:"credit_before"`
	After   uint64 `json:"credit_after"`
	Refused string `json:"refused,omitempty"`
}
type Result struct {
	Name      string `json:"name"`
	Steps     []Step `json:"steps"`
	Allocated uint64 `json:"allocated"`
	Sent      uint64 `json:"sent"`
	Refused   int    `json:"refused"`
	Credit    uint64 `json:"credit_remaining"`
}
type Report struct {
	Results []Result `json:"results"`
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return r, fmt.Errorf("expected 1..20 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] || len(c.Ops) < 1 || len(c.Ops) > 200 {
			return Report{}, fmt.Errorf("invalid/duplicate case name or operation count")
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Steps: []Step{}}
		credit := Credit{} // RFC 54: the counter starts at zero.
		for i, op := range c.Ops {
			step := Step{Index: i + 1, Op: op, Before: credit.Bits}
			var err error
			switch op.Kind {
			case "grant":
				err = credit.Grant(op.Bits)
			case "send":
				err = credit.Send(op.Bits)
			default:
				return Report{}, fmt.Errorf("operation %d: kind must be grant or send", i+1)
			}
			switch {
			case err != nil:
				step.Refused = err.Error()
				row.Refused++
			case op.Kind == "grant":
				row.Allocated += op.Bits
			default:
				row.Sent += op.Bits
			}
			step.After = credit.Bits
			row.Steps = append(row.Steps, step)
		}
		row.Credit = credit.Bits
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 54 &middot; Receiver-advertised bit credit</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 54 &middot; Receiver-advertised bit credit</h1>
<p>RFC 54 of June 1970 was offered as the initial official host-to-host protocol, and its one substantive change was flow control. The receiving host allocates buffer space for a connection and tells the sender how many bits are available with the control command <code>ALL &lt;link&gt; &lt;space&gt;</code>. The sending host keeps a counter per connection: initialized to zero, increased by those allocations, and decreased by the text length of every message it sends. The sender is prohibited from sending text longer than the counter, so the counter never goes below zero.</p>
<p>This lab models that counter. Each named case replays an ordered list of operations against a fresh counter that starts at zero: <code>grant</code> adds bits the way an <code>ALL</code> command would, <code>send</code> spends them. A send larger than the counter is refused and leaves the counter untouched, and so is an allocation that would carry the counter past its 64 bit ceiling. All arithmetic is unsigned 64 bit integer arithmetic; no floating point is used anywhere.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Allocated: {{.Allocated}} bits &middot; Sent: {{.Sent}} bits &middot; Refused operations: {{.Refused}} &middot; Credit remaining: {{.Credit}} bits</p>
<table><thead><tr><th scope="col">Step</th><th scope="col">Operation</th><th scope="col">Bits</th><th scope="col">Credit before</th><th scope="col">Outcome</th><th scope="col">Credit after</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Index}}</td><td>{{.Kind}}</td><td>{{.Bits}}</td><td>{{.Before}}</td><td>{{if .Refused}}refused: {{.Refused}}{{else}}accepted{{end}}</td><td>{{.After}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>Every case satisfies <code>allocated = sent + credit remaining</code>, because a refused operation changes nothing. Bits are abstract text length; no message is encoded, no link or socket is assigned and no connection is established or closed.</p>
<p>RFC 54 describes a simplex connection named by a pair of 40 bit sockets, carrying its own link, with <code>STR</code>/<code>RTS</code> to open, <code>CLS</code> to close, <code>INR</code>/<code>INS</code> for interrupts and <code>ECO</code>/<code>ERP</code> for echo tests. None of that is implemented here. The note's own <code>&lt;space&gt;</code> field is a 32 bit unsigned integer; this model keeps a 64 bit counter so the saturation guard stays visible. The receiver's worst-case allocation policy, the IMP's RFNM gating between successive messages, and the adaptive allocation RFC 54 says it looked at but did not adopt, are all outside the model. This is an educational analogy, not a historical NCP and not a production flow-control recommendation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc54.txt">Official RFC 54</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
