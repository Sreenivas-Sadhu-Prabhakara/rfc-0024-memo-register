package main

import (
	"fmt"
	"html/template"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Author struct {
	Name string `json:"name"`
	Site string `json:"site"`
}
type Entry struct {
	RFC     int      `json:"rfc"`
	Date    string   `json:"date"`
	NIC     int      `json:"nic"`
	Title   string   `json:"title"`
	Authors []Author `json:"authors"`
}
type Scenario struct {
	First   int     `json:"first"`
	Last    int     `json:"last"`
	Entries []Entry `json:"entries"`
}
type Duplicate struct {
	RFC    int    `json:"rfc"`
	Listed int    `json:"times_listed"`
	NICs   []int  `json:"nic_numbers"`
	Title  string `json:"first_title"`
}
type NICClash struct {
	NIC  int   `json:"nic"`
	RFCs []int `json:"rfc_numbers"`
}
type DateOrder struct {
	RFC      int    `json:"rfc"`
	Date     string `json:"date"`
	Previous string `json:"previous_dated"`
	Next     string `json:"next_dated"`
	Note     string `json:"note"`
}
type Count struct {
	Name    string `json:"name"`
	Entries int    `json:"entries"`
}
type Report struct {
	First      int         `json:"declared_first"`
	Last       int         `json:"declared_last"`
	Declared   int         `json:"declared_numbers"`
	Listed     int         `json:"listed_entries"`
	Distinct   int         `json:"distinct_numbers_in_range"`
	Dated      int         `json:"dated_entries"`
	Undated    int         `json:"undated_entries"`
	Gaps       []int       `json:"gaps"`
	Duplicates []Duplicate `json:"duplicate_rfc_numbers"`
	OutOfRange []int       `json:"out_of_range_numbers"`
	NICClashes []NICClash  `json:"duplicate_nic_numbers"`
	DateOrder  []DateOrder `json:"out_of_order_dates"`
	Sites      []Count     `json:"site_counts"`
	Authors    []Count     `json:"author_counts"`
	Busiest    []Count     `json:"busiest_sites"`
	Findings   int         `json:"total_findings"`
}

func numbers(values []int) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}
func (r Report) GapList() string        { return numbers(r.Gaps) }
func (r Report) OutOfRangeList() string { return numbers(r.OutOfRange) }
func (d Duplicate) NICList() string     { return numbers(d.NICs) }
func (c NICClash) RFCList() string      { return numbers(c.RFCs) }

// A blank date means the catalogue printed "(undated)"; a month-only date is anchored to the first of that month.
func parseDate(raw string) (time.Time, bool, error) {
	if raw == "" {
		return time.Time{}, false, nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01"} {
		if at, err := time.Parse(layout, raw); err == nil {
			return at, true, nil
		}
	}
	return time.Time{}, false, fmt.Errorf("date %q is not YYYY-MM-DD, YYYY-MM or empty for undated", raw)
}

func plan(s Scenario) (Report, error) {
	r := Report{First: s.First, Last: s.Last, Listed: len(s.Entries), Gaps: []int{}, Duplicates: []Duplicate{},
		OutOfRange: []int{}, NICClashes: []NICClash{}, DateOrder: []DateOrder{}, Sites: []Count{}, Authors: []Count{}, Busiest: []Count{}}
	if len(s.Entries) == 0 {
		return Report{}, fmt.Errorf("no catalogue entries supplied")
	}
	if len(s.Entries) > 500 {
		return Report{}, fmt.Errorf("catalogue lists %d entries; at most 500 are accepted", len(s.Entries))
	}
	if s.First > s.Last {
		return Report{}, fmt.Errorf("declared range %d..%d starts after it ends", s.First, s.Last)
	}
	if s.First < 1 || s.Last-s.First >= 5000 {
		return Report{}, fmt.Errorf("declared range must start at 1 or more and cover at most 5000 numbers")
	}
	listings := map[int][]Entry{}
	nicOwners := map[int][]int{}
	siteEntries := map[string]int{}
	authorEntries := map[string]int{}
	type dated struct {
		rfc int
		raw string
		at  time.Time
	}
	timeline := []dated{}
	for i, e := range s.Entries {
		at := fmt.Sprintf("entry %d", i+1)
		if e.RFC < 1 {
			return Report{}, fmt.Errorf("%s: RFC number must be positive, got %d", at, e.RFC)
		}
		if e.NIC < 1 {
			return Report{}, fmt.Errorf("%s (RFC %d): NIC number must be positive, got %d", at, e.RFC, e.NIC)
		}
		if strings.TrimSpace(e.Title) == "" {
			return Report{}, fmt.Errorf("%s (RFC %d): title is blank", at, e.RFC)
		}
		if len(e.Authors) == 0 {
			return Report{}, fmt.Errorf("%s (RFC %d): no author is listed", at, e.RFC)
		}
		sites := map[string]bool{}
		for _, a := range e.Authors {
			if strings.TrimSpace(a.Name) == "" {
				return Report{}, fmt.Errorf("%s (RFC %d): author name is blank", at, e.RFC)
			}
			if strings.TrimSpace(a.Site) == "" {
				return Report{}, fmt.Errorf("%s (RFC %d): site is blank for author %q", at, e.RFC, a.Name)
			}
			authorEntries[a.Name+" ("+a.Site+")"]++
			sites[a.Site] = true
		}
		for site := range sites {
			siteEntries[site]++
		}
		when, known, err := parseDate(e.Date)
		if err != nil {
			return Report{}, fmt.Errorf("%s (RFC %d): %w", at, e.RFC, err)
		}
		if known {
			r.Dated++
			timeline = append(timeline, dated{e.RFC, e.Date, when})
		} else {
			r.Undated++
		}
		listings[e.RFC] = append(listings[e.RFC], e)
		seen := false
		for _, owner := range nicOwners[e.NIC] {
			seen = seen || owner == e.RFC
		}
		if !seen {
			nicOwners[e.NIC] = append(nicOwners[e.NIC], e.RFC)
		}
	}
	for n := s.First; n <= s.Last; n++ {
		if _, ok := listings[n]; ok {
			r.Distinct++
		} else {
			r.Gaps = append(r.Gaps, n)
		}
	}
	r.Declared = s.Last - s.First + 1
	for number, entries := range listings {
		if number < s.First || number > s.Last {
			r.OutOfRange = append(r.OutOfRange, number)
		}
		if len(entries) > 1 {
			nics := []int{}
			for _, e := range entries {
				nics = append(nics, e.NIC)
			}
			sort.Ints(nics)
			r.Duplicates = append(r.Duplicates, Duplicate{number, len(entries), nics, entries[0].Title})
		}
	}
	sort.Ints(r.OutOfRange)
	sort.Slice(r.Duplicates, func(i, j int) bool { return r.Duplicates[i].RFC < r.Duplicates[j].RFC })
	for nic, owners := range nicOwners {
		if len(owners) > 1 {
			sort.Ints(owners)
			r.NICClashes = append(r.NICClashes, NICClash{nic, owners})
		}
	}
	sort.Slice(r.NICClashes, func(i, j int) bool { return r.NICClashes[i].NIC < r.NICClashes[j].NIC })
	for i, d := range timeline {
		note := []string{}
		previous, next := "", ""
		if i > 0 {
			previous = fmt.Sprintf("RFC %d (%s)", timeline[i-1].rfc, timeline[i-1].raw)
			if timeline[i-1].at.After(d.at) {
				note = append(note, "earlier than the entry before it")
			}
		}
		if i+1 < len(timeline) {
			next = fmt.Sprintf("RFC %d (%s)", timeline[i+1].rfc, timeline[i+1].raw)
			if timeline[i+1].at.Before(d.at) {
				note = append(note, "later than the entry after it")
			}
		}
		if len(note) > 0 {
			r.DateOrder = append(r.DateOrder, DateOrder{d.rfc, d.raw, previous, next, strings.Join(note, "; ")})
		}
	}
	r.Sites = tally(siteEntries)
	r.Authors = tally(authorEntries)
	r.Busiest = r.Sites
	if len(r.Busiest) > 3 {
		r.Busiest = r.Busiest[:3]
	}
	r.Findings = len(r.Gaps) + len(r.Duplicates) + len(r.OutOfRange) + len(r.NICClashes) + len(r.DateOrder)
	return r, nil
}

func tally(counts map[string]int) []Count {
	rows := make([]Count, 0, len(counts))
	for name, n := range counts {
		rows = append(rows, Count{name, n})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Entries != rows[j].Entries {
			return rows[i].Entries > rows[j].Entries
		}
		return rows[i].Name < rows[j].Name
	})
	return rows
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 84 · Index integrity audit of a 1970 catalogue</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 84 · Index integrity audit of a 1970 catalogue</h1>
<p>On 23 December 1970 J. B. North published <em>List of NWG/RFC's 1-80</em>: the first catalogue of the series, giving each note a number, a date, a NIC accession number, a title and an author with their site. This page audits that catalogue against itself. It checks nothing about the notes' contents; it only asks whether the index is internally consistent.</p>
<p>Declared coverage: RFC {{.First}} to {{.Last}} ({{.Declared}} numbers) · Entries transcribed: {{.Listed}} · Distinct numbers present in range: {{.Distinct}} · Dated: {{.Dated}} · Undated: {{.Undated}} · Findings: {{.Findings}}</p>

<article><h2>Gaps in the declared range</h2>
<p>Numbers the title claims to cover for which no entry is listed.</p>
{{if .Gaps}}<p>{{len .Gaps}} missing: {{.GapList}}</p>{{else}}<p>None: every declared number has an entry.</p>{{end}}</article>

<article><h2>Numbers listed more than once</h2>
{{if .Duplicates}}<table><thead><tr><th>RFC</th><th>Times listed</th><th>NIC numbers given</th><th>First title</th></tr></thead><tbody>
{{range .Duplicates}}<tr><td>{{.RFC}}</td><td>{{.Listed}}</td><td>{{.NICList}}</td><td>{{.Title}}</td></tr>{{end}}</tbody></table>{{else}}<p>None: no number appears twice.</p>{{end}}</article>

<article><h2>Numbers outside the declared range</h2>
{{if .OutOfRange}}<p>{{len .OutOfRange}} outside RFC {{.First}}-{{.Last}}: {{.OutOfRangeList}}</p>{{else}}<p>None: every listed number falls inside the declared range.</p>{{end}}</article>

<article><h2>NIC numbers claimed by more than one RFC</h2>
<p>A NIC accession number is the archive's own handle for a document. One handle pointing at two documents breaks the cross-reference, so it is reported separately from a repeated RFC number.</p>
{{if .NICClashes}}<table><thead><tr><th>NIC</th><th>Claimed by</th></tr></thead><tbody>
{{range .NICClashes}}<tr><td>{{.NIC}}</td><td>RFC {{.RFCList}}</td></tr>{{end}}</tbody></table>{{else}}<p>None: each NIC number belongs to one RFC.</p>{{end}}</article>

<article><h2>Dates out of order</h2>
<p>The catalogue is ordered by number, not by date, so an entry dated before the one above it or after the one below it is flagged rather than corrected. Undated entries are skipped and do not anchor their neighbours. One genuinely misplaced date flags two rows: itself and the neighbour it disagrees with.</p>
{{if .DateOrder}}<table><thead><tr><th>RFC</th><th>Date as printed</th><th>Previous dated entry</th><th>Next dated entry</th><th>Why flagged</th></tr></thead><tbody>
{{range .DateOrder}}<tr><td>{{.RFC}}</td><td>{{.Date}}</td><td>{{if .Previous}}{{.Previous}}{{else}}none{{end}}</td><td>{{if .Next}}{{.Next}}{{else}}none{{end}}</td><td>{{.Note}}</td></tr>{{end}}</tbody></table>{{else}}<p>None: every dated entry sits between its neighbours.</p>{{end}}</article>

<article><h2>Busiest sites</h2>
<table><thead><tr><th>Site</th><th>Entries</th></tr></thead><tbody>
{{range .Busiest}}<tr><td>{{.Name}}</td><td>{{.Entries}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Entries per site</h2>
<p>An entry counts once for a site however many of its authors work there.</p>
<table><thead><tr><th>Site</th><th>Entries</th></tr></thead><tbody>
{{range .Sites}}<tr><td>{{.Name}}</td><td>{{.Entries}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Entries per author</h2>
<p>Names are counted exactly as the catalogue prints them, so a person who appears as both an initial and a first name is counted twice. That inconsistency is itself a register-hygiene finding, and the tool does not merge it away.</p>
<table><thead><tr><th>Author</th><th>Entries</th></tr></thead><tbody>
{{range .Authors}}<tr><td>{{.Name}}</td><td>{{.Entries}}</td></tr>{{end}}</tbody></table></article>

<p>Gaps, repeats, out-of-range numbers and shared NIC numbers are findings, not errors: the tool exists to print them. Only a structurally unusable catalogue (no entries, a range that ends before it starts, a blank title, author or site, a non-positive RFC or NIC number) is rejected outright.</p>
<p>RFC 84 is a historical administrative document, not a protocol. This audit is an educational model of index integrity, not a verdict on the 1970 archive: a finding here may be a transcription artefact, a printing quirk, or a note that genuinely was never issued.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc84.txt">Official RFC 84</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
