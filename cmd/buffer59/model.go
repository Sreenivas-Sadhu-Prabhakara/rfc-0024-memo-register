package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 59 is Edwin W. Meyer, Jr.'s 27 June 1970 argument against the flow
// control of RFC 54, which allocated buffer space to a connection in advance
// with ALL commands. Meyer's first two objections are about what that
// allocation does to a connection's throughput:
//
//	(i)  chronic underutilization of resources,
//	(ii) highly restricted bandwidth,
//
// On (i) he writes that a fixed allocation dedicated to a single Type 1
// console connection "will go perhaps 90% unused", because it is empty most of
// the time. On (ii) he writes that high volume communication is "unnecessarily
// slowed because of inadequate buffer allocation": data is sent down the
// connection to the allocation limit, then stops, until the receiving process
// picks some up and a new allocation is made. Under the "cease on link" demand
// scheme he prefers, a connection draws on whatever buffer space is free
// instead, and flow control is imposed only when a queue grows too large
// relative to the remaining free space.
//
// This lab computes that comparison for one connection at one instant: given
// the NCP's total buffer capacity, the slice reserved for this connection, how
// much of that slice is already occupied and how much data is offered, how
// much of the offered data is admissible under fixed allocation (only the
// connection's own unused reservation) versus demand allocation (every unused
// unit in the pool).

// Case is one connection observed at a single instant. Every quantity is a
// count of abstract, equal-sized buffer units; the model is integer throughout.
type Case struct {
	Name string `json:"name"`
	// Capacity is the NCP's total input buffer space.
	Capacity int `json:"capacity"`
	// Reserved is the slice of that capacity allocated in advance to this
	// connection under the RFC 54 scheme.
	Reserved int `json:"reserved"`
	// Used is how much of the reservation is already occupied by data the
	// attached process has not read out yet.
	Used int `json:"used"`
	// Demand is how much data the sender offers at this instant.
	Demand int `json:"demand"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// compare is the preserved exercise: admissible demand under a fixed
// reservation versus a shared pool, at one supplied snapshot. Fixed allocation
// can only use what is left of this connection's own reservation; demand
// allocation can use everything in the pool that is not occupied.
func compare(capacity, reserved, used, demand int) (int, int, error) {
	switch {
	case capacity < 0 || reserved < 0 || used < 0 || demand < 0:
		return 0, 0, fmt.Errorf("capacity, reserved, used and demand must not be negative")
	case reserved > capacity:
		return 0, 0, fmt.Errorf("reserved %d exceeds total capacity %d", reserved, capacity)
	case used > reserved:
		return 0, 0, fmt.Errorf("used %d exceeds the reservation %d", used, reserved)
	}
	fixed := min(demand, reserved-used)
	shared := min(demand, capacity-used)
	return fixed, shared, nil
}

type Result struct {
	Name     string `json:"name"`
	Capacity int    `json:"capacity"`
	Reserved int    `json:"reserved"`
	Used     int    `json:"used"`
	Demand   int    `json:"demand"`
	// ReservationFree and PoolFree are the two headrooms the comparison turns
	// on: this connection's own unused reservation, and every unused unit in
	// the NCP's buffers.
	ReservationFree int `json:"reservation_free"`
	PoolFree        int `json:"pool_free"`
	FixedAdmitted   int `json:"fixed_admitted"`
	SharedAdmitted  int `json:"shared_admitted"`
	FixedDeferred   int `json:"fixed_deferred"`
	SharedDeferred  int `json:"shared_deferred"`
	// Advantage is how much more of the offered data demand allocation takes.
	Advantage int    `json:"advantage"`
	Reason    string `json:"reason"`
	Error     string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// reason explains the snapshot in RFC 59's own terms.
func reason(r Result) string {
	var parts []string
	switch {
	case r.FixedAdmitted < r.Demand:
		parts = append(parts, fmt.Sprintf("fixed allocation is held to the %d unit(s) left of its own %d-unit reservation, so %d of the %d offered unit(s) wait", r.ReservationFree, r.Reserved, r.FixedDeferred, r.Demand))
	default:
		parts = append(parts, fmt.Sprintf("the %d unit(s) left of the %d-unit reservation already cover the whole demand of %d", r.ReservationFree, r.Reserved, r.Demand))
	}
	switch {
	case r.SharedAdmitted < r.Demand:
		parts = append(parts, fmt.Sprintf("demand allocation draws on all %d free unit(s) in the pool and still defers %d", r.PoolFree, r.SharedDeferred))
	default:
		parts = append(parts, fmt.Sprintf("demand allocation draws on the %d free unit(s) in the pool and takes the whole demand", r.PoolFree))
	}
	if r.Advantage == 0 {
		parts = append(parts, fmt.Sprintf("both schemes admit %d, but fixed allocation ties up %d unit(s) nothing else may use", r.FixedAdmitted, r.ReservationFree))
	} else {
		parts = append(parts, fmt.Sprintf("demand allocation admits %d more unit(s)", r.Advantage))
	}
	return strings.Join(parts, "; ")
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
		row := Result{Name: c.Name, Capacity: c.Capacity, Reserved: c.Reserved, Used: c.Used, Demand: c.Demand}
		fixed, shared, err := compare(c.Capacity, c.Reserved, c.Used, c.Demand)
		// A rejected snapshot is reported in place rather than failing the
		// run, so the committed sample can show what validation refuses.
		if err != nil {
			row.Error = err.Error()
			row.Reason = "rejected before the comparison was computed"
		} else {
			row.ReservationFree = c.Reserved - c.Used
			row.PoolFree = c.Capacity - c.Used
			row.FixedAdmitted = fixed
			row.SharedAdmitted = shared
			row.FixedDeferred = c.Demand - fixed
			row.SharedDeferred = c.Demand - shared
			row.Advantage = shared - fixed
			row.Reason = reason(row)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 59 &middot; Fixed versus demand buffer allocation</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 59 &middot; Fixed versus demand buffer allocation</h1>
<p>Edwin W. Meyer, Jr. of MIT Project MAC wrote this note on 27 June 1970 to argue against the flow control of RFC 54, which handed a connection a fixed slice of the receiving NCP's buffer space in advance using <code>ALL</code> commands. That scheme has one real advantage: if no more than 100% of the buffers are allocated, a host can never be sent more than it can hold. Meyer lists six disadvantages against it, and prefers the &ldquo;cease on link&rdquo; scheme from UCLA, under which a connection draws on whatever buffer space happens to be free and is quenched only when its input queue grows too large relative to the space that remains.</p>
<p>The first two objections are the ones this lab measures. On <strong>chronic underutilization</strong>, Meyer writes that a slice dedicated to a single short-message console connection &ldquo;will go perhaps 90% unused&rdquo;, because it sits empty most of the time. On <strong>highly restricted bandwidth</strong>, he writes that a high-volume transfer is &ldquo;unnecessarily slowed because of inadequate buffer allocation&rdquo;: data is sent down the connection up to the allocation limit and then stops, until the receiving process picks some up and a new allocation is issued.</p>
<p>Each row below is one connection at one instant. Fixed allocation may admit only what is left of that connection's own reservation. Demand allocation may admit anything the NCP's buffers are not already holding. Every quantity is a whole count of equal-sized buffer units, and the arithmetic is integer throughout.</p>
<table><thead><tr><th scope="col">Case</th><th scope="col">Capacity</th><th scope="col">Reserved / used</th><th scope="col">Demand</th><th scope="col">Fixed admits</th><th scope="col">Demand admits</th><th scope="col">Advantage</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.Capacity}}</td><td>{{.Reserved}} / {{.Used}}</td><td>{{.Demand}}</td><td>{{if .Error}}&mdash;{{else}}{{.FixedAdmitted}} <small>({{.FixedDeferred}} waits)</small>{{end}}</td><td>{{if .Error}}&mdash;{{else}}{{.SharedAdmitted}} <small>({{.SharedDeferred}} waits)</small>{{end}}</td><td>{{if .Error}}&mdash;{{else}}{{.Advantage}}{{end}}</td></tr>
{{end}}</tbody></table>
{{range .Results}}<article><h2>{{.Name}}</h2>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{else}}<p>Reservation free: {{.ReservationFree}} &middot; Pool free: {{.PoolFree}}</p>{{end}}
<p>{{.Reason}}</p></article>
{{end}}
<p>The advantage column is the cost of guaranteed receptivity, measured one connection at a time. Where it is zero the reservation was large enough, and the idle part of it is the waste Meyer's first objection names: it cannot be revoked, because, as he puts it, an allocation &ldquo;can be taken back only if it is used&rdquo;.</p>
<p>This is a counterfactual capacity comparison at a single instant, not a performance prediction. It models no clock, no service rate, no message traffic and no &ldquo;cease on link&rdquo; mechanism: no <code>SPD</code> suspend, no <code>RSM</code> resume, no RFNM bit, no maximum permissible queue length recalculated as the pool drains, and none of the drastic queue deletion RFC 59 reserves for a jammed NCP. The reservations of other connections are left out of the shared pool, so demand allocation here competes with nothing; a real NCP's free space would be smaller. Meyer's remaining four objections &mdash; overhead, inflexibility under rising load, optimizing for the wrong case, and allocation synchrony lost to message length indeterminacy &mdash; are arguments this arithmetic cannot express. An educational model of a historical document, not standards compliance or a production buffer-sizing recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc59.txt">Official RFC 59</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
