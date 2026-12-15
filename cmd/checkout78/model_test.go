package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func ex(a, b, doc string, defects ...Defect) Exercise {
	return Exercise{a, b, doc, "console to console checkout", defects}
}
func report(t *testing.T, s Scenario) Report {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestRegisterAggregation(t *testing.T) {
	nsp := []Defect{{"format conversion on console input", "nsp", "data format conversion"}, {"status display unclear", "nsp", "human factors"}}
	for _, c := range []struct {
		name                       string
		s                          Scenario
		conforming, defects        uint32
		sites, validated, untested int
		ncp, nspCount, other       uint32
		categories                 []Count
		pairs                      []string
		verdicts                   []bool
	}{
		{
			name: "clean single exercise", s: Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1")}},
			conforming: 1, sites: 2, validated: 1, categories: []Count{}, pairs: []string{"RAND / UCSB"}, verdicts: []bool{true},
		},
		{
			name: "NSP defects leave the NCP conforming", s: Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1", nsp...)}},
			conforming: 1, defects: 2, sites: 2, validated: 1, nspCount: 2,
			categories: []Count{{"data format conversion", 1}, {"human factors", 1}},
			pairs:      []string{"RAND / UCSB"}, verdicts: []bool{true},
		},
		{
			name: "an NCP defect fails conformance", s: Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1", Defect{"reserved opcode accepted", "ncp", "protocol conformance"}, Defect{"log missing sockets", "other", "human factors"})}},
			defects: 2, sites: 2, validated: 1, ncp: 1, other: 1,
			categories: []Count{{"human factors", 1}, {"protocol conformance", 1}},
			pairs:      []string{"RAND / UCSB"}, verdicts: []bool{false},
		},
		{
			name: "three sites leave one pair untested", s: Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1", nsp...), ex("UCSB", "UCLA", "Document #1")}},
			conforming: 2, defects: 2, sites: 3, validated: 2, untested: 1, nspCount: 2,
			categories: []Count{{"data format conversion", 1}, {"human factors", 1}},
			pairs:      []string{"RAND / UCSB", "UCLA / UCSB"}, verdicts: []bool{true, true},
		},
		{
			name: "same pair validated against two documents", s: Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1"), ex("UCSB", "RAND", "Data reconfiguration")}},
			conforming: 2, sites: 2, validated: 1, categories: []Count{},
			pairs: []string{"RAND / UCSB", "RAND / UCSB"}, verdicts: []bool{true, true},
		},
	} {
		r := report(t, c.s)
		if r.ConformingNCPs != c.conforming || r.TotalDefects != c.defects {
			t.Fatal(c.name, r.ConformingNCPs, r.TotalDefects)
		}
		if len(r.Sites) != c.sites || len(r.ValidatedPairs) != c.validated || len(r.UntestedPairs) != c.untested {
			t.Fatal(c.name, r.Sites, r.ValidatedPairs, r.UntestedPairs)
		}
		if want := []Count{{"ncp", c.ncp}, {"nsp", c.nspCount}, {"other", c.other}}; !reflect.DeepEqual(r.ByComponent, want) {
			t.Fatal(c.name, r.ByComponent, want)
		}
		if !reflect.DeepEqual(r.ByCategory, c.categories) {
			t.Fatal(c.name, r.ByCategory, c.categories)
		}
		if len(r.Results) != len(c.pairs) {
			t.Fatal(c.name, len(r.Results))
		}
		for i, row := range r.Results {
			if row.Pair != c.pairs[i] || row.NCPConformed != c.verdicts[i] {
				t.Fatal(c.name, row)
			}
			if row.NCPDefects+row.NSPDefects+row.OtherDefects != uint32(len(row.Defects)) {
				t.Fatal("defect accounting", c.name, row)
			}
		}
	}
	r := report(t, Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1"), ex("UCSB", "SRI", "Document #1")}})
	if !reflect.DeepEqual(r.Sites, []string{"RAND", "SRI", "UCSB"}) || !reflect.DeepEqual(r.ValidatedPairs, []string{"RAND / UCSB", "SRI / UCSB"}) || !reflect.DeepEqual(r.UntestedPairs, []string{"RAND / SRI"}) {
		t.Fatal("coverage view", r.Sites, r.ValidatedPairs, r.UntestedPairs)
	}
}
func TestPairOrderIndependence(t *testing.T) {
	d := Defect{"status display unclear", "nsp", "human factors"}
	forward := report(t, Scenario{[]Exercise{ex("UCSB", "RAND", "Document #1", d), ex("UCLA", "SRI", "Document #1")}})
	reversed := report(t, Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", d), ex("SRI", "UCLA", "Document #1")}})
	if !reflect.DeepEqual(forward, reversed) {
		t.Fatal("unordered pair aggregation depends on site order", forward, reversed)
	}
	if forward.ValidatedPairs[0] != "RAND / UCSB" || forward.ValidatedPairs[1] != "SRI / UCLA" {
		t.Fatal("pair naming not canonical", forward.ValidatedPairs)
	}
}
func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name string
		s    Scenario
	}{
		{"empty exercise list", Scenario{}},
		{"nil exercise list", Scenario{[]Exercise{}}},
		{"more than twenty exercises", Scenario{make([]Exercise, 21)}},
		{"same site twice", Scenario{[]Exercise{ex("RAND", "RAND", "Document #1")}}},
		{"blank site a", Scenario{[]Exercise{ex("", "RAND", "Document #1")}}},
		{"blank site b", Scenario{[]Exercise{ex("RAND", "  ", "Document #1")}}},
		{"padded site name", Scenario{[]Exercise{ex(" RAND", "UCSB", "Document #1")}}},
		{"oversized site name", Scenario{[]Exercise{ex(strings.Repeat("x", 101), "UCSB", "Document #1")}}},
		{"blank document", Scenario{[]Exercise{ex("RAND", "UCSB", "")}}},
		{"unknown defect component", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", Defect{"mystery", "imp", "protocol conformance"})}}},
		{"blank defect component", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", Defect{"mystery", "", "protocol conformance"})}}},
		{"capitalised defect component", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", Defect{"mystery", "NCP", "protocol conformance"})}}},
		{"blank defect category", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", Defect{"mystery", "ncp", ""})}}},
		{"blank defect summary", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", Defect{"", "ncp", "protocol conformance"})}}},
		{"more than twenty defects", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1", make([]Defect, 21)...)}}},
		{"duplicate pair and document", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1"), ex("RAND", "UCSB", "Document #1")}}},
		{"duplicate pair and document, sites swapped", Scenario{[]Exercise{ex("RAND", "UCSB", "Document #1"), ex("UCSB", "RAND", "Document #1")}}},
	} {
		if r, e := plan(c.s); e == nil {
			t.Fatal("accepted invalid register:", c.name, r)
		}
	}
	if _, e := plan(Scenario{make([]Exercise, 20)}); e == nil || !strings.Contains(e.Error(), "site name") {
		t.Fatal("twenty exercises should fail on site names, not the count:", e)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("exercises.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if len(r.Results) != 4 || r.ConformingNCPs != 3 || r.TotalDefects != 5 {
		t.Fatal(r.Results, r.ConformingNCPs, r.TotalDefects)
	}
	if !reflect.DeepEqual(r.ByComponent, []Count{{"ncp", 1}, {"nsp", 2}, {"other", 2}}) {
		t.Fatal(r.ByComponent)
	}
	if !reflect.DeepEqual(r.ByCategory, []Count{{"data format conversion", 2}, {"human factors", 2}, {"protocol conformance", 1}}) {
		t.Fatal(r.ByCategory)
	}
	if !reflect.DeepEqual(r.UntestedPairs, []string{"RAND / UCLA", "SRI / UCLA", "SRI / UCSB"}) {
		t.Fatal(r.UntestedPairs)
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "<td>RAND / UCLA</td><td>untested</td>") {
		t.Fatal("HTML coverage table", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"nsp\"", "\"imp\"", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	raw, _ := json.Marshal(Scenario{[]Exercise{ex("<script>alert(1)</script>", "RAND", "Document #1")}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg accepted")
	}
}
