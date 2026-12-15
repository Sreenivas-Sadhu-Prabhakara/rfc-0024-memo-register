package main

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

const day = "2006-01-02"

type Anchor struct {
	Name  string `json:"name"`
	Host  string `json:"host"`
	Start string `json:"start"`
	End   string `json:"end"`
}
type Site struct {
	Name       string `json:"name"`
	LastHosted string `json:"last_hosted,omitempty"`
}
type Meeting struct {
	Name  string `json:"name"`
	Host  string `json:"host"`
	Start string `json:"start"`
	End   string `json:"end"`
}
type Policy struct {
	AsOf           string   `json:"as_of"`
	IntervalMonths int      `json:"interval_months"`
	ToleranceDays  int      `json:"tolerance_days"`
	RSVPLeadDays   int      `json:"rsvp_lead_days"`
	ProjectCount   int      `json:"project_count"`
	Anchors        []Anchor `json:"conference_anchors"`
	Sites          []Site   `json:"candidate_sites"`
}
type Scenario struct {
	Policy   Policy    `json:"policy"`
	Meetings []Meeting `json:"meetings"`
}
type Row struct {
	Sequence     int      `json:"sequence"`
	Name         string   `json:"name"`
	Start        string   `json:"start"`
	End          string   `json:"end"`
	Projected    bool     `json:"projected"`
	Anchored     bool     `json:"anchored"`
	Anchor       string   `json:"anchor,omitempty"`
	NaiveStart   string   `json:"naive_start,omitempty"`
	DriftDays    int      `json:"drift_days"`
	Host         string   `json:"host"`
	HostProposed bool     `json:"host_proposed"`
	RSVPBy       string   `json:"rsvp_by"`
	GapDays      *int     `json:"gap_days,omitempty"`
	Deviation    *int     `json:"cadence_deviation_days,omitempty"`
	Flags        []string `json:"flags"`
}
type Report struct {
	AsOf           string `json:"as_of"`
	IntervalMonths int    `json:"interval_months"`
	ToleranceDays  int    `json:"tolerance_days"`
	RSVPLeadDays   int    `json:"rsvp_lead_days"`
	Scheduled      int    `json:"scheduled_meetings"`
	Projected      int    `json:"projected_meetings"`
	Flagged        int    `json:"flagged_meetings"`
	Rows           []Row  `json:"meetings"`
}

// record is a candidate site's hosting history; ever distinguishes a site that
// has never hosted from one that hosted on the zero date.
type record struct {
	name string
	at   time.Time
	ever bool
}
type slot struct {
	Anchor
	start, end time.Time
	used       bool
}

func (r Row) Kind() string {
	switch {
	case r.Projected && r.Anchored:
		return "projected, anchored"
	case r.Projected:
		return "projected, free"
	}
	return "scheduled"
}
func (r Row) HostText() string {
	if r.HostProposed {
		return r.Host + " (proposed)"
	}
	return r.Host
}
func (r Row) DriftText() string {
	if !r.Projected {
		return "n/a"
	}
	return fmt.Sprintf("%s %+d", r.NaiveStart, r.DriftDays)
}
func (r Row) GapText() string {
	if r.GapDays == nil {
		return "n/a"
	}
	return fmt.Sprintf("%d (%+d)", *r.GapDays, *r.Deviation)
}
func (r Row) FlagText() string {
	if len(r.Flags) == 0 {
		return "none"
	}
	return strings.Join(r.Flags, "; ")
}

func label(v string) bool { return v != "" && strings.TrimSpace(v) == v && len(v) <= 100 }

// date parses a plain UTC calendar date; the round trip rejects sloppy forms
// such as 1971-2-17 that time.Parse would otherwise accept.
func date(v string) (time.Time, error) {
	t, e := time.Parse(day, v)
	if e != nil || t.Format(day) != v {
		return time.Time{}, fmt.Errorf("date %q is not a valid YYYY-MM-DD value", v)
	}
	return t, nil
}
func days(a, b time.Time) int       { return int(a.Sub(b) / (24 * time.Hour)) }
func sameMonth(a, b time.Time) bool { return a.Year() == b.Year() && a.Month() == b.Month() }
func earlier(a, b record) bool {
	if a.ever != b.ever {
		return !a.ever
	}
	return a.at.Before(b.at)
}

func plan(s Scenario) (Report, error) {
	p := s.Policy
	switch {
	case len(s.Meetings) < 1:
		return Report{}, fmt.Errorf("supply at least one scheduled meeting")
	case len(s.Meetings) > 50:
		return Report{}, fmt.Errorf("at most 50 scheduled meetings")
	case p.IntervalMonths < 1 || p.IntervalMonths > 60:
		return Report{}, fmt.Errorf("target interval must be 1..60 months")
	case p.ProjectCount < 1 || p.ProjectCount > 20:
		return Report{}, fmt.Errorf("projection count must be 1..20 meetings")
	case p.RSVPLeadDays < 0 || p.RSVPLeadDays > 3650:
		return Report{}, fmt.Errorf("RSVP lead must be 0..3650 days")
	case p.ToleranceDays < 0 || p.ToleranceDays > 366:
		return Report{}, fmt.Errorf("cadence tolerance must be 0..366 days")
	case len(p.Sites) < 1 || len(p.Sites) > 50:
		return Report{}, fmt.Errorf("supply 1..50 candidate host sites")
	case len(p.Anchors) > 50:
		return Report{}, fmt.Errorf("at most 50 conference anchors")
	}
	asOf, e := date(p.AsOf)
	if e != nil {
		return Report{}, e
	}
	sites := make([]record, len(p.Sites))
	seen := map[string]bool{}
	for i, v := range p.Sites {
		if !label(v.Name) || seen[v.Name] {
			return Report{}, fmt.Errorf("candidate site names must be unique, trimmed and 1..100 bytes")
		}
		seen[v.Name] = true
		sites[i] = record{name: v.Name}
		if v.LastHosted != "" {
			t, err := date(v.LastHosted)
			if err != nil {
				return Report{}, err
			}
			sites[i].at, sites[i].ever = t, true
		}
	}
	anchors := make([]slot, len(p.Anchors))
	for i, v := range p.Anchors {
		if !label(v.Name) || !label(v.Host) {
			return Report{}, fmt.Errorf("conference anchors need a trimmed 1..100 byte name and host")
		}
		start, err := date(v.Start)
		if err != nil {
			return Report{}, err
		}
		end, err := date(v.End)
		if err != nil {
			return Report{}, err
		}
		if end.Before(start) {
			return Report{}, fmt.Errorf("conference anchor %q ends before it starts", v.Name)
		}
		anchors[i] = slot{Anchor: v, start: start, end: end}
	}
	r := Report{AsOf: p.AsOf, IntervalMonths: p.IntervalMonths, ToleranceDays: p.ToleranceDays,
		RSVPLeadDays: p.RSVPLeadDays, Scheduled: len(s.Meetings), Projected: p.ProjectCount, Rows: []Row{}}
	var prev time.Time
	finish := func(row Row, start time.Time) Row {
		row.Sequence, row.Start, row.Flags = len(r.Rows)+1, start.Format(day), []string{}
		rsvp := start.AddDate(0, 0, -p.RSVPLeadDays)
		row.RSVPBy = rsvp.Format(day)
		if rsvp.Before(asOf) {
			row.Flags = append(row.Flags, "RSVP deadline passed")
		}
		if len(r.Rows) > 0 {
			gap, dev := days(start, prev), days(start, prev.AddDate(0, p.IntervalMonths, 0))
			row.GapDays, row.Deviation = &gap, &dev
			if dev > p.ToleranceDays || -dev > p.ToleranceDays {
				row.Flags = append(row.Flags, fmt.Sprintf("gap of %d days is %+d days off the %d-month cadence", gap, dev, p.IntervalMonths))
			}
		}
		if len(row.Flags) > 0 {
			r.Flagged++
		}
		return row
	}
	span := 0
	for i, m := range s.Meetings {
		if !label(m.Name) || !label(m.Host) {
			return Report{}, fmt.Errorf("meetings need a trimmed 1..100 byte name and host")
		}
		start, err := date(m.Start)
		if err != nil {
			return Report{}, err
		}
		end, err := date(m.End)
		if err != nil {
			return Report{}, err
		}
		if end.Before(start) {
			return Report{}, fmt.Errorf("meeting %q ends before it starts", m.Name)
		}
		if i > 0 && start.Before(prev) {
			return Report{}, fmt.Errorf("meetings must be supplied in chronological order")
		}
		r.Rows = append(r.Rows, finish(Row{Name: m.Name, Host: m.Host, End: end.Format(day)}, start))
		for j := range sites {
			if sites[j].name == m.Host && (!sites[j].ever || sites[j].at.Before(start)) {
				sites[j].at, sites[j].ever = start, true
			}
		}
		prev, span = start, days(end, start)
	}
	for k := 0; k < p.ProjectCount; k++ {
		naive := prev.AddDate(0, p.IntervalMonths, 0)
		row := Row{Projected: true, NaiveStart: naive.Format(day)}
		start, end := naive, naive.AddDate(0, 0, span)
		for j := range anchors {
			if !anchors[j].used && sameMonth(anchors[j].start, naive) && !anchors[j].start.Before(prev) {
				anchors[j].used = true
				start, end = anchors[j].start, anchors[j].end
				row.Anchored, row.Anchor = true, anchors[j].Name
				row.Name, row.Host = anchors[j].Name, anchors[j].Host
				break
			}
		}
		row.DriftDays, row.End = days(start, naive), end.Format(day)
		if !row.Anchored {
			row.Name = fmt.Sprintf("Projected meeting %d", len(r.Rows)+1)
			pick := 0
			for j := 1; j < len(sites); j++ {
				if earlier(sites[j], sites[pick]) {
					pick = j
				}
			}
			row.Host, row.HostProposed = sites[pick].name, true
			sites[pick].at, sites[pick].ever = start, true
		}
		r.Rows = append(r.Rows, finish(row, start))
		prev = start
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 85 &middot; Meeting cadence planner</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 85 &middot; Meeting cadence planner</h1>
<p>On 28 December 1970 Steve Crocker wrote down what the Network Working Group had agreed at its Houston meeting that November: general meetings would be held <em>approximately every three months</em>; the Spring and Fall ones would be synchronized to the Joint Computer Conferences; and the rest would be moved around, to spread the burden of hosting and to expose the group to the various sites. The next meeting was fixed for 17, 18 and 19 February at the Illini Union, University of Illinois, with prospective attendees asked to contact the secretary by the end of January and to arrive sometime on the seventeenth.</p>
<p>Three sentences of policy, and every one of them is a scheduling rule. This planner treats them as such. It projects the next meetings forward at the target interval, snaps the Spring and Fall slots onto the conference dates supplied as input instead of the naive interval date, reports how many days that snap moved the meeting, derives each RSVP deadline from the start date and the lead requirement, checks each gap against the target interval, and proposes a host for every unanchored meeting by picking the candidate site that has hosted least recently &mdash; which is what &ldquo;spread the burden of hosting&rdquo; means once you have to write it down.</p>
<p>Policy as of <strong>{{.AsOf}}</strong>: target interval {{.IntervalMonths}} months, tolerance &plusmn;{{.ToleranceDays}} days, RSVP lead {{.RSVPLeadDays}} days. {{.Scheduled}} scheduled meeting(s), {{.Projected}} projected, {{.Flagged}} carrying at least one flag.</p>
<table><thead><tr><th>#</th><th>Meeting</th><th>Start</th><th>End</th><th>Kind</th><th>Host</th><th>RSVP by</th><th>Naive date &amp; drift</th><th>Gap days (deviation)</th><th>Flags</th></tr></thead><tbody>
{{range .Rows}}<tr><td>{{.Sequence}}</td><td>{{.Name}}</td><td>{{.Start}}</td><td>{{.End}}</td><td>{{.Kind}}</td><td>{{.HostText}}</td><td>{{.RSVPBy}}</td><td>{{.DriftText}}</td><td>{{.GapText}}</td><td>{{.FlagText}}</td></tr>
{{end}}</tbody></table>
<p>How to read it. <em>Kind</em> says whether a row was supplied as already scheduled, or projected by this tool, and whether the projection landed on a supplied conference anchor or was left free. <em>Naive date &amp; drift</em> shows, for projected rows, the date the plain interval arithmetic produced and how many days the anchor moved it. <em>Gap days</em> is the distance from the previous meeting's start, with the signed deviation from the target interval in brackets. A flag is a finding, never an error: the plan is still returned, with the problem named.</p>
<p>Cadence runs from the date a meeting actually starts, so an anchored meeting's drift carries into the next interval rather than being corrected away. &ldquo;Approximately every three months&rdquo; is not a number, so the tolerance is an input and is stated above; the tool does not pick one for you. The conference anchor dates and the hosting record are input too &mdash; the tool knows nothing about any conference and treats the supplied hosting dates as illustrative, not as a historical record. The &ldquo;as of&rdquo; date is also an input and the system clock is never read, so the same input always produces this same report.</p>
<p>RFC 85 is an administrative announcement, not a wire protocol; this is an educational model of its scheduling policy, not a claim about how the Network Working Group actually ran. Month arithmetic uses Go's calendar normalization, so an interval from the 31st into a shorter month lands in the following month.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc85.txt">Official RFC 85</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
