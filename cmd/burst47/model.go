package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Slot struct {
	Arrivals uint32 `json:"arrivals"`
	Service  uint32 `json:"service"`
}
type Trace struct {
	Name     string `json:"name"`
	Capacity uint32 `json:"capacity"`
	Initial  uint32 `json:"initial"`
	Slots    []Slot `json:"slots"`
}
type Scenario struct {
	Traces []Trace `json:"traces"`
}
type Step struct {
	Tick int `json:"tick"`
	Slot
	Before    uint32 `json:"before"`
	Drained   uint32 `json:"drained"`
	Headroom  uint32 `json:"headroom_before_arrivals"`
	Admitted  uint32 `json:"admitted"`
	Discarded uint32 `json:"discarded"`
	After     uint32 `json:"after"`
}
type Result struct {
	Name        string   `json:"name"`
	Capacity    uint32   `json:"capacity"`
	Initial     uint32   `json:"initial"`
	Steps       []Step   `json:"steps"`
	Offered     uint64   `json:"offered"`
	Admitted    uint64   `json:"admitted"`
	Discarded   uint64   `json:"discarded"`
	Drained     uint64   `json:"drained"`
	Remaining   uint32   `json:"remaining"`
	Peak        uint32   `json:"peak_occupancy"`
	WaitSamples uint64   `json:"wait_samples"`
	WaitSum     uint64   `json:"wait_sum_ticks"`
	MeanWait    *float64 `json:"mean_wait_ticks,omitempty"`
	MaxWait     *uint64  `json:"max_wait_ticks,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

func (r Result) MeanText() string {
	if r.MeanWait == nil {
		return "unavailable"
	}
	return fmt.Sprintf("%.3f", *r.MeanWait)
}
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Traces) < 1 || len(s.Traces) > 20 {
		return r, fmt.Errorf("expected 1..20 traces")
	}
	names := map[string]bool{}
	for _, t := range s.Traces {
		if t.Name == "" || strings.TrimSpace(t.Name) != t.Name || len(t.Name) > 100 || names[t.Name] || t.Capacity < 1 || t.Capacity > 1000 || t.Initial > t.Capacity || len(t.Slots) < 1 || len(t.Slots) > 200 {
			return Report{}, fmt.Errorf("invalid/duplicate trace name, capacity, initial count or slot count")
		}
		names[t.Name] = true
		row := Result{Name: t.Name, Capacity: t.Capacity, Initial: t.Initial, Peak: t.Initial, Steps: []Step{}}
		q := make([]int, int(t.Initial))
		for i := range q {
			q[i] = -1
		} // Initial ages are unknown.
		var maxWait uint64
		for i, slot := range t.Slots {
			if slot.Arrivals > 100000 || slot.Service > 100000 {
				return Report{}, fmt.Errorf("per-slot arrival/service count exceeds 100000")
			}
			step := Step{Tick: i + 1, Slot: slot, Before: uint32(len(q))}
			used := int(slot.Service)
			if used > len(q) {
				used = len(q)
			}
			for _, enqueued := range q[:used] {
				if enqueued >= 0 {
					wait := uint64(step.Tick - enqueued)
					row.WaitSamples++
					row.WaitSum += wait
					if wait > maxWait {
						maxWait = wait
					}
				}
			}
			q = q[used:]
			step.Drained = uint32(used)
			row.Drained += uint64(used)
			step.Headroom = t.Capacity - uint32(len(q))
			step.Admitted = slot.Arrivals
			if step.Admitted > step.Headroom {
				step.Admitted = step.Headroom
			}
			step.Discarded = slot.Arrivals - step.Admitted
			for j := uint32(0); j < step.Admitted; j++ {
				q = append(q, step.Tick)
			}
			step.After = uint32(len(q))
			if step.After > row.Peak {
				row.Peak = step.After
			}
			row.Offered += uint64(slot.Arrivals)
			row.Admitted += uint64(step.Admitted)
			row.Discarded += uint64(step.Discarded)
			row.Steps = append(row.Steps, step)
		}
		row.Remaining = uint32(len(q))
		if row.WaitSamples > 0 {
			mean := float64(row.WaitSum) / float64(row.WaitSamples)
			row.MeanWait = &mean
			row.MaxWait = &maxWait
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 47 · Burst headroom and queue wait</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 47 · Burst headroom and queue wait</h1>
<p>Equal traffic totals can hide different burst shapes. Each synthetic tick drains old FIFO messages up to its service budget, then admits new arrivals into free space and discards excess. Unused service is not carried forward.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Capacity: {{.Capacity}} · Initial: {{.Initial}} · Offered: {{.Offered}} · Admitted: {{.Admitted}} · Discarded: {{.Discarded}} · Drained: {{.Drained}} · Remaining: {{.Remaining}} · Peak: {{.Peak}}</p>
<p>Served new-message wait samples: {{.WaitSamples}} · Mean ticks: {{.MeanText}} · Max ticks: {{if .MaxWait}}{{.MaxWait}}{{else}}unavailable{{end}}</p>
<table><thead><tr><th>Tick</th><th>Before</th><th>Service budget / drained</th><th>Free slots before arrivals</th><th>Arrivals / admitted</th><th>Discarded</th><th>After</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Tick}}</td><td>{{.Before}}</td><td>{{.Service}} / {{.Drained}}</td><td>{{.Headroom}}</td><td>{{.Arrivals}} / {{.Admitted}}</td><td>{{.Discarded}}</td><td>{{.After}}</td></tr>{{end}}</tbody></table></article>{{end}}
<p>Wait ticks apply only to newly admitted messages that are later served. Initial messages have unknown age; discarded messages and messages still queued at the end have no wait sample. These incomplete served-only statistics are not end-to-end latency, and must be read with loss and remaining counts.</p>
<p>RFC 47 discusses IMP surge reserves and host buffering. This deterministic slotted/drop-on-full model is an educational analogy, not an IMP, RFNM, real network benchmark or production buffer-sizing recommendation. The sample capacity of three is illustrative, not a recommended allocation.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc47.txt">Official RFC 47</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/burst47">Source, tests and instructions</a></p></html>
`))
