package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 81 was mailed in December 1970, so a reference dated 1971 could still be
// in press; anything later could not have been sent in answer to it.
const (
	minYear      = 1900
	maxYear      = 1971
	maxEntries   = 200
	maxAreas     = 20
	maxSites     = 100
	maxTextBytes = 200
)

type Entry struct {
	Title      string `json:"title"`
	Author     string `json:"author"`
	Year       int    `json:"year"`
	Subject    string `json:"subject_area"`
	Identifier string `json:"identifier,omitempty"`
}
type Contribution struct {
	Site    string  `json:"site"`
	Liaison string  `json:"liaison"`
	Entries []Entry `json:"entries"`
}
type Scenario struct {
	SubjectAreas  []string       `json:"subject_areas"`
	InvitedSites  []string       `json:"invited_sites"`
	Contributions []Contribution `json:"contributions"`
}
type Record struct {
	Site       string `json:"site"`
	Liaison    string `json:"liaison"`
	Title      string `json:"title"`
	Author     string `json:"author"`
	Year       int    `json:"year"`
	Identifier string `json:"identifier,omitempty"`
	Declared   string `json:"declared_subject_area"`
	Area       string `json:"assigned_subject_area,omitempty"`
	InScope    bool   `json:"in_scope"`
	MatchKey   string `json:"match_key"`
	Duplicate  bool   `json:"duplicate"`
}
type Duplicate struct {
	MatchKey string   `json:"match_key"`
	Title    string   `json:"title"`
	Year     int      `json:"year"`
	Sites    []string `json:"sites"`
	Copies   int      `json:"copies"`
}
type SiteTally struct {
	Site       string `json:"site"`
	Liaison    string `json:"liaison,omitempty"`
	Responded  bool   `json:"responded"`
	Entries    int    `json:"entries"`
	InScope    int    `json:"in_scope"`
	OutOfScope int    `json:"out_of_scope"`
}
type AreaTally struct {
	Area    string `json:"subject_area"`
	Entries int    `json:"entries"`
}
type Report struct {
	SubjectAreas    []string    `json:"subject_areas"`
	InvitedSites    int         `json:"invited_sites"`
	Responded       int         `json:"responding_sites"`
	Silent          []string    `json:"non_responding_sites"`
	TotalEntries    int         `json:"total_entries"`
	OutOfScope      int         `json:"out_of_scope_entries"`
	DuplicateTitles int         `json:"duplicate_titles"`
	Records         []Record    `json:"entries"`
	Duplicates      []Duplicate `json:"duplicates"`
	PerSite         []SiteTally `json:"per_site"`
	PerArea         []AreaTally `json:"per_subject_area"`
}

// normalise is the whole matching rule: lower-cased, with runs of whitespace
// collapsed to one space. Nothing else is stripped.
func normalise(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func (r Record) AreaText() string {
	if r.InScope {
		return r.Area
	}
	if strings.TrimSpace(r.Declared) == "" {
		return "out of scope (no subject area given)"
	}
	return fmt.Sprintf("out of scope (declared %q)", r.Declared)
}
func (t SiteTally) ResponseText() string {
	if t.Responded {
		return "replied"
	}
	return "no reply"
}
func (d Duplicate) SitesText() string { return strings.Join(d.Sites, ", ") }
func (r Report) SilentText() string {
	if len(r.Silent) == 0 {
		return "none; every invited site replied"
	}
	return strings.Join(r.Silent, ", ")
}

func badText(s string) bool {
	return strings.TrimSpace(s) == "" || len(s) > maxTextBytes
}

func plan(s Scenario) (Report, error) {
	r := Report{SubjectAreas: []string{}, Silent: []string{}, Records: []Record{}, Duplicates: []Duplicate{}, PerSite: []SiteTally{}, PerArea: []AreaTally{}}
	if len(s.SubjectAreas) == 0 {
		return Report{}, fmt.Errorf("no declared subject areas: RFC 81 named two")
	}
	if len(s.SubjectAreas) > maxAreas {
		return Report{}, fmt.Errorf("more than %d declared subject areas", maxAreas)
	}
	areaOf := map[string]string{}
	for _, a := range s.SubjectAreas {
		if badText(a) {
			return Report{}, fmt.Errorf("blank or oversized subject area")
		}
		if _, dup := areaOf[normalise(a)]; dup {
			return Report{}, fmt.Errorf("duplicate subject area %q", a)
		}
		areaOf[normalise(a)] = a
		r.SubjectAreas = append(r.SubjectAreas, a)
	}
	if len(s.InvitedSites) == 0 {
		return Report{}, fmt.Errorf("no invited sites: there is nobody to ask")
	}
	if len(s.InvitedSites) > maxSites {
		return Report{}, fmt.Errorf("more than %d invited sites", maxSites)
	}
	invited := map[string]bool{}
	for _, site := range s.InvitedSites {
		if badText(site) {
			return Report{}, fmt.Errorf("blank or oversized invited site name")
		}
		if invited[site] {
			return Report{}, fmt.Errorf("invited site %q listed twice", site)
		}
		invited[site] = true
	}
	responded, liaisons := map[string]bool{}, map[string]string{}
	for _, c := range s.Contributions {
		if badText(c.Site) {
			return Report{}, fmt.Errorf("contribution with a blank or oversized site name")
		}
		if badText(c.Liaison) {
			return Report{}, fmt.Errorf("site %q contributed with a blank or oversized liaison name", c.Site)
		}
		if !invited[c.Site] {
			return Report{}, fmt.Errorf("site %q contributed but was not invited", c.Site)
		}
		if responded[c.Site] {
			return Report{}, fmt.Errorf("site %q contributed twice; merge its entries into one contribution", c.Site)
		}
		responded[c.Site] = true
		liaisons[c.Site] = c.Liaison
		for _, e := range c.Entries {
			r.TotalEntries++
			if r.TotalEntries > maxEntries {
				return Report{}, fmt.Errorf("more than %d entries", maxEntries)
			}
			if badText(e.Title) {
				return Report{}, fmt.Errorf("site %q contributed an entry with a blank or oversized title", c.Site)
			}
			// Author, subject area and identifier may be blank: an anonymous or
			// unnumbered report is still a reference, and a blank subject area
			// is a finding (out of scope), not a rejection.
			if len(e.Author) > maxTextBytes || len(e.Subject) > maxTextBytes || len(e.Identifier) > maxTextBytes {
				return Report{}, fmt.Errorf("entry %q has an oversized author, subject area or identifier", e.Title)
			}
			if e.Year < minYear || e.Year > maxYear {
				return Report{}, fmt.Errorf("entry %q has year %d outside %d..%d", e.Title, e.Year, minYear, maxYear)
			}
			rec := Record{Site: c.Site, Liaison: c.Liaison, Title: e.Title, Author: e.Author, Year: e.Year,
				Identifier: e.Identifier, Declared: e.Subject, MatchKey: fmt.Sprintf("%s|%d", normalise(e.Title), e.Year)}
			rec.Area, rec.InScope = areaOf[normalise(e.Subject)]
			if !rec.InScope {
				r.OutOfScope++
			}
			r.Records = append(r.Records, rec)
		}
	}
	byKey, order := map[string][]int{}, []string{}
	for i, rec := range r.Records {
		if _, seen := byKey[rec.MatchKey]; !seen {
			order = append(order, rec.MatchKey)
		}
		byKey[rec.MatchKey] = append(byKey[rec.MatchKey], i)
	}
	for _, key := range order {
		rows := byKey[key]
		seen, names := map[string]bool{}, []string{}
		for _, i := range rows {
			if !seen[r.Records[i].Site] {
				seen[r.Records[i].Site] = true
				names = append(names, r.Records[i].Site)
			}
		}
		if len(names) < 2 {
			continue // One site listing a title twice is its own filing, not a cross-site duplicate.
		}
		sort.Strings(names)
		for _, i := range rows {
			r.Records[i].Duplicate = true
		}
		first := r.Records[rows[0]]
		r.Duplicates = append(r.Duplicates, Duplicate{MatchKey: key, Title: first.Title, Year: first.Year, Sites: names, Copies: len(rows)})
	}
	r.DuplicateTitles = len(r.Duplicates)
	r.InvitedSites, r.Responded = len(s.InvitedSites), len(responded)
	for _, site := range s.InvitedSites {
		t := SiteTally{Site: site, Liaison: liaisons[site], Responded: responded[site]}
		for _, rec := range r.Records {
			if rec.Site != site {
				continue
			}
			t.Entries++
			if rec.InScope {
				t.InScope++
			} else {
				t.OutOfScope++
			}
		}
		r.PerSite = append(r.PerSite, t)
		if !responded[site] {
			r.Silent = append(r.Silent, site)
		}
	}
	for _, a := range r.SubjectAreas {
		t := AreaTally{Area: a}
		for _, rec := range r.Records {
			if rec.InScope && rec.Area == a {
				t.Entries++
			}
		}
		r.PerArea = append(r.PerArea, t)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 81 &middot; Reference-request intake register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}address{font-style:normal;background:white;border:1px solid #ccd6df;padding:.6rem;display:inline-block}</style>
<h1>RFC 81 &middot; Reference-request intake register</h1>
<p>RFC 81, <em>Request for Reference Information</em>, was a one-page note from J. Bouknight at the University of Illinois Center for Advanced Computation, dated December 1970. The whole of it is a request: would each site please ask its Technical Liaison Contact to send as many references as he can in the subject areas of data communications and communications theory, by post, to one address.</p>
<address>Center for Advanced Computation<br>University of Illinois<br>168 Engineering Research Laboratory<br>Urbana, IL 61801</address>
<p><strong>RFC 81 specifies no protocol.</strong> There is no message format, no state machine, no error handling and nothing on the wire to implement. It is an administrative note, and what it inspires is an administrative tool: a register for the replies to a call for references, which is where the real work of such a request lives. The register below counts what came back, flags what arrived outside the two subject areas that were asked for, spots the same reference sent in by two sites, and names the sites that have not written back at all.</p>
<article><h2>Findings</h2>
<p>Declared subject areas: {{range $i, $a := .SubjectAreas}}{{if $i}} &middot; {{end}}{{$a}}{{end}}</p>
<p>Invited sites: {{.InvitedSites}} &middot; Replied: {{.Responded}} &middot; Entries received: {{.TotalEntries}} &middot; Out of scope: {{.OutOfScope}} &middot; Duplicated across sites: {{.DuplicateTitles}}</p>
<p>Still to chase: {{.SilentText}}</p></article>
<article><h2>Entries received</h2>
<table><thead><tr><th>Title</th><th>Author</th><th>Year</th><th>Identifier</th><th>Site</th><th>Liaison</th><th>Subject area</th><th>Cross-site duplicate</th></tr></thead><tbody>
{{range .Records}}<tr><td>{{.Title}}</td><td>{{.Author}}</td><td>{{.Year}}</td><td>{{with .Identifier}}{{.}}{{else}}&mdash;{{end}}</td><td>{{.Site}}</td><td>{{.Liaison}}</td><td>{{.AreaText}}</td><td>{{if .Duplicate}}yes{{else}}no{{end}}</td></tr>{{end}}</tbody></table>
<p>An entry whose declared subject area is not one of the declared areas is reported here, not discarded. A request that names two areas will attract a third; the sender still deserves an answer, and the register still has to show what arrived.</p></article>
<article><h2>Duplicates across sites</h2>
{{if .Duplicates}}<table><thead><tr><th>Title</th><th>Year</th><th>Copies</th><th>Sent by</th></tr></thead><tbody>
{{range .Duplicates}}<tr><td>{{.Title}}</td><td>{{.Year}}</td><td>{{.Copies}}</td><td>{{.SitesText}}</td></tr>{{end}}</tbody></table>
{{else}}<p>No reference was sent in by more than one site.</p>{{end}}
<p>Two entries match when their titles agree after lower-casing and collapsing runs of whitespace, and their years are equal. Nothing else is normalised: no punctuation stripping, no subtitle trimming, no author comparison. Two genuinely different works sharing a title and a year will be reported as one duplicate, and a title transcribed with a typo or a different subtitle will not match at all. A human settles both cases.</p></article>
<article><h2>Per site</h2>
<table><thead><tr><th>Site</th><th>Liaison</th><th>Reply</th><th>Entries</th><th>In scope</th><th>Out of scope</th></tr></thead><tbody>
{{range .PerSite}}<tr><td>{{.Site}}</td><td>{{with .Liaison}}{{.}}{{else}}&mdash;{{end}}</td><td>{{.ResponseText}}</td><td>{{.Entries}}</td><td>{{.InScope}}</td><td>{{.OutOfScope}}</td></tr>{{end}}</tbody></table></article>
<article><h2>Per subject area</h2>
<table><thead><tr><th>Subject area</th><th>Entries</th></tr></thead><tbody>
{{range .PerArea}}<tr><td>{{.Area}}</td><td>{{.Entries}}</td></tr>{{end}}
<tr><td>Out of scope</td><td>{{.OutOfScope}}</td></tr></tbody></table></article>
<p>The sites, liaisons and bibliographic entries shown above are illustrative sample input, not a transcript of the replies Bouknight actually received; no record of those replies is reproduced here. Entry years are accepted only in 1900..1971, since a reference posted in answer to a December 1970 note could be in press for 1971 but no later. An out-of-scope subject area and a duplicate are findings, not errors; a contribution from an uninvited site, a blank site, liaison or title, and a year outside the bound are rejected outright.</p>
<p>This is an educational model of an intake register, not historical compliance and not a reconstruction of how the Center for Advanced Computation kept its files.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc81.txt">Official RFC 81</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
