package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 100 partitions the NWG/RFC series into nine categories, names the
// official document (if any) for each, marks every note current, obsolete or
// superseded, identifies a minimum subset of notes defining "current status",
// and then lists the notes twice: once by category, and again by number with a
// cross-reference back to the categories. Two hand-built listings of the same
// membership are exactly the pair that drifts apart, so this auditor checks
// them against each other and against the statuses and the subset.
const (
	statusCurrent    = "current"
	statusObsolete   = "obsolete"
	statusSuperseded = "superseded"

	maxCategories = 20
	maxNotes      = 500
)

// Note is one entry of the guide's note register with its marked status.
type Note struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	// SupersededBy names the note that replaced this one. Required when the
	// status is superseded; it may name a note the guide does not hold, which
	// is a finding rather than an error.
	SupersededBy string `json:"superseded_by,omitempty"`
}

// Category is one category of the by-category listing.
type Category struct {
	Name string `json:"name"`
	// Official is the category's official document. Empty means none is
	// identified, which RFC 100 states outright for several categories.
	Official string   `json:"official_document,omitempty"`
	Notes    []string `json:"notes"`
}

// IndexEntry is one line of the separate by-number listing: a note and the
// categories that listing says it belongs to.
type IndexEntry struct {
	Note       string   `json:"note"`
	Categories []string `json:"categories"`
}

type Scenario struct {
	Categories []Category   `json:"categories"`
	Notes      []Note       `json:"notes"`
	Subset     []string     `json:"minimum_subset"`
	ByNumber   []IndexEntry `json:"by_number_index"`
}

// SubsetDefect is a minimum-subset member that is not marked current. The
// subset is meant to define current status, so such a member is a defect.
type SubsetDefect struct {
	Note         string `json:"note"`
	Status       string `json:"status"`
	SupersededBy string `json:"superseded_by,omitempty"`
}

// Disagreement is one note/category pair that only one of the two listings has.
type Disagreement struct {
	Note     string `json:"note"`
	Category string `json:"category"`
}

type CrossListed struct {
	Note       string   `json:"note"`
	Categories []string `json:"categories"`
}

// Chain is the walk from a superseded note to whatever replaced it.
type Chain struct {
	Note string   `json:"note"`
	Path []string `json:"path"`
	// ResolvesTo is the first note on the path that is not itself superseded.
	ResolvesTo string `json:"resolves_to,omitempty"`
	// Missing is a successor the guide does not hold; the chain stops there.
	Missing string `json:"missing_note,omitempty"`
	Cycle   bool   `json:"cycle,omitempty"`
}

type Counts struct {
	Current    int `json:"current"`
	Obsolete   int `json:"obsolete"`
	Superseded int `json:"superseded"`
	Total      int `json:"total"`
}

type Report struct {
	StatusCounts     Counts         `json:"status_counts"`
	SubsetSize       int            `json:"minimum_subset_size"`
	SubsetDefects    []SubsetDefect `json:"subset_defects"`
	SubsetGaps       []string       `json:"categories_absent_from_subset"`
	ListedNotIndexed []Disagreement `json:"listed_by_category_not_in_index"`
	IndexedNotListed []Disagreement `json:"in_index_not_listed_by_category"`
	CrossListed      []CrossListed  `json:"cross_listed_notes"`
	NoOfficial       []string       `json:"categories_without_official_document"`
	NoCurrentNote    []string       `json:"categories_with_no_current_note"`
	Chains           []Chain        `json:"supersession_chains"`
	// Findings counts the defects only. Cross-listed notes are reported
	// because they are worth knowing, not because they are wrong.
	Findings int `json:"finding_count"`
}

func named(s string) error {
	if s == "" || strings.TrimSpace(s) != s || len(s) > 120 {
		return fmt.Errorf("name %q is blank, padded or longer than 120 bytes", s)
	}
	return nil
}

func plan(s Scenario) (Report, error) {
	r := Report{
		SubsetDefects: []SubsetDefect{}, SubsetGaps: []string{},
		ListedNotIndexed: []Disagreement{}, IndexedNotListed: []Disagreement{},
		CrossListed: []CrossListed{}, NoOfficial: []string{},
		NoCurrentNote: []string{}, Chains: []Chain{},
	}
	if len(s.Categories) == 0 {
		return r, fmt.Errorf("the guide has no categories")
	}
	if len(s.Categories) > maxCategories {
		return r, fmt.Errorf("the guide has %d categories, more than the %d allowed", len(s.Categories), maxCategories)
	}
	if len(s.Notes) > maxNotes {
		return r, fmt.Errorf("the guide has %d notes, more than the %d allowed", len(s.Notes), maxNotes)
	}

	notes := make(map[string]Note, len(s.Notes))
	for _, n := range s.Notes {
		if err := named(n.Name); err != nil {
			return r, fmt.Errorf("note: %w", err)
		}
		if _, dup := notes[n.Name]; dup {
			return r, fmt.Errorf("note %q is registered twice", n.Name)
		}
		switch n.Status {
		case statusCurrent, statusObsolete:
			if n.SupersededBy != "" {
				return r, fmt.Errorf("note %q is marked %s yet names a superseding note", n.Name, n.Status)
			}
		case statusSuperseded:
			if err := named(n.SupersededBy); err != nil {
				return r, fmt.Errorf("note %q is marked superseded but does not say what superseded it", n.Name)
			}
		default:
			return r, fmt.Errorf("note %q has status %q, not current, obsolete or superseded", n.Name, n.Status)
		}
		notes[n.Name] = n
		switch n.Status {
		case statusCurrent:
			r.StatusCounts.Current++
		case statusObsolete:
			r.StatusCounts.Obsolete++
		default:
			r.StatusCounts.Superseded++
		}
	}
	r.StatusCounts.Total = len(s.Notes)

	// listed[category][note] is the by-category listing; categoriesOf is the
	// same membership viewed from the note, in category order.
	listed := make(map[string]map[string]bool, len(s.Categories))
	categoriesOf := make(map[string][]string, len(s.Notes))
	for _, c := range s.Categories {
		if err := named(c.Name); err != nil {
			return r, fmt.Errorf("category: %w", err)
		}
		if _, dup := listed[c.Name]; dup {
			return r, fmt.Errorf("category %q appears twice", c.Name)
		}
		members := make(map[string]bool, len(c.Notes))
		for _, note := range c.Notes {
			if err := named(note); err != nil {
				return r, fmt.Errorf("category %q: note: %w", c.Name, err)
			}
			if _, ok := notes[note]; !ok {
				return r, fmt.Errorf("category %q lists note %q, which the guide does not register", c.Name, note)
			}
			if members[note] {
				return r, fmt.Errorf("category %q lists note %q twice", c.Name, note)
			}
			members[note] = true
			categoriesOf[note] = append(categoriesOf[note], c.Name)
		}
		listed[c.Name] = members
	}

	subset := make(map[string]bool, len(s.Subset))
	for _, note := range s.Subset {
		if err := named(note); err != nil {
			return r, fmt.Errorf("minimum subset: %w", err)
		}
		n, ok := notes[note]
		if !ok {
			return r, fmt.Errorf("the minimum subset names note %q, which the guide does not register", note)
		}
		if subset[note] {
			continue
		}
		subset[note] = true
		r.SubsetSize++
		if n.Status != statusCurrent {
			r.SubsetDefects = append(r.SubsetDefects, SubsetDefect{n.Name, n.Status, n.SupersededBy})
		}
	}

	indexed := make(map[string]map[string]bool, len(s.ByNumber))
	for _, e := range s.ByNumber {
		if err := named(e.Note); err != nil {
			return r, fmt.Errorf("by-number index: note: %w", err)
		}
		if _, ok := notes[e.Note]; !ok {
			return r, fmt.Errorf("the by-number index names note %q, which the guide does not register", e.Note)
		}
		if indexed[e.Note] == nil {
			indexed[e.Note] = map[string]bool{}
		}
		for _, c := range e.Categories {
			if err := named(c); err != nil {
				return r, fmt.Errorf("by-number index for note %q: category: %w", e.Note, err)
			}
			if _, ok := listed[c]; !ok {
				return r, fmt.Errorf("the by-number index puts note %q in category %q, which the guide does not define", e.Note, c)
			}
			indexed[e.Note][c] = true
		}
	}

	// Both directions of the two listings, walked in input order so the report
	// is deterministic.
	for _, c := range s.Categories {
		for _, note := range c.Notes {
			if !indexed[note][c.Name] {
				r.ListedNotIndexed = append(r.ListedNotIndexed, Disagreement{note, c.Name})
			}
		}
	}
	for _, e := range s.ByNumber {
		for _, c := range e.Categories {
			if !listed[c][e.Note] {
				r.IndexedNotListed = append(r.IndexedNotListed, Disagreement{e.Note, c})
			}
		}
	}

	for _, n := range s.Notes {
		if cats := categoriesOf[n.Name]; len(cats) > 1 {
			r.CrossListed = append(r.CrossListed, CrossListed{n.Name, cats})
		}
	}

	for _, c := range s.Categories {
		if c.Official == "" {
			r.NoOfficial = append(r.NoOfficial, c.Name)
		}
		if !subsetCovers(subset, c.Notes) {
			r.SubsetGaps = append(r.SubsetGaps, c.Name)
		}
		if len(c.Notes) > 0 && !anyCurrent(notes, c.Notes) {
			r.NoCurrentNote = append(r.NoCurrentNote, c.Name)
		}
	}

	for _, n := range s.Notes {
		if n.Status != statusSuperseded {
			continue
		}
		r.Chains = append(r.Chains, walk(notes, n))
	}

	r.Findings = len(r.SubsetDefects) + len(r.SubsetGaps) + len(r.ListedNotIndexed) +
		len(r.IndexedNotListed) + len(r.NoOfficial) + len(r.NoCurrentNote)
	for _, c := range r.Chains {
		if c.Missing != "" || c.Cycle {
			r.Findings++
		}
	}
	return r, nil
}

func subsetCovers(subset map[string]bool, notes []string) bool {
	for _, note := range notes {
		if subset[note] {
			return true
		}
	}
	return false
}

func anyCurrent(notes map[string]Note, members []string) bool {
	for _, note := range members {
		if notes[note].Status == statusCurrent {
			return true
		}
	}
	return false
}

// walk follows a superseded note to its replacement. The seen set bounds the
// walk by the size of the register, so a cycle is reported, never looped.
func walk(notes map[string]Note, start Note) Chain {
	chain := Chain{Note: start.Name, Path: []string{start.Name}}
	seen := map[string]bool{start.Name: true}
	for current := start; ; {
		next, ok := notes[current.SupersededBy]
		if !ok {
			chain.Missing = current.SupersededBy
			return chain
		}
		chain.Path = append(chain.Path, next.Name)
		if seen[next.Name] {
			chain.Cycle = true
			return chain
		}
		seen[next.Name] = true
		if next.Status != statusSuperseded {
			chain.ResolvesTo = next.Name
			return chain
		}
		current = next
	}
}

func (c Chain) PathText() string { return strings.Join(c.Path, " → ") }

func (c Chain) Outcome() string {
	switch {
	case c.Cycle:
		return "cycle: the chain returns to a note it already visited"
	case c.Missing != "":
		return "broken: " + c.Missing + " is not in the guide"
	default:
		return "resolves to " + c.ResolvesTo
	}
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 100 &middot; Categorisation guide auditor</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 100 &middot; Categorisation guide auditor</h1>
<p>In February 1971 Peggy Karp of MITRE tried to bring order to a series of 102 notes that had grown without one. RFC 100 splits the NWG/RFCs into nine categories and their subcategories; for each category it names the official document, if there is one, the unresolved issues and the documents still to be published; it marks every note <code>current</code>, <code>obsolete</code> or <code>superseded</code>; it picks out a minimum subset of notes that a newcomer should read to learn the current state of each topic; and it lists the notes twice over &mdash; once grouped by category, and once by number with a cross-reference back to the categories it belongs to.</p>
<p>Both listings were typed by hand from the same knowledge, which is why a guide of this shape can quietly disagree with itself. This tool audits one such guide for internal consistency. It checks that every note in the minimum subset is actually marked current and that no category is left out of the subset; that the by-category listing and the by-number index agree in <em>both</em> directions; which notes are cross-listed in more than one category; which categories have no official document or no current note left; and where each superseded note's replacement chain ends, including chains that point at a note the guide does not hold and chains that run in a circle. It judges only whether the guide agrees with itself. It cannot tell whether a status is factually right.</p>
<p><strong>{{.Findings}} defect{{if ne .Findings 1}}s{{end}}</strong> across {{.StatusCounts.Total}} notes: {{.StatusCounts.Current}} current, {{.StatusCounts.Obsolete}} obsolete, {{.StatusCounts.Superseded}} superseded. The minimum subset holds {{.SubsetSize}} notes. Cross-listed notes are reported below but are not counted as defects.</p>

<article><h2>Subset integrity</h2>
{{if .SubsetDefects}}<table><thead><tr><th scope="col">Note in the minimum subset</th><th scope="col">Marked</th><th scope="col">Superseded by</th></tr></thead><tbody>
{{range .SubsetDefects}}<tr><td>{{.Note}}</td><td>{{.Status}}</td><td>{{if .SupersededBy}}{{.SupersededBy}}{{else}}&mdash;{{end}}</td></tr>{{end}}</tbody></table>
<p>The subset is meant to define current status, so a member that is obsolete or superseded sends the newcomer to a note the guide itself has retired.</p>
{{else}}<p>Every note in the minimum subset is marked current.</p>{{end}}
{{if .SubsetGaps}}<p>Categories with no note in the subset: {{range $i, $c := .SubsetGaps}}{{if $i}}, {{end}}{{$c}}{{end}}. A reader working through the subset learns nothing about them.</p>
{{else}}<p>Every category has at least one note in the subset.</p>{{end}}</article>

<article><h2>Bidirectional index agreement</h2>
{{if .ListedNotIndexed}}<table><thead><tr><th scope="col">Note</th><th scope="col">Listed under this category, but the by-number index omits it</th></tr></thead><tbody>
{{range .ListedNotIndexed}}<tr><td>{{.Note}}</td><td>{{.Category}}</td></tr>{{end}}</tbody></table>
{{else}}<p>Every note listed under a category is mapped to that category by the by-number index.</p>{{end}}
{{if .IndexedNotListed}}<table><thead><tr><th scope="col">Note</th><th scope="col">Mapped here by the by-number index, but the category does not list it</th></tr></thead><tbody>
{{range .IndexedNotListed}}<tr><td>{{.Note}}</td><td>{{.Category}}</td></tr>{{end}}</tbody></table>
{{else}}<p>Every by-number index mapping is matched by the by-category listing.</p>{{end}}</article>

<article><h2>Cross-listed notes</h2>
{{if .CrossListed}}<table><thead><tr><th scope="col">Note</th><th scope="col">Categories</th></tr></thead><tbody>
{{range .CrossListed}}<tr><td>{{.Note}}</td><td>{{range $i, $c := .Categories}}{{if $i}}, {{end}}{{$c}}{{end}}</td></tr>{{end}}</tbody></table>
<p>A note in several categories is normal in a guide like this &mdash; a meeting report touches every topic discussed &mdash; but each extra listing is another place the two indexes must be kept in step.</p>
{{else}}<p>No note appears in more than one category.</p>{{end}}</article>

<article><h2>Category health</h2>
{{if .NoOfficial}}<p>No official document identified: {{range $i, $c := .NoOfficial}}{{if $i}}, {{end}}{{$c}}{{end}}.</p>{{else}}<p>Every category identifies an official document.</p>{{end}}
{{if .NoCurrentNote}}<p>Every note obsolete or superseded: {{range $i, $c := .NoCurrentNote}}{{if $i}}, {{end}}{{$c}}{{end}}. The category has no standing documentation at all.</p>{{else}}<p>Every category with notes has at least one current note.</p>{{end}}</article>

<article><h2>Supersession chains</h2>
{{if .Chains}}<table><thead><tr><th scope="col">Superseded note</th><th scope="col">Chain</th><th scope="col">Outcome</th></tr></thead><tbody>
{{range .Chains}}<tr><td>{{.Note}}</td><td>{{.PathText}}</td><td>{{.Outcome}}</td></tr>{{end}}</tbody></table>
<p>Each walk is bounded by the size of the note register, so a chain that runs in a circle is reported as a cycle rather than followed forever.</p>
{{else}}<p>No note is marked superseded.</p>{{end}}</article>

<p>The sample guide transcribes RFC 100's nine category names, its official documents, the real NWG/RFC numbers and the statuses the note itself states, and the minimum subset from page 23. Three things are constructed to give the audit something to find: the Measurement category carries only its obsolete Clock notes, RFC 100's own listing of notes 77 and 82 there left out, so one category has no current note and the by-number index disagrees about note 32; note 89 is listed under Network Experience but the index records only Subsystem Level Protocol; note 84 is put in the minimum subset although note 100 superseded it. Note 36's successor, note 54, is deliberately left out of the register to show a broken chain. The README marks every invented detail.</p>
<p>These are historical documents, not production protocol recommendations. Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
</html>
`))
