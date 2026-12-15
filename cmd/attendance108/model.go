package main

import (
	"fmt"
	"html/template"
	"math"
	"sort"
	"strings"
)

type Attendee struct {
	Person string `json:"person"`
	Org    string `json:"organization"`
}
type RosterEntry struct {
	Org  string `json:"organization"`
	Kind string `json:"kind"`
}
type PriorMeeting struct {
	Name      string     `json:"name"`
	Attendees []Attendee `json:"attendees"`
}
type Scenario struct {
	Meeting   string        `json:"meeting"`
	Roster    []RosterEntry `json:"roster"`
	Attendees []Attendee    `json:"attendees"`
	Prior     *PriorMeeting `json:"prior_meeting,omitempty"`
}
type Delegation struct {
	Org     string  `json:"organization"`
	Kind    string  `json:"kind"`
	Records int     `json:"attendee_records"`
	People  int     `json:"delegation_size"`
	Share   float64 `json:"share_of_counted_attendance"`
}
type Absence struct {
	Org  string `json:"organization"`
	Kind string `json:"kind"`
}
type Duplicate struct {
	Person string `json:"person"`
	Org    string `json:"organization"`
	Times  int    `json:"times_listed"`
}
type Straddle struct {
	Person string   `json:"person"`
	Orgs   []string `json:"organizations"`
}
type Continuity struct {
	Prior         string   `json:"prior_meeting"`
	PriorRecords  int      `json:"prior_attendee_records"`
	OrgsBoth      []string `json:"organizations_at_both"`
	OrgsNew       []string `json:"organizations_newly_present"`
	OrgsDropped   []string `json:"organizations_dropped"`
	PeopleBoth    []string `json:"people_at_both"`
	PeopleNew     []string `json:"people_newly_present"`
	PeopleDropped []string `json:"people_dropped"`
}
type Report struct {
	Meeting        string       `json:"meeting"`
	Normalisation  string       `json:"normalisation_rule"`
	TieRule        string       `json:"delegation_tie_rule"`
	Records        int          `json:"attendee_records"`
	DistinctPeople int          `json:"distinct_people"`
	RosterSize     int          `json:"roster_organizations"`
	Counted        int          `json:"counted_attendance"`
	Sending        []Delegation `json:"sending_organizations"`
	Absent         []Absence    `json:"rostered_organizations_that_sent_nobody"`
	Unrostered     []Delegation `json:"attending_organizations_not_on_the_roster"`
	Largest        []Delegation `json:"largest_delegations"`
	Smallest       []Delegation `json:"smallest_delegations"`
	TopN           int          `json:"top_organizations_counted"`
	TopShare       float64      `json:"top_organizations_share"`
	Duplicates     []Duplicate  `json:"people_listed_twice_in_one_organization"`
	Straddlers     []Straddle   `json:"people_under_two_organizations"`
	Continuity     *Continuity  `json:"continuity,omitempty"`
}

const (
	maxAttendees  = 500
	normalisation = "Person and organization names are compared after trimming surrounding whitespace and case-folding; the first spelling encountered is displayed. Internal spacing and abbreviated forms are not reconciled."
	tieRule       = "Ties are not broken: every organization sharing the largest or smallest delegation size is listed, ordered case-insensitively by name."
)

var rosterKinds = map[string]bool{"connected": true, "planned": true, "invited": true}

// fold compares a roster field; display always keeps the first spelling seen.
func fold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

type orgTally struct {
	display string
	records int
	people  map[string]int
	order   []string
}

func tallyOrgs(as []Attendee) (map[string]*orgTally, []string) {
	orgs, order := map[string]*orgTally{}, []string{}
	for _, a := range as {
		k := fold(a.Org)
		t, ok := orgs[k]
		if !ok {
			t = &orgTally{display: strings.TrimSpace(a.Org), people: map[string]int{}}
			orgs[k], order = t, append(order, k)
		}
		t.records++
		p := fold(a.Person)
		if t.people[p] == 0 {
			t.order = append(t.order, strings.TrimSpace(a.Person))
		}
		t.people[p]++
	}
	return orgs, order
}

func checkAttendees(label string, as []Attendee) error {
	if len(as) == 0 {
		return fmt.Errorf("%s: no attendees listed", label)
	}
	if len(as) > maxAttendees {
		return fmt.Errorf("%s: %d attendees exceeds the limit of %d", label, len(as), maxAttendees)
	}
	for i, a := range as {
		if fold(a.Person) == "" {
			return fmt.Errorf("%s: attendee %d has a blank person name", label, i+1)
		}
		if fold(a.Org) == "" {
			return fmt.Errorf("%s: attendee %d (%s) has a blank organization", label, i+1, strings.TrimSpace(a.Person))
		}
	}
	return nil
}

func plan(s Scenario) (Report, error) {
	if err := checkAttendees("this meeting", s.Attendees); err != nil {
		return Report{}, err
	}
	if len(s.Roster) == 0 {
		return Report{}, fmt.Errorf("the roster is empty: attendance cannot be reconciled against nothing")
	}
	roster, rosterOrder := map[string]RosterEntry{}, []string{}
	for i, e := range s.Roster {
		k := fold(e.Org)
		if k == "" {
			return Report{}, fmt.Errorf("roster entry %d has a blank organization", i+1)
		}
		if !rosterKinds[e.Kind] {
			return Report{}, fmt.Errorf("roster entry %d (%s) has kind %q, not connected, planned or invited", i+1, strings.TrimSpace(e.Org), e.Kind)
		}
		if _, dup := roster[k]; dup {
			return Report{}, fmt.Errorf("roster entry %d repeats organization %s", i+1, strings.TrimSpace(e.Org))
		}
		roster[k] = RosterEntry{Org: strings.TrimSpace(e.Org), Kind: e.Kind}
		rosterOrder = append(rosterOrder, k)
	}
	if s.Prior != nil {
		if err := checkAttendees("prior meeting", s.Prior.Attendees); err != nil {
			return Report{}, err
		}
	}

	orgs, orgOrder := tallyOrgs(s.Attendees)
	r := Report{
		Meeting: strings.TrimSpace(s.Meeting), Normalisation: normalisation, TieRule: tieRule,
		Records: len(s.Attendees), RosterSize: len(roster),
		Sending: []Delegation{}, Absent: []Absence{}, Unrostered: []Delegation{},
		Largest: []Delegation{}, Smallest: []Delegation{},
		Duplicates: []Duplicate{}, Straddlers: []Straddle{},
	}

	for _, k := range orgOrder {
		r.Counted += len(orgs[k].people)
	}
	for _, k := range orgOrder {
		t := orgs[k]
		d := Delegation{Org: t.display, Kind: "not on roster", Records: t.records, People: len(t.people)}
		if e, ok := roster[k]; ok {
			d.Kind = e.Kind
		}
		if r.Counted > 0 {
			d.Share = math.Round(float64(d.People)/float64(r.Counted)*10000) / 10000
		}
		r.Sending = append(r.Sending, d)
		if _, ok := roster[k]; !ok {
			r.Unrostered = append(r.Unrostered, d)
		}
	}
	byName := func(rows []Delegation) {
		sort.SliceStable(rows, func(i, j int) bool { return fold(rows[i].Org) < fold(rows[j].Org) })
	}
	byName(r.Unrostered)
	byName(r.Sending)
	sort.SliceStable(r.Sending, func(i, j int) bool { return r.Sending[i].People > r.Sending[j].People })

	for _, k := range rosterOrder {
		if _, sent := orgs[k]; !sent {
			r.Absent = append(r.Absent, Absence{Org: roster[k].Org, Kind: roster[k].Kind})
		}
	}
	sort.SliceStable(r.Absent, func(i, j int) bool { return fold(r.Absent[i].Org) < fold(r.Absent[j].Org) })

	high, low := r.Sending[0].People, r.Sending[len(r.Sending)-1].People
	for _, d := range r.Sending {
		if d.People == high {
			r.Largest = append(r.Largest, d)
		}
		if d.People == low {
			r.Smallest = append(r.Smallest, d)
		}
	}
	byName(r.Largest)
	byName(r.Smallest)

	r.TopN = 3
	if len(r.Sending) < r.TopN {
		r.TopN = len(r.Sending)
	}
	top := 0
	for _, d := range r.Sending[:r.TopN] {
		top += d.People
	}
	if r.Counted > 0 {
		r.TopShare = math.Round(float64(top)/float64(r.Counted)*10000) / 10000
	}

	people, peopleOrder := map[string]*orgTally{}, []string{}
	for _, k := range orgOrder {
		t := orgs[k]
		for _, display := range t.order {
			if n := t.people[fold(display)]; n > 1 {
				r.Duplicates = append(r.Duplicates, Duplicate{Person: display, Org: t.display, Times: n})
			}
			p := fold(display)
			s, ok := people[p]
			if !ok {
				s = &orgTally{display: display, people: map[string]int{}}
				people[p], peopleOrder = s, append(peopleOrder, p)
			}
			if s.people[k] == 0 {
				s.order = append(s.order, t.display)
			}
			s.people[k]++
		}
	}
	r.DistinctPeople = len(peopleOrder)
	sort.SliceStable(r.Duplicates, func(i, j int) bool { return fold(r.Duplicates[i].Person) < fold(r.Duplicates[j].Person) })
	for _, p := range peopleOrder {
		if len(people[p].order) > 1 {
			r.Straddlers = append(r.Straddlers, Straddle{Person: people[p].display, Orgs: people[p].order})
		}
	}
	sort.SliceStable(r.Straddlers, func(i, j int) bool { return fold(r.Straddlers[i].Person) < fold(r.Straddlers[j].Person) })

	if s.Prior != nil {
		priorOrgs, priorOrgOrder := tallyOrgs(s.Prior.Attendees)
		c := Continuity{
			Prior: strings.TrimSpace(s.Prior.Name), PriorRecords: len(s.Prior.Attendees),
			OrgsBoth: []string{}, OrgsNew: []string{}, OrgsDropped: []string{},
			PeopleBoth: []string{}, PeopleNew: []string{}, PeopleDropped: []string{},
		}
		for _, k := range orgOrder {
			if _, was := priorOrgs[k]; was {
				c.OrgsBoth = append(c.OrgsBoth, orgs[k].display)
			} else {
				c.OrgsNew = append(c.OrgsNew, orgs[k].display)
			}
		}
		for _, k := range priorOrgOrder {
			if _, now := orgs[k]; !now {
				c.OrgsDropped = append(c.OrgsDropped, priorOrgs[k].display)
			}
		}
		priorPeople, priorPeopleOrder := map[string]string{}, []string{}
		for _, a := range s.Prior.Attendees {
			if p := fold(a.Person); priorPeople[p] == "" {
				priorPeople[p] = strings.TrimSpace(a.Person)
				priorPeopleOrder = append(priorPeopleOrder, p)
			}
		}
		for _, p := range peopleOrder {
			if _, was := priorPeople[p]; was {
				c.PeopleBoth = append(c.PeopleBoth, people[p].display)
			} else {
				c.PeopleNew = append(c.PeopleNew, people[p].display)
			}
		}
		for _, p := range priorPeopleOrder {
			if _, now := people[p]; !now {
				c.PeopleDropped = append(c.PeopleDropped, priorPeople[p])
			}
		}
		for _, list := range [][]string{c.OrgsBoth, c.OrgsNew, c.OrgsDropped, c.PeopleBoth, c.PeopleNew, c.PeopleDropped} {
			sort.SliceStable(list, func(i, j int) bool { return fold(list[i]) < fold(list[j]) })
		}
		r.Continuity = &c
	}
	return r, nil
}

func (d Delegation) ShareText() string { return fmt.Sprintf("%.1f%%", d.Share*100) }
func (r Report) TopShareText() string  { return fmt.Sprintf("%.1f%%", r.TopShare*100) }

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 108 &middot; Attendance versus roster reconciliation</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 108 &middot; Attendance versus roster reconciliation</h1>
<p>RFC 108, <em>Addendum to NWG Meeting Notes</em>, was written by R. Watson of SRI-ARC on 25 March 1971. It is a one-item addendum: the attendance list for the Network Working Group meeting held at Urbana on 17&ndash;19 February 1971, which the meeting notes had gone out without. <strong>RFC 108 updates RFC 101</strong>, the notes themselves. The whole note is a list of people grouped under the organizations that sent them.</p>
<p>A list of who came only becomes useful next to a list of who was expected. This page reconciles the Urbana attendance list against a roster of the organizations the network expected to take part &mdash; each marked a connected site, a planned site, or an invited non-site participant &mdash; and against the roster of an earlier meeting. It reports which rostered organizations sent nobody, which organizations turned up without being on the roster at all, how large each delegation was, what changed since the earlier meeting, and two kinds of data-quality finding in the list itself. Nothing here is a judgement about the people named; an organization sending nobody is a fact about the meeting, and an organization missing from the roster is a gap in the roster.</p>
<article><h2>{{.Meeting}}</h2>
<p>{{.Records}} attendee records &middot; {{.DistinctPeople}} distinct people &middot; {{len .Sending}} organizations present &middot; {{.RosterSize}} organizations on the roster</p>

<h3>Representation: rostered organizations that sent nobody</h3>
{{if .Absent}}<table><thead><tr><th scope="col">Organization</th><th scope="col">Roster kind</th></tr></thead><tbody>
{{range .Absent}}<tr><td>{{.Org}}</td><td>{{.Kind}}</td></tr>{{end}}</tbody></table>
<p>{{len .Absent}} of {{.RosterSize}} rostered organizations are unrepresented in the Urbana list.</p>
{{else}}<p>Every rostered organization sent at least one person.</p>{{end}}

<h3>Delegation size</h3>
<table><thead><tr><th scope="col">Organization</th><th scope="col">Roster kind</th><th scope="col">Attendee records</th><th scope="col">Delegation size</th><th scope="col">Share of counted attendance</th></tr></thead><tbody>
{{range .Sending}}<tr><td>{{.Org}}</td><td>{{.Kind}}</td><td>{{.Records}}</td><td>{{.People}}</td><td>{{.ShareText}}</td></tr>{{end}}</tbody></table>
<p>Largest: {{range .Largest}}{{.Org}} ({{.People}}) {{end}}&middot; Smallest: {{range .Smallest}}{{.Org}} ({{.People}}) {{end}}</p>
<p>The top {{.TopN}} organizations hold {{.TopShareText}} of the {{.Counted}} counted delegation places. {{.TieRule}}</p>

<h3>Organizations present but not on the roster</h3>
{{if .Unrostered}}<table><thead><tr><th scope="col">Organization</th><th scope="col">Delegation size</th></tr></thead><tbody>
{{range .Unrostered}}<tr><td>{{.Org}}</td><td>{{.People}}</td></tr>{{end}}</tbody></table>
<p>These are roster gaps, not gatecrashers: the organization was at the meeting and the roster failed to anticipate it.</p>
{{else}}<p>Every organization present is on the roster.</p>{{end}}

{{with .Continuity}}<h3>Continuity against {{.Prior}}</h3>
<p>Compared with {{.PriorRecords}} earlier attendee records.</p>
<table><tbody>
<tr><th scope="row">Organizations at both</th><td>{{range .OrgsBoth}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">Organizations newly present</th><td>{{range .OrgsNew}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">Organizations dropped</th><td>{{range .OrgsDropped}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">People at both</th><td>{{range .PeopleBoth}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">People newly present</th><td>{{range .PeopleNew}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
<tr><th scope="row">People dropped</th><td>{{range .PeopleDropped}}{{.}} &middot; {{else}}&mdash;{{end}}</td></tr>
</tbody></table>{{end}}

<h3>Data-quality findings</h3>
{{if .Duplicates}}<table><thead><tr><th scope="col">Person</th><th scope="col">Organization</th><th scope="col">Times listed</th></tr></thead><tbody>
{{range .Duplicates}}<tr><td>{{.Person}}</td><td>{{.Org}}</td><td>{{.Times}}</td></tr>{{end}}</tbody></table>
{{else}}<p>Nobody is listed twice under one organization.</p>{{end}}
{{if .Straddlers}}<table><thead><tr><th scope="col">Person</th><th scope="col">Organizations</th></tr></thead><tbody>
{{range .Straddlers}}<tr><td>{{.Person}}</td><td>{{range .Orgs}}{{.}} &middot; {{end}}</td></tr>{{end}}</tbody></table>
{{else}}<p>Nobody appears under two organizations.</p>{{end}}
<p>{{.Normalisation}} Two genuinely different people who share a name are therefore merged and reported as a duplicate, and one person recorded under two spellings is not merged at all. Every finding here needs a human to confirm it.</p>
</article>
<p>The attendance list is transcribed from RFC 108. In the archived text, <code>Raytheon</code> is indented at the same level as RAND's attendee, so a careless reading files Tom O'Sullivan under RAND; Raytheon is a separate organization and he is listed under it here. The roster and the earlier meeting's list are constructed for this lab and are not from RFC 108. Continuity across the sessions of a single meeting is the subject of the sibling RFC 82 lab, not this one.</p>
<p>Educational model, not historical compliance. These are historical documents, not production protocol recommendations.</p>
<p>Static saved Go output; there is no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc108.txt">Official RFC 108</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
