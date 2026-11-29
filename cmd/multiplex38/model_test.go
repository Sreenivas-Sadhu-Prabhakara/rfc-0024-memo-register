package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func ptr(n uint32) *uint32 { return &n }
func base() Scenario {
	return Scenario{Connections: []Connection{{"batch", 7, 100}, {"balance", 7, 200}, {"audit", 8, 300}}, Probes: []Probe{{"probe", 7, ptr(200), "batch"}}}
}
func inspect(t *testing.T, s Scenario) Report {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestRoutesAndPauseScopes(t *testing.T) {
	for _, tc := range []struct {
		link                        uint16
		socket                      *uint32
		route, linkPause, connPause string
	}{
		{7, nil, "ambiguous", "ambiguous", "ambiguous"},
		{7, ptr(200), "unique", "blocked", "deliverable"},
		{7, ptr(100), "unique", "blocked", "blocked"},
		{8, ptr(300), "unique", "deliverable", "deliverable"},
		{7, ptr(999), "unmapped", "unmapped", "unmapped"},
	} {
		s := base()
		s.Probes = []Probe{{"probe", tc.link, tc.socket, "batch"}}
		r := inspect(t, s).Results[0]
		if r.Route != tc.route || r.WithLinkPause != tc.linkPause || r.WithConnectionPause != tc.connPause {
			t.Fatal(r)
		}
		if !reflect.DeepEqual(r.LinkPauseAffects, []string{"balance", "batch"}) || !reflect.DeepEqual(r.ConnectionPauseAffects, []string{"batch"}) {
			t.Fatal("scope", r)
		}
	}
}
func TestTagsAndDeterminism(t *testing.T) {
	s := base()
	s.Connections = append(s.Connections, Connection{"same-tag-other-link", 9, 200})
	r := inspect(t, s)
	if !reflect.DeepEqual(r.Results[0].Candidates, []string{"balance"}) {
		t.Fatal("link excluded from routing key")
	}
	s.Connections[0], s.Connections[3] = s.Connections[3], s.Connections[0]
	if !reflect.DeepEqual(r, inspect(t, s)) {
		t.Fatal("configuration order changed result")
	}
	s = Scenario{[]Connection{{"zero", 0, 0}, {"max", 255, ^uint32(0)}}, []Probe{{"explicit-zero", 0, ptr(0), ""}, {"maximum", 255, ptr(^uint32(0)), ""}}}
	for _, v := range inspect(t, s).Results {
		if v.Route != "unique" || v.WithLinkPause != "deliverable" {
			t.Fatal(v)
		}
	}
}
func TestInvalidInput(t *testing.T) {
	for _, change := range []func(*Scenario){
		func(s *Scenario) { s.Connections = nil }, func(s *Scenario) { s.Probes = nil },
		func(s *Scenario) { s.Connections = append(s.Connections, s.Connections[0]) },
		func(s *Scenario) { s.Connections = append(s.Connections, Connection{"other", 7, 100}) },
		func(s *Scenario) { s.Connections[0].Link = 256 }, func(s *Scenario) { s.Probes[0].Link = 256 },
		func(s *Scenario) { s.Probes[0].PauseTarget = "missing" }, func(s *Scenario) { s.Probes = append(s.Probes, s.Probes[0]) },
		func(s *Scenario) { s.Connections[0].Name = " " }, func(s *Scenario) { s.Probes[0].Name = strings.Repeat("x", 101) },
		func(s *Scenario) { s.Probes = make([]Probe, 101) },
	} {
		s := base()
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("topology.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 5 || r.Results[1].WithConnectionPause != "deliverable" {
		t.Fatal("JSON", e)
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "ambiguous") {
		t.Fatal("HTML", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":true}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"socket\": 100", "\"socket\": 4294967296", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := base()
	s.Probes[0].Name = "<script>alert(1)</script>"
	b, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(b), &out); e != nil || strings.Contains(out.String(), "<script>") {
		t.Fatal("escaping", e)
	}
}
