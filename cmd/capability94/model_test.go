package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// base is a minimal valid scenario: one supported node, one profitable symbol.
func base() Scenario {
	return Scenario{
		Proposal: []string{"move beam", "draw vector"},
		Nodes:    []Node{{"terminal", []string{"move beam", "draw vector"}, []string{"move beam"}}},
		Symbols:  []Symbol{{"resistor", 8, 60}},
		Drawing:  Drawing{"schematic", 5, 12, []Use{{"resistor", 24}}},
	}
}

func inspect(t *testing.T, s Scenario) Report {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r
}

func one(primitives, definition, primitiveBytes, instanceBytes, uses int64) Scenario {
	s := base()
	s.Symbols = []Symbol{{"symbol", primitives, definition}}
	s.Drawing = Drawing{"drawing", primitiveBytes, instanceBytes, []Use{{"symbol", uses}}}
	return s
}

func TestCapabilityGapMatrix(t *testing.T) {
	s := base()
	s.Nodes = []Node{
		{"rand", []string{"move beam", "draw vector", "intensity control"}, []string{"move beam", "intensity control"}},
		{"imlac", []string{"move beam", "draw vector"}, []string{"move beam", "draw vector"}},
		{"utah", []string{"move beam", "draw vector", "rotation"}, []string{"draw vector"}},
	}
	r := inspect(t, s)
	if r.RestrictedNodes != 1 {
		t.Fatal("restricted count", r.RestrictedNodes)
	}
	// Restricted by exactly one excluded required feature.
	if n := r.Nodes[0]; !n.Restricted || len(n.Excluded) != 1 || n.Excluded[0] != "intensity control" {
		t.Fatal("rand gap", n)
	}
	// Fully supported: every required feature is in the proposal.
	for _, n := range r.Nodes[1:] {
		if n.Restricted || len(n.Excluded) != 0 {
			t.Fatal("unexpected gap", n)
		}
	}
	// Extension 1: the union holds features no single node declares alone.
	want := []string{"draw vector", "intensity control", "move beam", "rotation"}
	if strings.Join(r.Union, "|") != strings.Join(want, "|") {
		t.Fatal("union", r.Union)
	}
	for _, n := range r.Nodes {
		if len(n.Features) >= len(r.Union) {
			t.Fatal("a node declares the whole union, union test is vacuous", n)
		}
	}
	if strings.Join(r.UnionMissing, "|") != "intensity control|rotation" {
		t.Fatal("union members missing from proposal", r.UnionMissing)
	}
	if strings.Join(r.Proposal, "|") != "draw vector|move beam" {
		t.Fatal("proposal", r.Proposal)
	}
	for _, w := range []FeatureReport{
		{"draw vector", true, []string{"rand", "imlac", "utah"}, []string{"imlac", "utah"}},
		{"intensity control", false, []string{"rand"}, []string{"rand"}},
		{"move beam", true, []string{"rand", "imlac", "utah"}, []string{"rand", "imlac"}},
		{"rotation", false, []string{"utah"}, []string{}},
	} {
		var got FeatureReport
		for _, f := range r.Features {
			if f.Name == w.Name {
				got = f
			}
		}
		if got.InProposal != w.InProposal || strings.Join(got.DeclaredBy, "|") != strings.Join(w.DeclaredBy, "|") || strings.Join(got.RequiredBy, "|") != strings.Join(w.RequiredBy, "|") {
			t.Fatal("feature row", got, "want", w)
		}
	}
}

// A tie falls to defining: at exactly the break-even use count the definition
// costs no more than the expansion, and the symbol counts as worth defining.
func TestDefinitionInstanceEconomy(t *testing.T) {
	for _, c := range []struct {
		label                                            string
		primitives, definition, primitiveBytes, instance int64
		uses, expanded, defined, saved                   int64
		breakEven                                        string
		worth, hasPercent                                bool
		percent                                          float64
	}{
		{"resistor pays off", 8, 60, 5, 12, 24, 960, 348, 612, "3", true, true, 63.75},
		{"capacitor pays off", 4, 34, 5, 12, 12, 240, 178, 62, "5", true, true, 62 * 100.0 / 240},
		{"used once", 14, 96, 5, 12, 1, 70, 108, -38, "2", false, true, -38 * 100.0 / 70},
		{"exact tie goes to defining", 2, 12, 5, 4, 2, 20, 20, 0, "2", true, true, 0},
		{"one use below the tie", 2, 12, 5, 4, 1, 10, 16, -6, "2", false, true, -60},
		{"break-even rounds up", 2, 13, 5, 4, 3, 30, 25, 5, "3", true, true, 5 * 100.0 / 30},
		{"instance never cheaper than primitives", 2, 20, 5, 12, 6, 60, 92, -32, "never", false, true, -32 * 100.0 / 60},
		{"defined but unused", 8, 60, 5, 12, 0, 0, 60, -60, "3", false, false, 0},
	} {
		r := inspect(t, one(c.primitives, c.definition, c.primitiveBytes, c.instance, c.uses))
		got := r.Symbols[0]
		if got.Uses != c.uses || got.ExpandedBytes != c.expanded || got.DefinedBytes != c.defined || got.SavedBytes != c.saved {
			t.Fatal(c.label, "bytes", got)
		}
		if got.BreakEvenText() != c.breakEven || got.WorthDefining != c.worth {
			t.Fatal(c.label, "break-even", got.BreakEvenText(), got.WorthDefining)
		}
		if c.hasPercent {
			if got.SavedPercent == nil || math.Abs(*got.SavedPercent-c.percent) > 1e-12 {
				t.Fatal(c.label, "percent", got.PercentText())
			}
		} else if got.SavedPercent != nil || got.PercentText() != "unavailable" {
			t.Fatal(c.label, "invented a percentage", got.PercentText())
		}
		unprofitable := 0
		if !c.worth {
			unprofitable = 1
		}
		if r.Totals.ExpandedBytes != c.expanded || r.Totals.DefinedBytes != c.defined || r.Totals.SavedBytes != c.saved || r.Totals.Unprofitable != unprofitable {
			t.Fatal(c.label, "totals", r.Totals)
		}
	}
}

// Byte counts stay exact integers: these figures are not representable in
// float64, so any floating-point accumulation would change them.
func TestByteCountsUseIntegerArithmetic(t *testing.T) {
	s := one(99999, 1, 999999, 1, 99999)
	s.Symbols = append(s.Symbols, Symbol{"second", 99999, 1})
	s.Drawing.Uses = append(s.Drawing.Uses, Use{"second", 99999})
	r := inspect(t, s)
	const expanded, defined = 9999790001199999, 100000
	for _, got := range r.Symbols {
		if got.ExpandedBytes != expanded || got.DefinedBytes != defined || got.SavedBytes != expanded-defined {
			t.Fatal("inexact byte count", got)
		}
		if int64(float64(expanded)) == expanded {
			t.Fatal("test figure survives float64, it proves nothing")
		}
	}
	if r.Totals.ExpandedBytes != 2*expanded || r.Totals.DefinedBytes != 2*defined || r.Totals.SavedBytes != 2*(expanded-defined) {
		t.Fatal("inexact totals", r.Totals)
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		label  string
		change func(*Scenario)
	}{
		{"no nodes", func(s *Scenario) { s.Nodes = nil }},
		{"too many nodes", func(s *Scenario) { s.Nodes = make([]Node, maxNodes+1) }},
		{"blank node name", func(s *Scenario) { s.Nodes[0].Name = "" }},
		{"untrimmed node name", func(s *Scenario) { s.Nodes[0].Name = " terminal" }},
		{"duplicate node name", func(s *Scenario) { s.Nodes = append(s.Nodes, s.Nodes[0]) }},
		{"blank proposal feature", func(s *Scenario) { s.Proposal = append(s.Proposal, "") }},
		{"blank declared feature", func(s *Scenario) { s.Nodes[0].Features = append(s.Nodes[0].Features, " ") }},
		{"blank required feature", func(s *Scenario) { s.Nodes[0].Required = append(s.Nodes[0].Required, "") }},
		{"required feature not declared", func(s *Scenario) { s.Nodes[0].Required = append(s.Nodes[0].Required, "intensity control") }},
		{"drawing without definitions", func(s *Scenario) { s.Symbols = nil }},
		{"undefined symbol used", func(s *Scenario) { s.Drawing.Uses[0].Symbol = "capacitor" }},
		{"blank symbol name", func(s *Scenario) { s.Symbols[0].Name = " " }},
		{"duplicate symbol name", func(s *Scenario) { s.Symbols = append(s.Symbols, s.Symbols[0]) }},
		{"too many symbols", func(s *Scenario) { s.Symbols = make([]Symbol, maxSymbols+1) }},
		{"zero primitives", func(s *Scenario) { s.Symbols[0].Primitives = 0 }},
		{"negative primitives", func(s *Scenario) { s.Symbols[0].Primitives = -1 }},
		{"oversized primitives", func(s *Scenario) { s.Symbols[0].Primitives = maxPrimitives + 1 }},
		{"negative definition bytes", func(s *Scenario) { s.Symbols[0].DefinitionBytes = -1 }},
		{"negative primitive bytes", func(s *Scenario) { s.Drawing.PrimitiveBytes = -1 }},
		{"negative instance bytes", func(s *Scenario) { s.Drawing.InstanceBytes = -1 }},
		{"oversized byte cost", func(s *Scenario) { s.Drawing.PrimitiveBytes = maxBytes + 1 }},
		{"negative use count", func(s *Scenario) { s.Drawing.Uses[0].Count = -1 }},
		{"oversized use count", func(s *Scenario) { s.Drawing.Uses[0].Count = maxUses + 1 }},
		{"use counts summing past the cap", func(s *Scenario) {
			s.Drawing.Uses = []Use{{"resistor", maxUses}, {"resistor", 1}}
		}},
		{"untrimmed drawing name", func(s *Scenario) { s.Drawing.Name = "schematic " }},
	} {
		s := base()
		c.change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid scenario:", c.label)
		}
	}
	// A restricted node and an unprofitable symbol are findings, not errors.
	s := base()
	s.Nodes[0].Features = append(s.Nodes[0].Features, "intensity control")
	s.Nodes[0].Required = append(s.Nodes[0].Required, "intensity control")
	s.Drawing.Uses[0].Count = 1
	r := inspect(t, s)
	if r.RestrictedNodes != 1 || r.Totals.Unprofitable != 1 {
		t.Fatal("findings reported as success", r)
	}
	// No drawing at all is valid; the capability half still reports.
	s = base()
	s.Symbols, s.Drawing = nil, Drawing{}
	if r = inspect(t, s); len(r.Symbols) != 0 || r.Drawing != "" || r.Totals.SavedPercent != nil {
		t.Fatal("empty drawing", r)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("nodes.json")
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
	if len(r.Nodes) != 4 || r.RestrictedNodes != 2 || len(r.Union) != 13 || len(r.UnionMissing) != 8 {
		t.Fatal("sample capability matrix", r.RestrictedNodes, r.Union, r.UnionMissing)
	}
	if n := r.Nodes[2]; n.Name != "Utah anticipated hardware" || !n.Restricted || len(n.Excluded) != 1 || n.Excluded[0] != "line type mode" {
		t.Fatal("sample node restricted by one feature", n)
	}
	if r.Totals.ExpandedBytes != 1330 || r.Totals.DefinedBytes != 726 || r.Totals.SavedBytes != 604 || r.Totals.Unprofitable != 2 {
		t.Fatal("sample totals", r.Totals)
	}
	if r.Totals.SavedPercent == nil || math.Abs(*r.Totals.SavedPercent-604*100.0/1330) > 1e-12 {
		t.Fatal("sample saving percentage", r.Totals.PercentText())
	}
	for i, w := range []struct {
		uses, saved int64
		breakEven   string
		worth       bool
	}{{24, 612, "3", true}, {12, 62, "5", true}, {1, -38, "2", false}, {6, -32, "never", false}} {
		if s := r.Symbols[i]; s.Uses != w.uses || s.SavedBytes != w.saved || s.BreakEvenText() != w.breakEven || s.WorthDefining != w.worth {
			t.Fatal("sample symbol", s)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "63.8%") || !strings.Contains(out.String(), "never") {
		t.Fatal("HTML economy formatting", e)
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537), strings.Replace(string(data), `"primitives": 8`, `"primitives": -8`, 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := base()
	s.Nodes[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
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
		t.Fatal(fmt.Sprint("unexpected arg accepted"))
	}
}
