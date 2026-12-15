package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 94 is Harslem and Heafner's reaction to RFC 86. It argues that RFC 86's
// point, vector and character repertoire is too restrictive: it excludes line
// type mode, intensity control and other control operations, its maximum
// symbol sizes are too small for Rand's large characters, symbol origins are
// the centroid rather than the lower left corner of a virtual rectangle
// enclosing the symbol, the beam cannot be advanced to the next character
// position under mode control for plotting, and a 7-bit ASCII is insufficient.
//
// Two of its constructive extensions are modelled here.
//
//	Extension 1  The display language should encompass the union of current
//	             and anticipated network graphics hardware.
//	Extension 3  Transmit definitions of graphics and then instances of their
//	             use: define a resistor once, then send instances naming the
//	             definition with attributes, typically
//	             Item Name (position, size, intensity, scaling, labeling,
//	             rotation, ...).
//
// Half (a) is the capability gap matrix: which nodes a proposed feature set
// restricts, and what the union of declared hardware features contains that
// the proposal leaves out. Half (b) is the definition-and-instance economy:
// what a drawing costs fully expanded against one definition plus N instances.
const (
	maxNodes      = 50
	maxSymbols    = 200
	maxName       = 100
	maxPrimitives = 100000
	maxBytes      = 1000000
	maxUses       = 100000
)

// Node is one network node's display hardware: the features it declares, and
// the subset of those it considers necessary to its applications.
type Node struct {
	Name     string   `json:"name"`
	Features []string `json:"features"`
	Required []string `json:"required"`
}

// Symbol is a graphic defined once, as in RFC 94's resistor example.
type Symbol struct {
	Name            string `json:"name"`
	Primitives      int64  `json:"primitives"`
	DefinitionBytes int64  `json:"definition_bytes"`
}

type Use struct {
	Symbol string `json:"symbol"`
	Count  int64  `json:"count"`
}

// Drawing uses defined symbols. PrimitiveBytes is the wire cost of one display
// primitive; InstanceBytes is the cost of one instance's attribute list.
type Drawing struct {
	Name           string `json:"name"`
	PrimitiveBytes int64  `json:"primitive_bytes"`
	InstanceBytes  int64  `json:"instance_bytes"`
	Uses           []Use  `json:"uses"`
}

type Scenario struct {
	Proposal []string `json:"proposal"`
	Nodes    []Node   `json:"nodes"`
	Symbols  []Symbol `json:"symbols"`
	Drawing  Drawing  `json:"drawing"`
}

type NodeReport struct {
	Name       string   `json:"name"`
	Features   []string `json:"declares"`
	Required   []string `json:"requires"`
	Excluded   []string `json:"excluded_required"`
	Restricted bool     `json:"restricted"`
}

type FeatureReport struct {
	Name       string   `json:"name"`
	InProposal bool     `json:"in_proposal"`
	DeclaredBy []string `json:"declared_by"`
	RequiredBy []string `json:"required_by"`
}

// Economy holds byte figures. Byte counts are exact integers; the percentage
// is one final division, never an accumulated float.
type Economy struct {
	ExpandedBytes int64    `json:"expanded_bytes"`
	DefinedBytes  int64    `json:"defined_bytes"`
	SavedBytes    int64    `json:"saved_bytes"`
	SavedPercent  *float64 `json:"saved_percent,omitempty"`
}

type SymbolReport struct {
	Name       string `json:"name"`
	Primitives int64  `json:"primitives"`
	Uses       int64  `json:"uses"`
	Economy
	// BreakEven is the smallest use count at which defining first is no more
	// expensive than expanding. Absent when an instance never costs less than
	// the primitives it replaces.
	BreakEven     *int64 `json:"break_even_uses,omitempty"`
	WorthDefining bool   `json:"worth_defining"`
}

type Totals struct {
	Economy
	Unprofitable int `json:"unprofitable_symbols"`
}

type Report struct {
	Proposal        []string        `json:"proposal"`
	Nodes           []NodeReport    `json:"nodes"`
	Features        []FeatureReport `json:"features"`
	Union           []string        `json:"union"`
	UnionMissing    []string        `json:"union_missing_from_proposal"`
	RestrictedNodes int             `json:"restricted_nodes"`
	Drawing         string          `json:"drawing,omitempty"`
	Symbols         []SymbolReport  `json:"symbols"`
	Totals          Totals          `json:"totals"`
}

func (e Economy) PercentText() string {
	if e.SavedPercent == nil {
		return "unavailable"
	}
	return fmt.Sprintf("%.1f%%", *e.SavedPercent)
}

func (s SymbolReport) BreakEvenText() string {
	if s.BreakEven == nil {
		return "never"
	}
	return fmt.Sprint(*s.BreakEven)
}

func named(s string) bool {
	return s != "" && strings.TrimSpace(s) == s && len(s) <= maxName
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// percent is nil when there is nothing to compare against, rather than zero.
func percent(saved, expanded int64) *float64 {
	if expanded == 0 {
		return nil
	}
	p := float64(saved) * 100 / float64(expanded)
	return &p
}

func plan(s Scenario) (Report, error) {
	r := Report{Proposal: []string{}, Nodes: []NodeReport{}, Features: []FeatureReport{}, Union: []string{}, UnionMissing: []string{}, Symbols: []SymbolReport{}}
	if len(s.Nodes) < 1 || len(s.Nodes) > maxNodes {
		return Report{}, fmt.Errorf("expected 1..%d nodes", maxNodes)
	}
	if len(s.Symbols) > maxSymbols {
		return Report{}, fmt.Errorf("expected at most %d symbol definitions", maxSymbols)
	}
	proposal := map[string]bool{}
	for _, f := range s.Proposal {
		if !named(f) {
			return Report{}, fmt.Errorf("blank, untrimmed or oversized proposal feature name %q", f)
		}
		proposal[f] = true
	}
	r.Proposal = sorted(proposal)

	declared, required := map[string][]string{}, map[string][]string{}
	union := map[string]bool{}
	seen := map[string]bool{}
	for _, n := range s.Nodes {
		if !named(n.Name) || seen[n.Name] {
			return Report{}, fmt.Errorf("blank, untrimmed, oversized or duplicate node name %q", n.Name)
		}
		seen[n.Name] = true
		row := NodeReport{Name: n.Name, Features: []string{}, Required: []string{}, Excluded: []string{}}
		has, wants := map[string]bool{}, map[string]bool{}
		for _, f := range n.Features {
			if !named(f) {
				return Report{}, fmt.Errorf("blank, untrimmed or oversized feature name %q declared by node %q", f, n.Name)
			}
			if !has[f] {
				has[f] = true
				union[f] = true
				declared[f] = append(declared[f], n.Name)
				row.Features = append(row.Features, f)
			}
		}
		for _, f := range n.Required {
			if !named(f) {
				return Report{}, fmt.Errorf("blank, untrimmed or oversized feature name %q required by node %q", f, n.Name)
			}
			if !has[f] {
				return Report{}, fmt.Errorf("node %q requires feature %q it does not declare", n.Name, f)
			}
			if wants[f] {
				continue
			}
			wants[f] = true
			required[f] = append(required[f], n.Name)
			row.Required = append(row.Required, f)
			if !proposal[f] {
				row.Excluded = append(row.Excluded, f)
			}
		}
		row.Restricted = len(row.Excluded) > 0
		if row.Restricted {
			r.RestrictedNodes++
		}
		r.Nodes = append(r.Nodes, row)
	}
	// Extension 1: the union of all declared hardware is the target the
	// proposal is measured against.
	r.Union = sorted(union)
	for _, f := range r.Union {
		feature := FeatureReport{Name: f, InProposal: proposal[f], DeclaredBy: declared[f], RequiredBy: required[f]}
		if feature.RequiredBy == nil {
			feature.RequiredBy = []string{}
		}
		if !feature.InProposal {
			r.UnionMissing = append(r.UnionMissing, f)
		}
		r.Features = append(r.Features, feature)
	}

	d := s.Drawing
	if d.Name != "" && !named(d.Name) {
		return Report{}, fmt.Errorf("untrimmed or oversized drawing name %q", d.Name)
	}
	if d.PrimitiveBytes < 0 || d.PrimitiveBytes > maxBytes || d.InstanceBytes < 0 || d.InstanceBytes > maxBytes {
		return Report{}, fmt.Errorf("primitive/instance byte cost outside 0..%d", maxBytes)
	}
	defs := map[string]Symbol{}
	for _, sym := range s.Symbols {
		if !named(sym.Name) {
			return Report{}, fmt.Errorf("blank, untrimmed or oversized symbol name %q", sym.Name)
		}
		if _, dup := defs[sym.Name]; dup {
			return Report{}, fmt.Errorf("duplicate symbol definition %q", sym.Name)
		}
		if sym.Primitives < 1 || sym.Primitives > maxPrimitives {
			return Report{}, fmt.Errorf("symbol %q primitive count outside 1..%d", sym.Name, maxPrimitives)
		}
		if sym.DefinitionBytes < 0 || sym.DefinitionBytes > maxBytes {
			return Report{}, fmt.Errorf("symbol %q definition byte cost outside 0..%d", sym.Name, maxBytes)
		}
		defs[sym.Name] = sym
	}
	if len(d.Uses) > 0 && len(defs) == 0 {
		return Report{}, fmt.Errorf("drawing supplied with no symbol definitions")
	}
	uses := map[string]int64{}
	for _, u := range d.Uses {
		if _, ok := defs[u.Symbol]; !ok {
			return Report{}, fmt.Errorf("drawing uses symbol %q with no definition", u.Symbol)
		}
		if u.Count < 0 || u.Count > maxUses {
			return Report{}, fmt.Errorf("symbol %q use count outside 0..%d", u.Symbol, maxUses)
		}
		uses[u.Symbol] += u.Count
		if uses[u.Symbol] > maxUses {
			return Report{}, fmt.Errorf("symbol %q use count outside 0..%d", u.Symbol, maxUses)
		}
	}
	r.Drawing = d.Name
	// Extension 3: one definition plus N instances against N expansions.
	for _, sym := range s.Symbols {
		n := uses[sym.Name]
		expansion := sym.Primitives * d.PrimitiveBytes
		row := SymbolReport{Name: sym.Name, Primitives: sym.Primitives, Uses: n}
		row.ExpandedBytes = n * expansion
		row.DefinedBytes = sym.DefinitionBytes + n*d.InstanceBytes
		row.SavedBytes = row.ExpandedBytes - row.DefinedBytes
		row.SavedPercent = percent(row.SavedBytes, row.ExpandedBytes)
		if gain := expansion - d.InstanceBytes; gain > 0 {
			// Ceiling division: a tie falls to defining, so break-even is the
			// first count at which defining costs no more than expanding.
			even := (sym.DefinitionBytes + gain - 1) / gain
			row.BreakEven = &even
			row.WorthDefining = n >= even
		}
		if !row.WorthDefining {
			r.Totals.Unprofitable++
		}
		r.Totals.ExpandedBytes += row.ExpandedBytes
		r.Totals.DefinedBytes += row.DefinedBytes
		r.Totals.SavedBytes += row.SavedBytes
		r.Symbols = append(r.Symbols, row)
	}
	r.Totals.SavedPercent = percent(r.Totals.SavedBytes, r.Totals.ExpandedBytes)
	return r, nil
}

var page = template.Must(template.New("report").Funcs(template.FuncMap{"join": strings.Join}).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 94 · Capability gaps and definition economy</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}.no{color:#8a2b2b}</style>
<h1>RFC 94 · Capability gaps and definition economy</h1>
<p>In February 1971 Harslem and Heafner at RAND read RFC 86, which proposed a standard data stream for driving a graphics display across the network, and replied that it was drawn too narrowly. They liked the method, but not the repertoire. RFC 86 offered five list items built from points, vectors and characters; RAND's own display could do more, and so could the hardware at other ARPA-sponsored sites.</p>
<p>Their complaints were concrete. Point, vector and character capability excludes line type mode and intensity control. The maximum symbol sizes are too small for RAND's large characters. The origin of a symbol is its centroid rather than the lower left corner of a virtual rectangle around it. Under mode control for plotting, the beam cannot be advanced to the next character position. A 7-bit ASCII is insufficient. In short, a terminal built to a standard that small cannot use the features its users depend on, and &ldquo;some programs simply won't be used&rdquo;.</p>
<p>They proposed, among other things, that the display language should encompass the <em>union</em> of current and anticipated network graphics hardware, and that programs should transmit definitions of graphics and then instances of their use: define a resistor once, then send its name with attributes &mdash; position, size, intensity, scaling, labeling, rotation. This report applies both ideas to supplied figures. The first half asks which nodes a proposed feature set shuts out. The second asks what defining once and instancing saves in bytes.</p>

<article><h2>Proposed display language</h2>
<p>Features: {{if .Proposal}}{{join .Proposal ", "}}{{else}}none{{end}}</p>
<p>Restricted nodes: {{.RestrictedNodes}} of {{len .Nodes}} · Union of declared hardware features: {{len .Union}} · Union members the proposal omits: {{if .UnionMissing}}{{join .UnionMissing ", "}}{{else}}none{{end}}</p></article>

<article><h2>Capability gap by node</h2>
<table><thead><tr><th>Node</th><th>Declares</th><th>Requires</th><th>Required but excluded</th><th>Restricted</th></tr></thead><tbody>
{{range .Nodes}}<tr><td>{{.Name}}</td><td>{{join .Features ", "}}</td><td>{{join .Required ", "}}</td><td>{{if .Excluded}}{{join .Excluded ", "}}{{else}}&mdash;{{end}}</td><td>{{if .Restricted}}<span class="no">yes</span>{{else}}no{{end}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Capability gap by feature</h2>
<table><thead><tr><th>Feature</th><th>In proposal</th><th>Declared by</th><th>Needed by</th></tr></thead><tbody>
{{range .Features}}<tr><td>{{.Name}}</td><td>{{if .InProposal}}yes{{else}}<span class="no">no</span>{{end}}</td><td>{{join .DeclaredBy ", "}}</td><td>{{if .RequiredBy}}{{join .RequiredBy ", "}}{{else}}&mdash;{{end}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Definition and instance economy{{if .Drawing}} &mdash; {{.Drawing}}{{end}}</h2>
<table><thead><tr><th>Symbol</th><th>Primitives</th><th>Uses</th><th>Expanded bytes</th><th>Defined bytes</th><th>Saved</th><th>Saved %</th><th>Break-even uses</th><th>Worth defining</th></tr></thead><tbody>
{{range .Symbols}}<tr><td>{{.Name}}</td><td>{{.Primitives}}</td><td>{{.Uses}}</td><td>{{.ExpandedBytes}}</td><td>{{.DefinedBytes}}</td><td>{{.SavedBytes}}</td><td>{{.PercentText}}</td><td>{{.BreakEvenText}}</td><td>{{if .WorthDefining}}yes{{else}}<span class="no">no</span>{{end}}</td></tr>{{end}}
<tr><td><strong>Total</strong></td><td></td><td></td><td><strong>{{.Totals.ExpandedBytes}}</strong></td><td><strong>{{.Totals.DefinedBytes}}</strong></td><td><strong>{{.Totals.SavedBytes}}</strong></td><td><strong>{{.Totals.PercentText}}</strong></td><td></td><td>{{.Totals.Unprofitable}} not worth defining</td></tr></tbody></table></article>

<p>Expanded cost sends every primitive of a symbol on every use. Defined cost sends the definition once and then one attribute list per instance. Break-even is the smallest use count at which defining costs no more than expanding; a tie falls to defining, so a symbol used exactly its break-even number of times counts as worth defining. A symbol used fewer times than that is a finding, not an error: below break-even the definition never pays for itself.</p>
<p>The byte costs here are supplied input, not measurements of any real display hardware, and no wire format is implied: RFC 94 proposes none. Nothing is drawn and no stream is decoded. Feature names are opaque strings compared exactly, so this model cannot tell that one node's feature partly covers another's. Educational model, not historical compliance.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc94.txt">Official RFC 94</a> · <a href="https://www.rfc-editor.org/rfc/rfc86.txt">RFC 86, the note it comments on</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
