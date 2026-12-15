package main

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

// Every date comes from the input; nothing here reads the system clock.
const (
	dateLayout     = "2006-01-02"
	kindReport     = "report"
	kindPaper      = "position_paper"
	maxSites       = 50
	maxTopics      = 50
	maxSubmissions = 200
	maxAllowance   = 600
)

type Site struct {
	Name         string `json:"name"`
	New          bool   `json:"new,omitempty"`
	Notified     *int   `json:"notified_minutes,omitempty"`
	NotReporting bool   `json:"not_reporting,omitempty"`
}

type Topic struct {
	Name      string `json:"name"`
	Committee string `json:"committee,omitempty"`
}

type Submission struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Kind      string `json:"kind"`
	Subject   string `json:"subject"`
	Published string `json:"published"`
}

type Scenario struct {
	Meeting     string       `json:"meeting"`
	Deadline    string       `json:"deadline"`
	AsOf        string       `json:"as_of"`
	MinMinutes  int          `json:"min_minutes"`
	MaxMinutes  int          `json:"max_minutes"`
	PhaseTwo    []Topic      `json:"phase_two_topics"`
	PhaseThree  []Topic      `json:"phase_three_topics"`
	Sites       []Site       `json:"sites"`
	Submissions []Submission `json:"submissions"`
}

type SiteBudget struct {
	Name      string `json:"name"`
	New       bool   `json:"new"`
	Reporting bool   `json:"reporting"`
	Notified  bool   `json:"notified"`
	Min       int    `json:"min_minutes"`
	Max       int    `json:"max_minutes"`
}

type PhaseOne struct {
	Sites      []SiteBudget `json:"sites"`
	Expected   int          `json:"sites_expected"`
	Reporting  int          `json:"sites_reporting"`
	MinMinutes int          `json:"total_min_minutes"`
	MaxMinutes int          `json:"total_max_minutes"`
}

type Filing struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Kind      string `json:"kind"`
	Subject   string `json:"subject"`
	Published string `json:"published"`
	DaysLate  int    `json:"days_late"`
	OnTime    bool   `json:"on_time"`
}

type Compliance struct {
	OnTime         []Filing `json:"on_time"`
	Late           []Filing `json:"late"`
	NoStatusReport []string `json:"sites_without_a_written_status_report"`
	DeadlinePassed bool     `json:"deadline_passed_on_as_of_date"`
	DaysToDeadline int      `json:"days_from_as_of_to_deadline"`
}

type TopicStatus struct {
	Name         string `json:"name"`
	Committee    string `json:"committee,omitempty"`
	Report       string `json:"committee_report,omitempty"`
	ReportLate   bool   `json:"committee_report_late,omitempty"`
	Paper        string `json:"position_paper,omitempty"`
	PaperLate    bool   `json:"position_paper_late,omitempty"`
	State        string `json:"state"`
	MaterialLate bool   `json:"material_late_or_absent"`
}

type PhaseTwo struct {
	Ready          []TopicStatus `json:"committee_report_filed"`
	ReportOutstand []TopicStatus `json:"committee_but_no_report"`
	NoCommittee    []TopicStatus `json:"no_committee"`
}

type PhaseThree struct {
	Opened   []TopicStatus `json:"opened_by_position_paper"`
	Unopened []TopicStatus `json:"no_introductory_position_paper"`
}

type Item struct {
	Order int    `json:"order"`
	Phase int    `json:"phase"`
	Title string `json:"title"`
	Min   int    `json:"min_minutes,omitempty"`
	Max   int    `json:"max_minutes,omitempty"`
	Timed bool   `json:"timed"`
	Note  string `json:"note,omitempty"`
}

type Report struct {
	Meeting    string     `json:"meeting"`
	Deadline   string     `json:"deadline"`
	AsOf       string     `json:"as_of"`
	Default    string     `json:"default_allowance"`
	PhaseOne   PhaseOne   `json:"phase_one"`
	Compliance Compliance `json:"submission_compliance"`
	PhaseTwo   PhaseTwo   `json:"phase_two"`
	PhaseThree PhaseThree `json:"phase_three"`
	Agenda     []Item     `json:"agenda"`
}

func (i Item) AllowanceText() string {
	if !i.Timed {
		return "no fixed allowance"
	}
	if i.Min == i.Max {
		return fmt.Sprintf("%d min", i.Min)
	}
	return fmt.Sprintf("%d-%d min", i.Min, i.Max)
}

func (i Item) NoteText() string {
	if i.Note == "" {
		return "material in hand"
	}
	return i.Note
}

func (c Compliance) DeadlineText() string {
	if c.DeadlinePassed {
		return fmt.Sprintf("the deadline was %d day(s) before the as-of date", -c.DaysToDeadline)
	}
	return fmt.Sprintf("the deadline is %d day(s) after the as-of date", c.DaysToDeadline)
}

func label(v string) bool { return v != "" && strings.TrimSpace(v) == v && len(v) <= 100 }

// date parses a plain UTC calendar date; the round trip rejects sloppy forms
// such as 1971-5-1 that time.Parse would otherwise accept.
func date(v, what string) (time.Time, error) {
	t, e := time.Parse(dateLayout, v)
	if e != nil || t.Format(dateLayout) != v {
		return time.Time{}, fmt.Errorf("%s %q is not a valid YYYY-MM-DD date", what, v)
	}
	return t, nil
}

func days(a, b time.Time) int { return int(a.Sub(b) / (24 * time.Hour)) }

func checkTopics(topics []Topic, phase string, seen map[string]string) error {
	if len(topics) > maxTopics {
		return fmt.Errorf("%s holds %d topics; at most %d are accepted", phase, len(topics), maxTopics)
	}
	for _, t := range topics {
		if !label(t.Name) {
			return fmt.Errorf("every %s topic needs a trimmed name of 1..100 bytes", phase)
		}
		if t.Committee != "" && !label(t.Committee) {
			return fmt.Errorf("the committee owning %q must be a trimmed name of 1..100 bytes", t.Name)
		}
		if was, dup := seen[t.Name]; dup {
			return fmt.Errorf("%q is already used as a %s; submission subjects would be ambiguous", t.Name, was)
		}
		seen[t.Name] = phase + " topic"
	}
	return nil
}

func plan(s Scenario) (Report, error) {
	if !label(s.Meeting) {
		return Report{}, fmt.Errorf("the meeting name must be a trimmed name of 1..100 bytes")
	}
	if s.Deadline == "" {
		return Report{}, fmt.Errorf("the publication deadline is required")
	}
	if s.AsOf == "" {
		return Report{}, fmt.Errorf("the as-of date the agenda is composed on is required")
	}
	deadline, err := date(s.Deadline, "publication deadline")
	if err != nil {
		return Report{}, err
	}
	asOf, err := date(s.AsOf, "as-of date")
	if err != nil {
		return Report{}, err
	}
	if len(s.Sites) == 0 && len(s.PhaseTwo) == 0 && len(s.PhaseThree) == 0 {
		return Report{}, fmt.Errorf("no sites and no topics: there is no agenda to compose")
	}
	if len(s.Sites) > maxSites {
		return Report{}, fmt.Errorf("%d sites listed; at most %d are accepted", len(s.Sites), maxSites)
	}
	if len(s.Submissions) > maxSubmissions {
		return Report{}, fmt.Errorf("%d submissions listed; at most %d are accepted", len(s.Submissions), maxSubmissions)
	}
	if s.MinMinutes <= 0 || s.MaxMinutes <= 0 {
		return Report{}, fmt.Errorf("the per-site allowance must be positive at both ends")
	}
	if s.MinMinutes > s.MaxMinutes {
		return Report{}, fmt.Errorf("minimum allowance %d exceeds maximum allowance %d", s.MinMinutes, s.MaxMinutes)
	}
	if s.MaxMinutes > maxAllowance {
		return Report{}, fmt.Errorf("the maximum allowance of %d minutes exceeds %d", s.MaxMinutes, maxAllowance)
	}

	seen := map[string]string{}
	for _, site := range s.Sites {
		if !label(site.Name) {
			return Report{}, fmt.Errorf("every site needs a trimmed name of 1..100 bytes")
		}
		if site.Notified != nil && (*site.Notified <= 0 || *site.Notified > maxAllowance) {
			return Report{}, fmt.Errorf("the notified allowance for %q must be 1..%d minutes", site.Name, maxAllowance)
		}
		if was, dup := seen[site.Name]; dup {
			return Report{}, fmt.Errorf("%q is already used as a %s; submission subjects would be ambiguous", site.Name, was)
		}
		seen[site.Name] = "site"
	}
	if err := checkTopics(s.PhaseTwo, "phase two", seen); err != nil {
		return Report{}, err
	}
	if err := checkTopics(s.PhaseThree, "phase three", seen); err != nil {
		return Report{}, err
	}

	type filed struct {
		title string
		late  bool
		found bool
	}
	reports, papers := map[string]filed{}, map[string]filed{}
	compliance := Compliance{
		OnTime:         []Filing{},
		Late:           []Filing{},
		NoStatusReport: []string{},
		DaysToDeadline: days(deadline, asOf),
	}
	compliance.DeadlinePassed = compliance.DaysToDeadline < 0
	for _, sub := range s.Submissions {
		if !label(sub.Title) || !label(sub.Author) || !label(sub.Subject) {
			return Report{}, fmt.Errorf("every submission needs a trimmed title, author and subject of 1..100 bytes")
		}
		if sub.Kind != kindReport && sub.Kind != kindPaper {
			return Report{}, fmt.Errorf("submission %q has kind %q; expected %q or %q", sub.Title, sub.Kind, kindReport, kindPaper)
		}
		if _, known := seen[sub.Subject]; !known {
			return Report{}, fmt.Errorf("submission %q names subject %q, which is neither a listed site nor a listed topic", sub.Title, sub.Subject)
		}
		published, err := date(sub.Published, "publication date of "+sub.Title)
		if err != nil {
			return Report{}, err
		}
		// A paper published on the deadline itself counts as on time.
		f := Filing{Title: sub.Title, Author: sub.Author, Kind: sub.Kind, Subject: sub.Subject, Published: sub.Published, DaysLate: days(published, deadline)}
		f.OnTime = f.DaysLate <= 0
		if f.OnTime {
			f.DaysLate = 0
			compliance.OnTime = append(compliance.OnTime, f)
		} else {
			compliance.Late = append(compliance.Late, f)
		}
		into := reports
		if sub.Kind == kindPaper {
			into = papers
		}
		// The first filing on a subject stands, unless a later one beat the deadline.
		if prior, ok := into[sub.Subject]; !ok || (prior.late && f.OnTime) {
			into[sub.Subject] = filed{title: sub.Title, late: !f.OnTime, found: true}
		}
	}

	phaseOne := PhaseOne{Sites: []SiteBudget{}, Expected: len(s.Sites)}
	agenda := []Item{}
	for _, site := range s.Sites {
		row := SiteBudget{Name: site.Name, New: site.New, Reporting: !site.NotReporting, Min: s.MinMinutes, Max: s.MaxMinutes}
		if site.Notified != nil {
			row.Notified, row.Min, row.Max = true, *site.Notified, *site.Notified
		}
		if row.Reporting {
			phaseOne.Reporting++
			phaseOne.MinMinutes += row.Min
			phaseOne.MaxMinutes += row.Max
		}
		phaseOne.Sites = append(phaseOne.Sites, row)

		status := reports[site.Name]
		if !status.found {
			compliance.NoStatusReport = append(compliance.NoStatusReport, site.Name)
		}
		if !row.Reporting {
			continue
		}
		title := "Status report: " + site.Name
		if site.New {
			title = "Introduction and attachment plans: " + site.Name
		}
		note := ""
		switch {
		case !status.found:
			note = "no written status report filed"
		case status.late:
			note = "written status report published after the deadline"
		}
		agenda = append(agenda, Item{Phase: 1, Title: title, Min: row.Min, Max: row.Max, Timed: true, Note: note})
	}

	phaseTwo := PhaseTwo{Ready: []TopicStatus{}, ReportOutstand: []TopicStatus{}, NoCommittee: []TopicStatus{}}
	for _, topic := range s.PhaseTwo {
		rep, paper := reports[topic.Name], papers[topic.Name]
		row := TopicStatus{Name: topic.Name, Committee: topic.Committee, Report: rep.title, ReportLate: rep.late, Paper: paper.title, PaperLate: paper.late}
		switch {
		case topic.Committee == "" && paper.found:
			row.State, row.MaterialLate = "no committee; covered by a position paper", paper.late
			phaseTwo.NoCommittee = append(phaseTwo.NoCommittee, row)
		case topic.Committee == "":
			row.State, row.MaterialLate = "no committee and no position paper", true
			phaseTwo.NoCommittee = append(phaseTwo.NoCommittee, row)
		case rep.found:
			row.State, row.MaterialLate = "committee report filed", rep.late
			phaseTwo.Ready = append(phaseTwo.Ready, row)
		default:
			row.State, row.MaterialLate = "committee report outstanding", true
			phaseTwo.ReportOutstand = append(phaseTwo.ReportOutstand, row)
		}
		note := ""
		if row.MaterialLate {
			note = row.State
			if rep.late || paper.late {
				note += ", published after the deadline"
			}
		}
		agenda = append(agenda, Item{Phase: 2, Title: topic.Name, Note: note})
	}

	phaseThree := PhaseThree{Opened: []TopicStatus{}, Unopened: []TopicStatus{}}
	for _, topic := range s.PhaseThree {
		paper := papers[topic.Name]
		row := TopicStatus{Name: topic.Name, Committee: topic.Committee, Paper: paper.title, PaperLate: paper.late}
		note := ""
		if paper.found {
			row.State, row.MaterialLate = "opened by an introductory position paper", paper.late
			if paper.late {
				note = "introductory position paper published after the deadline"
			}
			phaseThree.Opened = append(phaseThree.Opened, row)
		} else {
			row.State, row.MaterialLate = "no introductory position paper", true
			note = "no introductory position paper"
			phaseThree.Unopened = append(phaseThree.Unopened, row)
		}
		agenda = append(agenda, Item{Phase: 3, Title: topic.Name, Note: note})
	}

	for i := range agenda {
		agenda[i].Order = i + 1
	}
	return Report{
		Meeting:    s.Meeting,
		Deadline:   s.Deadline,
		AsOf:       s.AsOf,
		Default:    fmt.Sprintf("%d-%d minutes a site", s.MinMinutes, s.MaxMinutes),
		PhaseOne:   phaseOne,
		Compliance: compliance,
		PhaseTwo:   phaseTwo,
		PhaseThree: phaseThree,
		Agenda:     agenda,
	}, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 116 &middot; Three-phase agenda composer</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e6edf5;padding:0 .2rem}</style>
<h1>RFC 116 &middot; Three-phase agenda composer</h1>
<p>In April 1971 Steve Crocker proposed organising the May Network Working Group meeting in Atlantic City around advertised topics in three phases. <strong>Phase one</strong> is status reports from each existing site on its software and hardware development and its use of the network, introductions from new sites and agencies with their attachment plans, and reviews of the ILLIAC IV, the List machine and the terminal IMP; each site was assumed to need 5 to 10 minutes unless the chairman was notified otherwise, and a short written status report was expected too. <strong>Phase two</strong> is network-wide topics already in flight, such as the NIC, the Form Machine, Telnet and Logger Protocol, with committees preparing reports and any view no committee represented set out in a position paper. <strong>Phase three</strong> is new topics: the long-range goals of the NWG, operational goals for the next six months, and whether the group should have more or less structure; a new topic is best opened with an introductory position paper.</p>
<p>The note says a major factor in the meeting's effectiveness would be the written material available beforehand: reports and position papers were to be published in RFC form by 1 May 1971, and the agenda itself was to be composed from suggestions and published about the same date. Reading the room for ten minutes is cheap; reading a paper nobody wrote is impossible, so the deadline is what decides whether a slot is a discussion or an introduction. This lab composes the running order from a scenario and marks every item that rests on material which arrived late or never arrived at all.</p>
<p>Meeting: {{.Meeting}} &middot; Publication deadline: {{.Deadline}} &middot; Agenda composed as of: {{.AsOf}} ({{.Compliance.DeadlineText}}) &middot; Default allowance: {{.Default}}</p>

<article><h2>Phase one budget</h2>
<p>Sites reporting: {{.PhaseOne.Reporting}} of {{.PhaseOne.Expected}} expected &middot; Total phase-one time: <strong>{{.PhaseOne.MinMinutes}} to {{.PhaseOne.MaxMinutes}} minutes</strong>. The total is a range because the note gives a range.</p>
<table><thead><tr><th>Site</th><th>Standing</th><th>Reporting</th><th>Allowance</th><th>Source of allowance</th></tr></thead><tbody>
{{range .PhaseOne.Sites}}<tr><td>{{.Name}}</td><td>{{if .New}}new site{{else}}existing site{{end}}</td><td>{{if .Reporting}}yes{{else}}no slot{{end}}</td><td>{{.Min}}-{{.Max}} min</td><td>{{if .Notified}}chairman notified{{else}}default range{{end}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Submission compliance</h2>
<table><thead><tr><th>Submission</th><th>Author</th><th>Kind</th><th>Subject</th><th>Published</th><th>Against deadline</th></tr></thead><tbody>
{{range .Compliance.OnTime}}<tr><td>{{.Title}}</td><td>{{.Author}}</td><td>{{.Kind}}</td><td>{{.Subject}}</td><td>{{.Published}}</td><td>on time</td></tr>{{end}}
{{range .Compliance.Late}}<tr><td>{{.Title}}</td><td>{{.Author}}</td><td>{{.Kind}}</td><td>{{.Subject}}</td><td>{{.Published}}</td><td>{{.DaysLate}} day(s) late</td></tr>{{end}}</tbody></table>
<p>Sites expected to report that filed no written status report: {{if .Compliance.NoStatusReport}}{{range $i, $n := .Compliance.NoStatusReport}}{{if $i}}, {{end}}{{$n}}{{end}}{{else}}none{{end}}.</p></article>

<article><h2>Phase two readiness</h2>
<table><thead><tr><th>Topic</th><th>Committee</th><th>State</th><th>Material</th></tr></thead><tbody>
{{range .PhaseTwo.Ready}}<tr><td>{{.Name}}</td><td>{{.Committee}}</td><td>{{.State}}</td><td>{{.Report}}{{if .ReportLate}} (late){{end}}</td></tr>{{end}}
{{range .PhaseTwo.ReportOutstand}}<tr><td>{{.Name}}</td><td>{{.Committee}}</td><td>{{.State}}</td><td>none</td></tr>{{end}}
{{range .PhaseTwo.NoCommittee}}<tr><td>{{.Name}}</td><td>none</td><td>{{.State}}</td><td>{{if .Paper}}{{.Paper}}{{if .PaperLate}} (late){{end}}{{else}}none{{end}}</td></tr>{{end}}</tbody></table>
<p>A topic with no committee is the case the note says should be covered by a position paper, so this table reports whether one exists.</p></article>

<article><h2>Phase three readiness</h2>
<table><thead><tr><th>New topic</th><th>State</th><th>Introductory position paper</th></tr></thead><tbody>
{{range .PhaseThree.Opened}}<tr><td>{{.Name}}</td><td>{{.State}}</td><td>{{.Paper}}{{if .PaperLate}} (late){{end}}</td></tr>{{end}}
{{range .PhaseThree.Unopened}}<tr><td>{{.Name}}</td><td>{{.State}}</td><td>none</td></tr>{{end}}</tbody></table></article>

<article><h2>Composed agenda</h2>
<table><thead><tr><th>#</th><th>Phase</th><th>Item</th><th>Allowance</th><th>Material</th></tr></thead><tbody>
{{range .Agenda}}<tr><td>{{.Order}}</td><td>{{.Phase}}</td><td>{{.Title}}</td><td>{{.AllowanceText}}</td><td>{{.NoteText}}</td></tr>{{end}}</tbody></table>
<p>Items run phase one, then phase two, then phase three, keeping the order each was supplied in. Only phase-one items carry a time allowance; the note gives no per-topic budget for the discussion phases.</p></article>

<p>RFC 116 updates <a href="https://www.rfc-editor.org/rfc/rfc99.txt">RFC 99</a>, which arranges the room window and reservations for the same Atlantic City meeting; that side is modelled separately in <code>cmd/meeting99</code> and is not duplicated here. This lab is about agenda composition, phase assignment and the paper deadline only.</p>
<p>Dates are parsed as plain UTC calendar days and both the deadline and the as-of date come from the input, so the same scenario always yields the same report. The sites, submissions, committees and dates below the phase structure are illustrative; only the three phases, the 5-to-10-minute allowance, the named topics and the 1 May 1971 deadline come from RFC 116. These are historical documents, not production protocol recommendations.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc116.txt">Official RFC 116</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
