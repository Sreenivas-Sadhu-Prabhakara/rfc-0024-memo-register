package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 60 proposes that every user-to-user connection be bi-directional: one
// duplex link identified by a pair of socket numbers, with some number of
// "crates", or message containers, circulating over it. The crates travel back
// and forth carrying messages from one side to the other, and a buffer is
// allocated at each end to hold a crate and the message it carries. Kalin's
// point is that this makes storage predictable: "Worst case buffer
// requirements are equal to the number of crates in circulation, or the
// 'capacity' of the link."
//
// This lab tracks where a link's crates are. Each crate is counted at the
// local end, in transit over the network, or at the remote end, and a transfer
// moves one crate from one of those pools to another. Because no transfer
// creates or destroys a crate, the total stays equal to the link's capacity,
// which is what makes the worst-case buffer count knowable in advance.
//
// All counts are plain integers; nothing here uses binary floating point, so
// a crate count is exact and the conservation check is exact too.

// Pool counts a link's crates by where they currently are. The field set and
// the transfer gate below are the original lab's, unchanged.
type Pool struct {
	Local   int `json:"local"`
	Transit int `json:"transit"`
	Remote  int `json:"remote"`
}

// move is the preserved gate: it moves one crate between two distinct named
// pools, refusing any transfer out of an empty pool, and leaves the pool
// untouched when it refuses.
func (p *Pool) move(from, to string) error {
	a := map[string]*int{"local": &p.Local, "transit": &p.Transit, "remote": &p.Remote}
	if a[from] == nil || a[to] == nil || from == to || *a[from] <= 0 {
		return fmt.Errorf("invalid transfer")
	}
	*a[from]--
	*a[to]++
	return nil
}

// total is the number of crates in circulation, which RFC 60 calls the
// capacity of the link.
func (p Pool) Total() int { return p.Local + p.Transit + p.Remote }

// Transfer moves a single crate from one pool to another.
type Transfer struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Case is one duplex link: where its crates start, and the transfers to apply
// in order.
type Case struct {
	Name      string     `json:"name"`
	Initial   Pool       `json:"initial"`
	Transfers []Transfer `json:"transfers"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Step is one accepted transfer and the pool it produced.
type Step struct {
	Order int `json:"order"`
	Transfer
	After Pool `json:"after"`
}

type Result struct {
	Name     string `json:"name"`
	Initial  Pool   `json:"initial"`
	Capacity int    `json:"capacity"`
	Offered  int    `json:"transfers_offered"`
	Applied  int    `json:"transfers_applied"`
	Steps    []Step `json:"steps"`
	Final    Pool   `json:"final"`
	// Conserved reports that the final total still equals the capacity.
	Conserved bool   `json:"conserved"`
	Error     string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// apply walks one link's transfers through the preserved gate. A refused
// transfer stops that link and is returned as the reason, with the steps
// accepted before it kept.
func apply(initial Pool, transfers []Transfer) ([]Step, Pool, error) {
	steps := []Step{}
	p := initial
	if p.Local < 0 || p.Transit < 0 || p.Remote < 0 {
		return steps, p, fmt.Errorf("a pool cannot hold a negative number of crates")
	}
	if p.Total() > 100000 {
		return steps, p, fmt.Errorf("maximum 100000 crates in circulation, got %d", p.Total())
	}
	if len(transfers) > 200 {
		return steps, p, fmt.Errorf("maximum 200 transfers, got %d", len(transfers))
	}
	for i, t := range transfers {
		if err := p.move(t.From, t.To); err != nil {
			return steps, p, fmt.Errorf("transfer %d, %q to %q: %v", i+1, t.From, t.To, err)
		}
		steps = append(steps, Step{Order: i + 1, Transfer: t, After: p})
	}
	return steps, p, nil
}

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
		row := Result{Name: c.Name, Initial: c.Initial, Capacity: c.Initial.Total(), Offered: len(c.Transfers)}
		// A refused transfer is reported in place rather than failing the run,
		// so the committed sample can show what the gate turns down.
		steps, final, err := apply(c.Initial, c.Transfers)
		row.Steps, row.Final, row.Applied = steps, final, len(steps)
		row.Conserved = final.Total() == row.Capacity
		if err != nil {
			row.Error = err.Error()
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 60 &middot; Crates in circulation on a duplex link</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 60 &middot; Crates in circulation on a duplex link</h1>
<p>Richard Kalin wrote RFC 60 in July 1970 to propose an NCP simple enough for a very small computer. Its central premise is that every user-to-user connection should be bi-directional: a single duplex link identified by a pair of socket numbers, half the number then required. Associated with the link are some number of <strong>crates</strong>, or message containers, which travel back and forth carrying messages from one side to the other. A buffer is allocated at each end to hold a crate and the message it carries, and Kalin's conclusion is the reason the design is cheap: &ldquo;Worst case buffer requirements are equal to the number of crates in circulation, or the <em>capacity</em> of the link.&rdquo; Because that number is known in advance, a conservative NCP needs no resource allocation or storage control machinery, and there can be no overflow error.</p>
<p>This lab counts where a link's crates are. Every crate sits in one of three places &mdash; at the local end, in transit over the network, or at the remote end &mdash; and each transfer moves exactly one crate from one of those places to another. A transfer out of an empty place is refused and changes nothing, so the total can never drift: it stays equal to the link's capacity for the whole run. That conservation is the property the RFC relies on, and each table below shows it holding transfer by transfer. Counts are exact integers.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Capacity (crates in circulation): {{.Capacity}} &middot; Start: local {{.Initial.Local}}, transit {{.Initial.Transit}}, remote {{.Initial.Remote}} &middot; Transfers offered: {{.Offered}} &middot; Applied: {{.Applied}} &middot; End: local {{.Final.Local}}, transit {{.Final.Transit}}, remote {{.Final.Remote}} &middot; Total conserved: {{if .Conserved}}yes{{else}}no{{end}}</p>
{{if .Error}}<p><strong>Refused:</strong> {{.Error}}</p>{{end}}
{{if .Steps}}<table>
<thead><tr><th scope="col">Transfer</th><th scope="col">From</th><th scope="col">To</th><th scope="col">Local</th><th scope="col">In transit</th><th scope="col">Remote</th><th scope="col">Total</th></tr></thead>
<tbody>
{{range .Steps}}<tr><td>{{.Order}}</td><td><code>{{.From}}</code></td><td><code>{{.To}}</code></td><td>{{.After.Local}}</td><td>{{.After.Transit}}</td><td>{{.After.Remote}}</td><td>{{.After.Total}}</td></tr>
{{end}}</tbody>
</table>{{else}}<p>No transfer was applied.</p>{{end}}
</article>
{{end}}
<p>Three counters abstract where a crate is; they are not the RFC's four-state buffer cycle (empty, holding a message-laden crate to unload, holding an empty crate, holding a message-laden crate to send). The lab carries no messages, so it does not distinguish a laden crate from an empty one, and in-transit crates have no propagation delay or ordering. It implements none of the control messages: no RFDL or ACDL to open a link and agree a buffer count, no DEC to shrink it, no INC or INCR to add crates for throughput, no ABEND, and no STOP/LINQ/START error recovery &mdash; which is the one place the RFC itself counts local crates against capacity to decide whether messages are still in transit. Capacity here is whatever the input starts with, and both ends are trusted and single-threaded. An educational reading of a 1970 design note, not a protocol implementation.</p>
<p>Static saved Go output, not a live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc60.txt">Official RFC 60</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
