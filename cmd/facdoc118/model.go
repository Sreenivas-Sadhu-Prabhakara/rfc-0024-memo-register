package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 118 asks each site to publish, for every service it offers the Network,
// a "functional document" (RFC 115 describes functional documents and the
// procedures for updating them) carrying two classes of information:
//
//	i)  what system programmers need in order to establish a connection.
//	    This may be a detailed document or a reference to a protocol document
//	    common to several facilities, but all information required such as
//	    connection socket numbers, message formats and character set
//	    information must be included. RFC 74 and RFC 105 are cited as
//	    examples of system-programmer information.
//	ii) what a user needs to gain access to and use the facility, of three
//	    types: a) information unique to Network users, b) information in
//	    common between Network users and server site users, and c)
//	    information unique to a particular Network user site. Type c) is
//	    prepared by the user site from what the server site provides; an
//	    example is the keying conventions needed to send certain codes.
//
// It also asks for instructions on how to obtain help or answers to questions,
// leaves administrative access information (charge numbers and the like) to a
// separate document being collected by BBN, and insists that even where there
// are no special conventions for a Network user as opposed to a server site
// user, that fact be stated explicitly to avoid confusion or uncertainty.
//
// This lab checks a set of facility documents for the presence of those
// elements. It judges presence only: it cannot read a section, so it says
// nothing about whether a present section is accurate, current or useful.
const (
	statePresent     = "present"
	stateByReference = "by_reference"
	stateMissing     = "missing"

	// userTypeC is the one required element RFC 118 assigns to the user site
	// rather than the server site, so its absence is a different kind of gap.
	userTypeC = "user information type (c)"

	// How a facility document handles the "no special conventions" question.
	conventionsDocumented = "documented" // it has Network-only conventions and gives them
	conventionsNoneStated = "none_stated"
	conventionsSilent     = "silent"
)

// Element is one required section of a functional document. by_reference means
// the section is supplied by a named protocol document common to several
// facilities, which RFC 118 explicitly permits.
type Element struct {
	State     string `json:"state"`
	Reference string `json:"reference,omitempty"`
}

type Facility struct {
	Name string `json:"name"`
	Site string `json:"site"`
	// Elements keys the required-element names. An absent key is missing.
	Elements map[string]Element `json:"elements"`
	// Conventions is documented, none_stated or silent.
	Conventions string `json:"network_conventions"`
}

type Scenario struct {
	Required   []string   `json:"required_elements"`
	Documents  []string   `json:"documents"`
	Facilities []Facility `json:"facilities"`
}

// Reference names a document a facility leans on for one element.
type Reference struct {
	Element  string `json:"element"`
	Document string `json:"document"`
	Dangling bool   `json:"dangling,omitempty"`
}

// Dangling is a reference to a document that is not among those supplied.
type Dangling struct {
	Facility string `json:"facility"`
	Element  string `json:"element"`
	Document string `json:"document"`
}

type MissingCount struct {
	Element string `json:"element"`
	Count   int    `json:"facilities_missing_it"`
}

type FacilityReport struct {
	Name        string      `json:"name"`
	Site        string      `json:"site"`
	Present     []string    `json:"present"`
	ByReference []Reference `json:"present_by_reference"`
	Missing     []string    `json:"missing"`
	// UserSiteGaps holds required type c) elements the server document does
	// not carry. RFC 118 makes the user site responsible for preparing them.
	UserSiteGaps []string   `json:"user_site_gaps"`
	UserSiteNote string     `json:"user_site_note,omitempty"`
	Dangling     []Dangling `json:"dangling_references"`
	Conventions  string     `json:"network_conventions"`
	Verdict      string     `json:"network_conventions_verdict"`
	Stated       bool       `json:"network_conventions_satisfied"`
	RequiredN    int        `json:"required_elements"`
	CoveredN     int        `json:"covered_elements"`
	Score        float64    `json:"completeness_score"`
}

type Report struct {
	Required    []string         `json:"required_elements"`
	Documents   []string         `json:"documents"`
	Facilities  []FacilityReport `json:"facilities"`
	MostMissing []MissingCount   `json:"most_often_missing"`
	Dangling    []Dangling       `json:"dangling_references"`
	// Silent lists facilities that never answer the no-conventions question.
	Silent []string `json:"silent_on_network_conventions"`
	// AwaitingUserSite lists facilities whose type c) element is absent.
	AwaitingUserSite []string `json:"awaiting_user_site_type_c"`
}

// Percent renders the completeness score for the HTML report.
func (f FacilityReport) Percent() string { return fmt.Sprintf("%.0f%%", f.Score*100) }

func plan(s Scenario) (Report, error) {
	r := Report{
		Required:         s.Required,
		Documents:        s.Documents,
		Facilities:       []FacilityReport{},
		MostMissing:      []MissingCount{},
		Dangling:         []Dangling{},
		Silent:           []string{},
		AwaitingUserSite: []string{},
	}
	if len(s.Facilities) < 1 || len(s.Facilities) > 50 {
		return Report{}, fmt.Errorf("provide between 1 and 50 facilities, got %d", len(s.Facilities))
	}
	if len(s.Required) == 0 {
		return Report{}, fmt.Errorf("required_elements is empty; there is nothing to check a document against")
	}
	if len(s.Documents) > 50 {
		return Report{}, fmt.Errorf("provide at most 50 referenced documents, got %d", len(s.Documents))
	}
	if r.Required == nil {
		r.Required = []string{}
	}
	if r.Documents == nil {
		r.Documents = []string{}
	}
	known := map[string]bool{}
	for _, d := range s.Documents {
		known[d] = true
	}
	seen := map[string]bool{}
	missingTally := map[string]int{}
	for i, f := range s.Facilities {
		if strings.TrimSpace(f.Name) == "" {
			return Report{}, fmt.Errorf("facility %d has no name", i+1)
		}
		if strings.TrimSpace(f.Site) == "" {
			return Report{}, fmt.Errorf("facility %q has no server site", f.Name)
		}
		if seen[f.Name] {
			return Report{}, fmt.Errorf("facility %q appears twice; a functional document describes one facility", f.Name)
		}
		seen[f.Name] = true
		// Sorted so a scenario with two faults always reports the same one.
		keys := make([]string, 0, len(f.Elements))
		for k := range f.Elements {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			e := f.Elements[k]
			switch e.State {
			case statePresent, stateByReference, stateMissing:
			default:
				return Report{}, fmt.Errorf("facility %q element %q has state %q; expected present, by_reference or missing", f.Name, k, e.State)
			}
			if e.State == stateByReference && strings.TrimSpace(e.Reference) == "" {
				return Report{}, fmt.Errorf("facility %q element %q is by_reference but names no document", f.Name, k)
			}
		}
		switch f.Conventions {
		case conventionsDocumented, conventionsNoneStated, conventionsSilent:
		default:
			return Report{}, fmt.Errorf("facility %q has network_conventions %q; expected documented, none_stated or silent", f.Name, f.Conventions)
		}

		row := FacilityReport{
			Name:         f.Name,
			Site:         f.Site,
			Present:      []string{},
			ByReference:  []Reference{},
			Missing:      []string{},
			UserSiteGaps: []string{},
			Dangling:     []Dangling{},
			Conventions:  f.Conventions,
			RequiredN:    len(s.Required),
		}
		for _, name := range s.Required {
			e := f.Elements[name] // absent key yields the zero Element
			switch e.State {
			case statePresent:
				row.Present = append(row.Present, name)
				row.CoveredN++
			case stateByReference:
				ref := Reference{Element: name, Document: e.Reference, Dangling: !known[e.Reference]}
				row.ByReference = append(row.ByReference, ref)
				row.CoveredN++
				if ref.Dangling {
					d := Dangling{Facility: f.Name, Element: name, Document: e.Reference}
					row.Dangling = append(row.Dangling, d)
					r.Dangling = append(r.Dangling, d)
				}
			default:
				// A type c) gap is the user site's work, not a server omission,
				// so it is counted apart from the server's missing sections.
				if name == userTypeC {
					row.UserSiteGaps = append(row.UserSiteGaps, name)
					row.UserSiteNote = "type (c) is the user site's responsibility to prepare from what the server site supplies; its absence from the server document is not a server omission"
					continue
				}
				row.Missing = append(row.Missing, name)
				missingTally[name]++
			}
		}
		switch f.Conventions {
		case conventionsDocumented:
			row.Verdict, row.Stated = "documents conventions unique to Network users", true
		case conventionsNoneStated:
			row.Verdict, row.Stated = "explicitly states there are no special conventions for a Network user", true
		default:
			row.Verdict, row.Stated = "silent on special Network-user conventions; RFC 118 asks that the absence of any be stated explicitly", false
			r.Silent = append(r.Silent, f.Name)
		}
		if len(row.UserSiteGaps) > 0 {
			r.AwaitingUserSite = append(r.AwaitingUserSite, f.Name)
		}
		row.Score = float64(row.CoveredN) / float64(row.RequiredN)
		r.Facilities = append(r.Facilities, row)
	}
	for name, n := range missingTally {
		r.MostMissing = append(r.MostMissing, MissingCount{Element: name, Count: n})
	}
	// Most missing first; ties broken by element name so the order is stable.
	sort.Slice(r.MostMissing, func(i, j int) bool {
		if r.MostMissing[i].Count != r.MostMissing[j].Count {
			return r.MostMissing[i].Count > r.MostMissing[j].Count
		}
		return r.MostMissing[i].Element < r.MostMissing[j].Element
	})
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 118 &middot; Facility documentation completeness</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.gap{color:#8a2a16}</style>
<h1>RFC 118 &middot; Facility documentation completeness</h1>
<p>In April 1971 Richard Watson asked every site offering a service to the Network to publish a <em>functional document</em> for it, in the sense RFC 115 had just defined. Two classes of information had to be in it. First, what a system programmer needs to open a connection: all of it, including connection socket numbers, message formats and character set information. That part could be written out in full or supplied by reference to a protocol document shared by several facilities &mdash; a reference is compliance, not a gap. Second, what a user needs to reach and use the facility, in three types: (a) what is unique to Network users, (b) what Network users and the server site's own users share, and (c) what is unique to one Network user site. Type (c) the <em>user site</em> writes, from what the server site hands it; the stock example is the keying conventions needed to send a particular code. The document also had to say how to get help, while charge numbers and other administrative access details went to a separate guide BBN was collecting.</p>
<p>The last line of the note is the one that catches documents out. Even where nothing about the facility differs for a Network user, the document must <strong>say so explicitly</strong>. Silence is not the same answer as &ldquo;there is nothing special here&rdquo;: a reader cannot tell a deliberate none from an omission, and has to write and wait for a reply to find out. This checker therefore keeps three states apart &mdash; present, present by reference, and missing &mdash; and treats a document that never raises the question as failing it.</p>
<p>Required elements: {{range $i, $e := .Required}}{{if $i}}, {{end}}<code>{{$e}}</code>{{end}}.</p>
{{range .Facilities}}<article><h2>{{.Name}}</h2>
<p>Server site: {{.Site}} &middot; Completeness {{.CoveredN}}/{{.RequiredN}} ({{.Percent}})</p>
<table><tbody>
<tr><th scope="row">Present in full</th><td>{{range $i, $e := .Present}}{{if $i}}, {{end}}{{$e}}{{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">Present by reference</th><td>{{range .ByReference}}{{.Element}} &rarr; {{.Document}}{{if .Dangling}} <span class="gap">(no such document supplied)</span>{{end}}<br>{{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">Missing</th><td>{{range $i, $e := .Missing}}{{if $i}}, {{end}}<span class="gap">{{$e}}</span>{{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">Awaiting the user site</th><td>{{range $i, $e := .UserSiteGaps}}{{if $i}}, {{end}}{{$e}}{{else}}&mdash;{{end}}{{if .UserSiteNote}}<br>{{.UserSiteNote}}{{end}}</td></tr>
<tr><th scope="row">Special Network-user conventions</th><td>{{if .Stated}}{{.Verdict}}{{else}}<span class="gap">{{.Verdict}}</span>{{end}}</td></tr>
</tbody></table></article>
{{end}}
<h2>Across the facilities</h2>
<table><thead><tr><th scope="col">Element</th><th scope="col">Facilities missing it</th></tr></thead><tbody>
{{range .MostMissing}}<tr><td>{{.Element}}</td><td>{{.Count}}</td></tr>{{else}}<tr><td colspan="2">No required element is missing anywhere.</td></tr>{{end}}
</tbody></table>
<p>Most often missing is listed first; equal counts are ordered by element name. Type (c) gaps are counted separately, below, because they are the user site's work.</p>
<p><strong>Dangling references:</strong> {{range .Dangling}}{{.Facility}} points {{.Element}} at &ldquo;{{.Document}}&rdquo;, which is not among the documents supplied.<br>{{else}}none; every referenced document was supplied.{{end}}</p>
<p><strong>Silent on special Network-user conventions:</strong> {{range $i, $f := .Silent}}{{if $i}}, {{end}}{{$f}}{{else}}none{{end}}.</p>
<p><strong>Awaiting a user site type (c) write-up:</strong> {{range $i, $f := .AwaitingUserSite}}{{if $i}}, {{end}}{{$f}}{{else}}none{{end}}.</p>
<p>The checker judges presence, never quality: it cannot tell a correct socket number from a wrong one, nor a current message format from a stale one. A facility can score 100% and still be useless. RFC 118 is a historical recommendation about documentation practice, not a production protocol recommendation, and the facilities listed here are a teaching set, part transcribed and part constructed.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
