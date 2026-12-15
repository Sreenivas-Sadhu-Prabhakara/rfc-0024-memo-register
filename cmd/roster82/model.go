package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

type Attendee struct {
	Person string `json:"person"`
	Org    string `json:"organization"`
}
type Session struct {
	Name      string     `json:"name"`
	Attendees []Attendee `json:"attendees"`
}
type Scenario struct {
	Sessions []Session `json:"sessions"`
}
type OrgCount struct {
	Org   string `json:"organization"`
	Count int    `json:"attendees"`
}
type SessionReport struct {
	Name           string     `json:"name"`
	Headcount      int        `json:"headcount"`
	DistinctPeople int        `json:"distinct_people"`
	OrgCount       int        `json:"distinct_organizations"`
	MultiPersonOrg []OrgCount `json:"organizations_with_more_than_one_attendee"`
	Duplicates     []string   `json:"people_listed_more_than_once"`
}
type OrgSummary struct {
	Org       string   `json:"organization"`
	Records   int      `json:"attendee_records"`
	People    int      `json:"distinct_people"`
	Sessions  int      `json:"sessions_attended"`
	Attended  []string `json:"session_names"`
	EverySess bool     `json:"at_every_session"`
}
type PersonSummary struct {
	Person    string   `json:"person"`
	Records   int      `json:"attendee_records"`
	Sessions  int      `json:"sessions_attended"`
	Attended  []string `json:"session_names"`
	Orgs      []string `json:"organizations"`
	EverySess bool     `json:"at_every_session"`
}
type Conflict struct {
	Person string   `json:"person"`
	Orgs   []string `json:"organizations"`
}
type Report struct {
	Normalisation string          `json:"normalisation_rule"`
	SessionCount  int             `json:"session_count"`
	TotalRecords  int             `json:"total_attendee_records"`
	Sessions      []SessionReport `json:"sessions"`
	Organizations []OrgSummary    `json:"organizations"`
	People        []PersonSummary `json:"people"`
	OrgsEvery     []string        `json:"organizations_at_every_session"`
	OrgsSome      []string        `json:"organizations_at_some_sessions"`
	OrgsOnce      []string        `json:"organizations_at_exactly_one_session"`
	PeopleEvery   []string        `json:"people_at_every_session"`
	Conflicts     []Conflict      `json:"people_with_conflicting_organizations"`
}

// key folds a roster field for comparison only; the first spelling seen is displayed.
func key(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

type tally struct {
	display  string
	records  int
	sessions map[int]bool
	order    []string
	seen     map[string]bool
}

func (t *tally) note(display string, session int) {
	if t.sessions == nil {
		t.display, t.sessions, t.seen = display, map[int]bool{}, map[string]bool{}
	}
	t.records++
	t.sessions[session] = true
}

func (t *tally) link(display string) {
	if !t.seen[key(display)] {
		t.seen[key(display)] = true
		t.order = append(t.order, display)
	}
}

func (t tally) names(s Scenario) []string {
	out := []string{}
	for i, session := range s.Sessions {
		if t.sessions[i] {
			out = append(out, session.Name)
		}
	}
	return out
}

func plan(s Scenario) (Report, error) {
	r := Report{
		Normalisation: "Person and organization names are compared after trimming, collapsing internal whitespace and case-folding; the first spelling encountered is displayed.",
		Sessions:      []SessionReport{},
		Organizations: []OrgSummary{},
		People:        []PersonSummary{},
		OrgsEvery:     []string{},
		OrgsSome:      []string{},
		OrgsOnce:      []string{},
		PeopleEvery:   []string{},
		Conflicts:     []Conflict{},
	}
	if len(s.Sessions) < 1 || len(s.Sessions) > 20 {
		return Report{}, fmt.Errorf("expected 1..20 sessions, got %d", len(s.Sessions))
	}
	for _, session := range s.Sessions {
		if key(session.Name) == "" {
			return Report{}, fmt.Errorf("session name must not be blank")
		}
		if len(session.Attendees) < 1 {
			return Report{}, fmt.Errorf("session %q has no attendees", session.Name)
		}
		r.TotalRecords += len(session.Attendees)
		for _, a := range session.Attendees {
			if key(a.Person) == "" {
				return Report{}, fmt.Errorf("session %q has an attendee with a blank person name", session.Name)
			}
			if key(a.Org) == "" {
				return Report{}, fmt.Errorf("session %q: attendee %q has a blank organization", session.Name, a.Person)
			}
		}
	}
	if r.TotalRecords > 500 {
		return Report{}, fmt.Errorf("expected at most 500 attendee records, got %d", r.TotalRecords)
	}
	r.SessionCount = len(s.Sessions)

	orgs, people := map[string]*tally{}, map[string]*tally{}
	orgPeople := map[string]map[string]bool{}
	for i, session := range s.Sessions {
		row := SessionReport{Name: session.Name, Headcount: len(session.Attendees), MultiPersonOrg: []OrgCount{}, Duplicates: []string{}}
		here, orgHere, orgSpelling := map[string]int{}, map[string]int{}, map[string]string{}
		for _, a := range session.Attendees {
			pk, ok := key(a.Person), key(a.Org)
			if here[pk]++; here[pk] == 2 {
				row.Duplicates = append(row.Duplicates, a.Person)
			}
			if orgHere[ok]++; orgHere[ok] == 1 {
				orgSpelling[ok] = a.Org
			}
			if orgs[ok] == nil {
				orgs[ok] = &tally{}
			}
			orgs[ok].note(a.Org, i)
			if people[pk] == nil {
				people[pk] = &tally{}
			}
			people[pk].note(a.Person, i)
			people[pk].link(a.Org)
			if orgPeople[ok] == nil {
				orgPeople[ok] = map[string]bool{}
			}
			orgPeople[ok][pk] = true
		}
		row.OrgCount, row.DistinctPeople = len(orgHere), len(here)
		for ok, n := range orgHere {
			if n > 1 {
				row.MultiPersonOrg = append(row.MultiPersonOrg, OrgCount{Org: orgSpelling[ok], Count: n})
			}
		}
		sort.Slice(row.MultiPersonOrg, func(a, b int) bool { return row.MultiPersonOrg[a].Org < row.MultiPersonOrg[b].Org })
		sort.Strings(row.Duplicates)
		r.Sessions = append(r.Sessions, row)
	}

	for _, k := range sorted(orgs) {
		t := orgs[k]
		row := OrgSummary{Org: t.display, Records: t.records, People: len(orgPeople[k]), Sessions: len(t.sessions), Attended: t.names(s)}
		row.EverySess = row.Sessions == r.SessionCount
		r.Organizations = append(r.Organizations, row)
		switch {
		case row.EverySess:
			r.OrgsEvery = append(r.OrgsEvery, row.Org)
		default:
			r.OrgsSome = append(r.OrgsSome, row.Org)
		}
		if row.Sessions == 1 {
			r.OrgsOnce = append(r.OrgsOnce, row.Org)
		}
	}
	for _, k := range sorted(people) {
		t := people[k]
		row := PersonSummary{Person: t.display, Records: t.records, Sessions: len(t.sessions), Attended: t.names(s), Orgs: t.order}
		row.EverySess = row.Sessions == r.SessionCount
		r.People = append(r.People, row)
		if row.EverySess {
			r.PeopleEvery = append(r.PeopleEvery, row.Person)
		}
		if len(row.Orgs) > 1 {
			r.Conflicts = append(r.Conflicts, Conflict{Person: row.Person, Orgs: row.Orgs})
		}
	}
	return r, nil
}

func sorted(m map[string]*tally) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 82 · Multi-session attendance register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 82 · Multi-session attendance register</h1>
<p>RFC 82, <em>Network Meeting Notes</em>, was written by Edwin W. Meyer, Jr. of MIT Project MAC and published on 9 December 1970. It transcribes his own notes from three network meetings held in Houston during the 1970 Fall Joint Computer Conference, and it carries an attendee roster for the first of them.</p>
<p>Meyer's own caveat, which this page repeats rather than hides: &ldquo;Although I have tried to be objective, unavoidably these notes present a biased view of the meetings. This is due in part to my preoccupation with certain topics and possible misunderstanding of various discussions. While I have tried to accurately paraphrase the statements of the attendees, the import of some may have been twisted.&rdquo; Every figure below is derived from that imperfect paraphrase.</p>
<p>The register counts who was in the room, which organizations sent more than one person, and which organizations and people stayed for all three meetings. {{.Normalisation}}</p>
<p>Sessions: {{.SessionCount}} · Attendee records: {{.TotalRecords}}</p>
<h2>Per session</h2>
<table><thead><tr><th>Session</th><th>Headcount</th><th>Distinct people</th><th>Distinct organizations</th><th>Organizations with more than one attendee</th><th>Listed more than once</th></tr></thead><tbody>
{{range .Sessions}}<tr><td>{{.Name}}</td><td>{{.Headcount}}</td><td>{{.DistinctPeople}}</td><td>{{.OrgCount}}</td><td>{{range $i, $o := .MultiPersonOrg}}{{if $i}}; {{end}}{{$o.Org}} ({{$o.Count}}){{else}}none{{end}}</td><td>{{range $i, $d := .Duplicates}}{{if $i}}; {{end}}{{$d}}{{else}}none{{end}}</td></tr>{{end}}</tbody></table>
<h2>Continuity of representation</h2>
<p>Organizations at every session: {{range $i, $o := .OrgsEvery}}{{if $i}}, {{end}}{{$o}}{{else}}none{{end}}</p>
<p>Organizations at only some sessions: {{range $i, $o := .OrgsSome}}{{if $i}}, {{end}}{{$o}}{{else}}none{{end}}</p>
<p>Organizations at exactly one session: {{range $i, $o := .OrgsOnce}}{{if $i}}, {{end}}{{$o}}{{else}}none{{end}}</p>
<p>People at every session: {{range $i, $p := .PeopleEvery}}{{if $i}}, {{end}}{{$p}}{{else}}none{{end}}</p>
<h2>Per organization</h2>
<table><thead><tr><th>Organization</th><th>Attendee records</th><th>Distinct people</th><th>Sessions</th><th>Present at</th></tr></thead><tbody>
{{range .Organizations}}<tr><td>{{.Org}}</td><td>{{.Records}}</td><td>{{.People}}</td><td>{{.Sessions}}</td><td>{{range $i, $n := .Attended}}{{if $i}}; {{end}}{{$n}}{{end}}</td></tr>{{end}}</tbody></table>
<h2>Per person</h2>
<table><thead><tr><th>Person</th><th>Organization(s) as listed</th><th>Attendee records</th><th>Sessions</th><th>Present at</th></tr></thead><tbody>
{{range .People}}<tr><td>{{.Person}}</td><td>{{range $i, $o := .Orgs}}{{if $i}}; {{end}}{{$o}}{{end}}</td><td>{{.Records}}</td><td>{{.Sessions}}</td><td>{{range $i, $n := .Attended}}{{if $i}}; {{end}}{{$n}}{{end}}</td></tr>{{end}}</tbody></table>
<h2>Data-quality findings</h2>
<p>People listed under more than one organization across sessions: {{range $i, $c := .Conflicts}}{{if $i}}; {{end}}{{$c.Person}} ({{range $j, $o := $c.Orgs}}{{if $j}}, {{end}}{{$o}}{{end}}){{else}}none</p><p>{{end}}A conflicting organization and a within-session duplicate are reported, never resolved: the register has no basis for choosing which entry is right, so the choice stays with a human reader.</p>
<p>Only the Monday meeting carries a written roster in RFC 82. For the Tuesday and Wednesday meetings the note records no roster at all, so those sessions are modelled from the people the note shows speaking, with their affiliations taken from the Monday roster. Those two headcounts are therefore a floor, not an attendance count: anyone present who did not speak, or whose remark the note attributes to an organization rather than a person, is missing. The note also attributes some remarks to &ldquo;--&rdquo;, &ldquo;?&rdquo;, &ldquo;Various&rdquo;, &ldquo;UI&rdquo;, &ldquo;Illinois&rdquo; and &ldquo;MITRE&rdquo;, which name no person and are excluded.</p>
<p>Folding names to compare them will merge two genuinely different people who share a name, and will not merge one person recorded under two spellings. This is an educational administrative model of a historical roster, not a historical attendance record or a production registry.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc82.txt">Official RFC 82</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
