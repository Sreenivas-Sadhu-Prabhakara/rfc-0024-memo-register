package main

import (
	"fmt"
	"html/template"
	"sort"
	"strconv"
	"strings"
)

// Space is the inclusive link-number space a calculation runs over.
type Space struct {
	First int `json:"first"`
	Last  int `json:"last"`
}

// Range is one named reserved or assigned block of link numbers.
type Range struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Claim string `json:"claim,omitempty"`
}

// Reading is one calculation: the subset of ranges it took into account.
type Reading struct {
	Name   string   `json:"name"`
	Ranges []string `json:"ranges"`
	Note   string   `json:"note,omitempty"`
}

type Scenario struct {
	Space    Space     `json:"space"`
	Ranges   []Range   `json:"ranges"`
	Readings []Reading `json:"readings"`
}

type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
	Links int `json:"links"`
}

type Result struct {
	Name      string   `json:"name"`
	Note      string   `json:"note,omitempty"`
	Ranges    []string `json:"ranges"`
	Assigned  int      `json:"assigned_links"`
	FreeLinks int      `json:"free_links"`
	Free      []Span   `json:"free_ranges"`
	Highest   *int     `json:"highest_unassigned_link,omitempty"`
}

type Difference struct {
	From     string `json:"from"`
	To       string `json:"to"`
	FromHigh *int   `json:"from_highest_unassigned_link,omitempty"`
	ToHigh   *int   `json:"to_highest_unassigned_link,omitempty"`
	Links    *int   `json:"difference_links,omitempty"`
}

type Report struct {
	Space       Space        `json:"space"`
	SpaceLinks  int          `json:"space_links"`
	Ranges      []Range      `json:"ranges"`
	AllRanges   Result       `json:"all_ranges"`
	Readings    []Result     `json:"readings"`
	Differences []Difference `json:"differences"`
}

const (
	maxSpaceLinks = 65536
	maxRanges     = 100
	maxReadings   = 20
)

func (s Span) Text() string {
	if s.Start == s.End {
		return strconv.Itoa(s.Start)
	}
	return fmt.Sprintf("%d-%d", s.Start, s.End)
}

func (r Result) HighestText() string {
	if r.Highest == nil {
		return "none; every link is assigned"
	}
	return strconv.Itoa(*r.Highest)
}

func (r Result) FreeText() string {
	if len(r.Free) == 0 {
		return "none"
	}
	parts := make([]string, len(r.Free))
	for i, s := range r.Free {
		parts[i] = s.Text()
	}
	return strings.Join(parts, ", ")
}

func (r Result) RangeText() string {
	if len(r.Ranges) == 0 {
		return "none"
	}
	return strings.Join(r.Ranges, "; ")
}

func (d Difference) LinksText() string {
	if d.Links == nil {
		return "not comparable; one reading leaves no free link"
	}
	return strconv.Itoa(*d.Links)
}

// free returns the unassigned spans of sp once every range in rs is removed,
// counting overlaps once and merging adjacent ranges.
func free(sp Space, rs []Range) []Span {
	sorted := append([]Range(nil), rs...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })
	spans := []Span{}
	next := sp.First
	for _, rg := range sorted {
		if rg.Start > next {
			spans = append(spans, Span{next, rg.Start - 1, rg.Start - next})
		}
		if rg.End >= next {
			next = rg.End + 1
		}
	}
	if next <= sp.Last {
		spans = append(spans, Span{next, sp.Last, sp.Last - next + 1})
	}
	return spans
}

func measure(name, note string, names []string, sp Space, size int, rs []Range) Result {
	if names == nil {
		names = []string{}
	}
	r := Result{Name: name, Note: note, Ranges: names, Free: free(sp, rs)}
	for _, s := range r.Free {
		r.FreeLinks += s.Links
	}
	r.Assigned = size - r.FreeLinks
	if n := len(r.Free); n > 0 {
		highest := r.Free[n-1].End
		r.Highest = &highest
	}
	return r
}

func plan(s Scenario) (Report, error) {
	if s.Space.First < 0 {
		return Report{}, fmt.Errorf("link space starts at %d; a link number cannot be negative", s.Space.First)
	}
	if s.Space.First > s.Space.Last {
		return Report{}, fmt.Errorf("link space %d..%d is empty; the first number must not exceed the last", s.Space.First, s.Space.Last)
	}
	if s.Space.Last-s.Space.First > maxSpaceLinks-1 {
		return Report{}, fmt.Errorf("link space %d..%d exceeds this lab's bound of %d links", s.Space.First, s.Space.Last, maxSpaceLinks)
	}
	size := s.Space.Last - s.Space.First + 1
	if len(s.Ranges) == 0 {
		return Report{}, fmt.Errorf("no ranges given; a highest-unassigned-link calculation needs the assignment table it reads")
	}
	if len(s.Ranges) > maxRanges {
		return Report{}, fmt.Errorf("%d ranges exceeds the bound of %d", len(s.Ranges), maxRanges)
	}
	known := map[string]int{}
	for i, rg := range s.Ranges {
		if strings.TrimSpace(rg.Name) == "" {
			return Report{}, fmt.Errorf("range %d has a blank name", i+1)
		}
		if _, dup := known[rg.Name]; dup {
			return Report{}, fmt.Errorf("range %q is declared twice; readings name ranges, so the names must be unique", rg.Name)
		}
		if rg.Start > rg.End {
			return Report{}, fmt.Errorf("range %q runs %d..%d; the start must not exceed the end", rg.Name, rg.Start, rg.End)
		}
		if rg.Start < s.Space.First || rg.End > s.Space.Last {
			return Report{}, fmt.Errorf("range %q covers %d..%d, outside the link space %d..%d", rg.Name, rg.Start, rg.End, s.Space.First, s.Space.Last)
		}
		known[rg.Name] = i
	}
	if len(s.Readings) == 0 {
		return Report{}, fmt.Errorf("no readings given; the lab compares calculations, so it needs at least one")
	}
	if len(s.Readings) > maxReadings {
		return Report{}, fmt.Errorf("%d readings exceeds the bound of %d", len(s.Readings), maxReadings)
	}
	all := make([]string, len(s.Ranges))
	for i, rg := range s.Ranges {
		all[i] = rg.Name
	}
	r := Report{
		Space:       s.Space,
		SpaceLinks:  size,
		Ranges:      s.Ranges,
		AllRanges:   measure("Every declared range", "", all, s.Space, size, s.Ranges),
		Readings:    []Result{},
		Differences: []Difference{},
	}
	for i, rd := range s.Readings {
		if strings.TrimSpace(rd.Name) == "" {
			return Report{}, fmt.Errorf("reading %d has a blank name", i+1)
		}
		chosen := []Range{}
		for _, name := range rd.Ranges {
			j, ok := known[name]
			if !ok {
				return Report{}, fmt.Errorf("reading %q names range %q, which is not declared", rd.Name, name)
			}
			chosen = append(chosen, s.Ranges[j])
		}
		r.Readings = append(r.Readings, measure(rd.Name, rd.Note, rd.Ranges, s.Space, size, chosen))
	}
	for i := 1; i < len(r.Readings); i++ {
		a, b := r.Readings[i-1], r.Readings[i]
		d := Difference{From: a.Name, To: b.Name, FromHigh: a.Highest, ToHigh: b.Highest}
		if a.Highest != nil && b.Highest != nil {
			gap := *a.Highest - *b.Highest
			if gap < 0 {
				gap = -gap
			}
			d.Links = &gap
		}
		r.Differences = append(r.Differences, d)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 104 &middot; Highest unassigned link calculator</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.note{background:#fff6e5;border:1px solid #e3c88a;padding:.8rem 1rem}</style>
<h1>RFC 104 &middot; Highest unassigned link calculator</h1>
<p>RFC 104, <em>Link 191</em>, by Jon Postel and Charley Crocker of UCLA, is dated 25 February 1971. It is one paragraph. At the Network meeting at the University of Illinois it was agreed to reserve a link for use in measurements, and the link chosen was the highest unassigned link. That number was <strong>incorrectly calculated to be 223</strong>. The correct number is <strong>191</strong>. Link 191 was therefore assigned for measurement use, and use of it was to be cleared with the Liaison Officer at the Network Measurement Center.</p>
<p>The note is an arithmetic correction, so this lab makes the arithmetic reproducible. Give it a link-number space and a set of named reserved or assigned ranges. It removes those ranges from the space, lists what is left free, and reports the highest link number still unassigned. Then give it <em>readings</em>: each reading names the subset of ranges that one particular calculation took into account. Two readings that differ by a single overlooked block return two different answers, and the table below shows how many links apart they land.</p>
<p>The published numbers differ by <code>223 - 191 = 32</code>. That is an observation the two numbers support on their own: a correction of exactly 32 links is consistent with a block of 32 links having been left out of the first calculation. It is not a claim about what RFC 104 says.</p>
<div class="note"><p><strong>Two things this page does not know.</strong> RFC 104 gives <em>no reason</em> for the miscalculation; the cause is not recorded in the document, and nothing here should be read as explaining it. RFC 104 also gives no link assignment table. The ranges below are <strong>illustrative reconstructions, invented for this lab</strong> and chosen so that the two readings reproduce the published arithmetic. They are not the 1971 assignments.</p></div>

<h2>Link space {{.Space.First}}&ndash;{{.Space.Last}} ({{.SpaceLinks}} links)</h2>
<table><caption>Declared ranges (illustrative)</caption>
<thead><tr><th scope="col">Range</th><th scope="col">Links</th><th scope="col">Claimed by or for</th></tr></thead>
<tbody>{{range .Ranges}}<tr><td>{{.Name}}</td><td>{{.Start}}&ndash;{{.End}}</td><td>{{if .Claim}}{{.Claim}}{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>

<h2>Readings side by side</h2>
<table>
<thead><tr><th scope="col">Reading</th><th scope="col">Ranges counted</th><th scope="col">Assigned links</th><th scope="col">Free links</th><th scope="col">Free ranges</th><th scope="col">Highest unassigned link</th></tr></thead>
<tbody>{{range .Readings}}<tr><td>{{.Name}}{{if .Note}}<br><small>{{.Note}}</small>{{end}}</td><td>{{.RangeText}}</td><td>{{.Assigned}}</td><td>{{.FreeLinks}}</td><td>{{.FreeText}}</td><td><strong>{{.HighestText}}</strong></td></tr>
{{end}}</tbody></table>

{{if .Differences}}<h2>Difference between consecutive readings</h2>
<table>
<thead><tr><th scope="col">From</th><th scope="col">To</th><th scope="col">Highest unassigned, from</th><th scope="col">Highest unassigned, to</th><th scope="col">Links apart</th></tr></thead>
<tbody>{{range .Differences}}<tr><td>{{.From}}</td><td>{{.To}}</td><td>{{if .FromHigh}}{{.FromHigh}}{{else}}none{{end}}</td><td>{{if .ToHigh}}{{.ToHigh}}{{else}}none{{end}}</td><td><strong>{{.LinksText}}</strong></td></tr>
{{end}}</tbody></table>{{end}}

<h2>Counting every declared range</h2>
<p>Taking all {{len .Ranges}} declared ranges into account, {{.AllRanges.Assigned}} links are assigned and {{.AllRanges.FreeLinks}} are free ({{.AllRanges.FreeText}}). The highest unassigned link is <strong>{{.AllRanges.HighestText}}</strong>.</p>

<h2>What the model does and does not do</h2>
<p>Overlapping ranges are counted once, not twice, and ranges that touch are merged. A reading that leaves no free link at all is reported as having no highest unassigned link; that is a result, not an error. Arithmetic is integer throughout. A range outside the space, a start above its end, an empty space, a blank name, a reading naming a range that does not exist, and spaces or collections past the stated bounds are rejected with an error rather than a guess. The lab does not model link semantics, the 1971 assignment process, or any real reservation: no link is actually reserved by running it.</p>
<p>These are historical documents, not production protocol recommendations.</p>
<p>Static saved Go output; there is no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc104.txt">Official RFC 104</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
</html>
`))
