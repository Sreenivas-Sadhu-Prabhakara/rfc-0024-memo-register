package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

type Connection struct {
	Name   string `json:"name"`
	Link   uint16 `json:"link"`
	Socket uint32 `json:"socket"`
}
type Probe struct {
	Name              string  `json:"name"`
	Link              uint16  `json:"link"`
	DestinationSocket *uint32 `json:"destination_socket,omitempty"`
	PauseTarget       string  `json:"pause_target,omitempty"`
}
type Scenario struct {
	Connections []Connection `json:"connections"`
	Probes      []Probe      `json:"probes"`
}
type Result struct {
	Name                   string   `json:"name"`
	Candidates             []string `json:"candidates"`
	Route                  string   `json:"route"`
	LinkPauseAffects       []string `json:"link_pause_affects"`
	ConnectionPauseAffects []string `json:"connection_pause_affects"`
	WithLinkPause          string   `json:"with_link_pause"`
	WithConnectionPause    string   `json:"with_connection_pause"`
}
type Report struct {
	Results []Result `json:"results"`
}

func label(s string) bool { return s != "" && s == strings.TrimSpace(s) && len(s) <= 100 }
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Connections) == 0 || len(s.Connections) > 100 || len(s.Probes) == 0 || len(s.Probes) > 100 {
		return r, fmt.Errorf("expected 1–100 connections and probes")
	}
	byName := map[string]Connection{}
	pairs := map[[2]uint64]bool{}
	for _, c := range s.Connections {
		key := [2]uint64{uint64(c.Link), uint64(c.Socket)}
		if !label(c.Name) || c.Link > 255 {
			return Report{}, fmt.Errorf("connections need trimmed 1–100 byte names and 8-bit links")
		}
		if _, ok := byName[c.Name]; ok || pairs[key] {
			return Report{}, fmt.Errorf("duplicate connection name or link/socket pair")
		}
		byName[c.Name] = c
		pairs[key] = true
	}
	seen := map[string]bool{}
	for _, p := range s.Probes {
		if !label(p.Name) || seen[p.Name] || p.Link > 255 {
			return Report{}, fmt.Errorf("probes need unique labels and 8-bit links")
		}
		seen[p.Name] = true
		row := Result{Name: p.Name, Candidates: []string{}, LinkPauseAffects: []string{}, ConnectionPauseAffects: []string{}}
		for _, c := range s.Connections {
			if c.Link == p.Link && (p.DestinationSocket == nil || c.Socket == *p.DestinationSocket) {
				row.Candidates = append(row.Candidates, c.Name)
			}
		}
		sort.Strings(row.Candidates)
		row.Route = "unmapped"
		if len(row.Candidates) == 1 {
			row.Route = "unique"
		} else if len(row.Candidates) > 1 {
			row.Route = "ambiguous"
		}
		row.WithLinkPause = row.Route
		row.WithConnectionPause = row.Route
		var target Connection
		if p.PauseTarget != "" {
			var ok bool
			target, ok = byName[p.PauseTarget]
			if !ok {
				return Report{}, fmt.Errorf("unknown pause target %q", p.PauseTarget)
			}
			row.ConnectionPauseAffects = append(row.ConnectionPauseAffects, target.Name)
			for _, c := range s.Connections {
				if c.Link == target.Link {
					row.LinkPauseAffects = append(row.LinkPauseAffects, c.Name)
				}
			}
			sort.Strings(row.LinkPauseAffects)
		}
		// Pausing other candidates never resolves a missing destination identifier.
		if len(row.Candidates) == 1 {
			row.WithLinkPause = "deliverable"
			row.WithConnectionPause = "deliverable"
			chosen := byName[row.Candidates[0]]
			if p.PauseTarget != "" {
				if chosen.Link == target.Link {
					row.WithLinkPause = "blocked"
				}
				if chosen.Name == target.Name {
					row.WithConnectionPause = "blocked"
				}
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Funcs(template.FuncMap{"list": func(v []string) string {
	if len(v) == 0 {
		return "none"
	}
	return strings.Join(v, ", ")
}}).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 38 · Multiplexing and pause scope</title>
<style>body{font:18px system-ui;max-width:1100px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}article{padding:1rem 1.3rem;margin:1rem 0;background:white;border:1px solid #ccd6df;border-radius:10px}dt{font-weight:600}dd{margin:0 0 .6rem}a{color:#075fa3}</style>
<h1>RFC 38 · Multiplexing and pause scope</h1>
<p>Multiple connections can share a symbolic link. Destination tags distinguish them. Each probe independently compares pausing an entire link with pausing one named connection.</p>
{{range .Results}}<article><h2>{{.Name}}</h2><dl>
<dt>Routing candidates</dt><dd>{{list .Candidates}}</dd><dt>Route</dt><dd>{{.Route}}</dd>
<dt>Link pause affects</dt><dd>{{list .LinkPauseAffects}}</dd>
<dt>Connection pause affects</dt><dd>{{list .ConnectionPauseAffects}}</dd>
<dt>Result with link pause</dt><dd>{{.WithLinkPause}}</dd>
<dt>Result with connection pause</dt><dd>{{.WithConnectionPause}}</dd>
</dl></article>{{end}}
<p>Ambiguous or unmapped destinations are never delivered. Pausing a candidate does not supply a missing destination tag. “Deliverable” means only the supplied mapping and pause checks pass.</p>
<p>This deterministic model does not transmit packets or implement historical command formats, scheduling, capacity, fairness, buffering, or a complete protocol. It illustrates a design question from RFC 38 without claiming its unresolved alternatives were standardized.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc38.html">Official RFC 38</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/multiplex38">Source, tests and instructions</a></p></html>
`))
