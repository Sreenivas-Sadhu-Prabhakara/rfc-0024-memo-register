package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Paper struct {
	Title        string `json:"title"`
	Organization string `json:"organization"`
	Category     string `json:"category"`
	Presentation int    `json:"presentation_minutes"`
	Discussion   int    `json:"discussion_minutes"`
}
type Scenario struct {
	Days          int      `json:"days"`
	HoursPerDay   int      `json:"usable_hours_per_day"`
	Reserved      int      `json:"reserved_minutes"`
	Organizations []string `json:"organizations"`
	Papers        []Paper  `json:"papers"`
}
type Slot struct {
	Title        string `json:"title"`
	Organization string `json:"organization"`
	Category     string `json:"category"`
	Day          int    `json:"day"`
	Start        int    `json:"start_minute"`
	End          int    `json:"end_minute"`
	Presentation int    `json:"presentation_minutes"`
	Discussion   int    `json:"discussion_minutes"`
}
type Unplaced struct {
	Title        string `json:"title"`
	Organization string `json:"organization"`
	Category     string `json:"category"`
	Minutes      int    `json:"minutes"`
	Reason       string `json:"reason"`
}
type OrgPapers struct {
	Organization string `json:"organization"`
	Papers       int    `json:"papers"`
}
type Report struct {
	Days                int         `json:"days"`
	DayMinutes          int         `json:"day_minutes"`
	ReservedMinutes     int         `json:"reserved_minutes"`
	UsableMinutes       int         `json:"usable_minutes"`
	Schedule            []Slot      `json:"schedule"`
	PresentationMinutes int         `json:"presentation_minutes"`
	DiscussionMinutes   int         `json:"discussion_minutes"`
	ScheduledMinutes    int         `json:"scheduled_minutes"`
	RemainingMinutes    int         `json:"remaining_minutes"`
	OverflowMinutes     int         `json:"overflow_minutes"`
	Overflows           bool        `json:"overflows"`
	ReservedIntact      bool        `json:"reserved_block_intact"`
	SilentOrgs          []string    `json:"organizations_without_a_paper"`
	ByOrganization      []OrgPapers `json:"papers_by_organization"`
	CategoriesCovered   []string    `json:"categories_covered"`
	CategoriesMissing   []string    `json:"categories_missing"`
	Unplaced            []Unplaced  `json:"unplaced_papers"`
}

// The four content categories RFC 87 names for the working papers. No "other"
// category is accepted: an unrecognised category is a rejection, not a finding.
var categories = []string{"present or future facilities", "desired facility", "protocol proposal", "historic moments"}

const maxPaperMinutes = 1440

func listed(category string) bool {
	for _, c := range categories {
		if c == category {
			return true
		}
	}
	return false
}

func text(v []string) string {
	if len(v) == 0 {
		return "none"
	}
	return strings.Join(v, "; ")
}

func (r Report) SilentText() string  { return text(r.SilentOrgs) }
func (r Report) CoveredText() string { return text(r.CategoriesCovered) }
func (r Report) MissingText() string { return text(r.CategoriesMissing) }
func (r Report) ReservedText() string {
	if r.ReservedIntact {
		return "yes"
	}
	return "no"
}

func plan(s Scenario) (Report, error) {
	r := Report{Schedule: []Slot{}, SilentOrgs: []string{}, ByOrganization: []OrgPapers{}, CategoriesCovered: []string{}, CategoriesMissing: []string{}, Unplaced: []Unplaced{}}
	if len(s.Papers) < 1 || len(s.Papers) > 100 {
		return r, fmt.Errorf("expected 1..100 working papers")
	}
	if s.Days < 1 || s.Days > 14 {
		return r, fmt.Errorf("expected 1..14 meeting days")
	}
	if s.HoursPerDay < 1 || s.HoursPerDay > 24 {
		return r, fmt.Errorf("expected 1..24 usable hours per day")
	}
	dayMinutes := s.HoursPerDay * 60
	if s.Reserved < 0 || s.Reserved > dayMinutes {
		return r, fmt.Errorf("reserved open-discussion block must be 0..%d minutes and cannot be longer than a day", dayMinutes)
	}
	if len(s.Organizations) < 1 || len(s.Organizations) > 100 {
		return r, fmt.Errorf("expected 1..100 represented organizations")
	}
	counts := map[string]int{}
	for _, org := range s.Organizations {
		if org == "" || strings.TrimSpace(org) != org || len(org) > 100 {
			return r, fmt.Errorf("represented organization names must be non-blank, trimmed and at most 100 bytes")
		}
		if _, duplicate := counts[org]; duplicate {
			return r, fmt.Errorf("organization %q is represented twice", org)
		}
		counts[org] = 0
	}
	covered := map[string]bool{}
	for _, p := range s.Papers {
		if p.Title == "" || strings.TrimSpace(p.Title) != p.Title || len(p.Title) > 200 {
			return r, fmt.Errorf("working paper titles must be non-blank, trimmed and at most 200 bytes")
		}
		if p.Organization == "" || strings.TrimSpace(p.Organization) != p.Organization {
			return r, fmt.Errorf("working paper %q has a blank or untrimmed organization", p.Title)
		}
		if _, represented := counts[p.Organization]; !represented {
			return r, fmt.Errorf("working paper %q comes from %q, which is not in the represented-organizations list", p.Title, p.Organization)
		}
		if !listed(p.Category) {
			return r, fmt.Errorf("working paper %q has category %q, which is not one of the four RFC 87 content categories", p.Title, p.Category)
		}
		if p.Presentation < 1 || p.Presentation > maxPaperMinutes {
			return r, fmt.Errorf("working paper %q needs a presentation of 1..%d minutes", p.Title, maxPaperMinutes)
		}
		if p.Discussion < 0 || p.Discussion > maxPaperMinutes {
			return r, fmt.Errorf("working paper %q needs a discussion of 0..%d minutes", p.Title, maxPaperMinutes)
		}
		counts[p.Organization]++
		covered[p.Category] = true
	}

	usable := func(day int) int {
		if day == s.Days {
			return dayMinutes - s.Reserved
		}
		return dayMinutes
	}
	longestDay := usable(1)
	if s.Days > 1 {
		longestDay = dayMinutes
	}
	r.Days, r.DayMinutes, r.ReservedMinutes = s.Days, dayMinutes, s.Reserved
	r.UsableMinutes = s.Days*dayMinutes - s.Reserved

	// Papers are packed in submission order; the cursor only moves forward, and a
	// paper that fits nowhere leaves it untouched so later papers still fill the day.
	day, offset := 1, 0
	for _, p := range s.Papers {
		minutes := p.Presentation + p.Discussion
		r.PresentationMinutes += p.Presentation
		r.DiscussionMinutes += p.Discussion
		placed := false
		for d, start := day, offset; d <= s.Days; d, start = d+1, 0 {
			if start+minutes <= usable(d) {
				r.Schedule = append(r.Schedule, Slot{p.Title, p.Organization, p.Category, d, start, start + minutes, p.Presentation, p.Discussion})
				day, offset = d, start+minutes
				r.ScheduledMinutes += minutes
				placed = true
				break
			}
		}
		if !placed {
			reason := "no time remains in the meeting"
			if minutes > longestDay {
				reason = fmt.Sprintf("needs %d minutes, longer than the %d usable minutes of any single day, and must not be split across days", minutes, longestDay)
			}
			r.OverflowMinutes += minutes
			r.Unplaced = append(r.Unplaced, Unplaced{p.Title, p.Organization, p.Category, minutes, reason})
		}
	}
	r.RemainingMinutes = r.UsableMinutes - r.ScheduledMinutes
	r.Overflows = r.OverflowMinutes > 0

	r.ReservedIntact = true
	for _, slot := range r.Schedule {
		if slot.Day == s.Days && slot.End > dayMinutes-s.Reserved {
			r.ReservedIntact = false
		}
	}
	for _, org := range s.Organizations {
		r.ByOrganization = append(r.ByOrganization, OrgPapers{org, counts[org]})
		if counts[org] == 0 {
			r.SilentOrgs = append(r.SilentOrgs, org)
		}
	}
	for _, c := range categories {
		if covered[c] {
			r.CategoriesCovered = append(r.CategoriesCovered, c)
		} else {
			r.CategoriesMissing = append(r.CategoriesMissing, c)
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 87 · Agenda feasibility for the April network graphics meeting</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}</style>
<h1>RFC 87 · Agenda feasibility for the April network graphics meeting</h1>
<p>RFC 87 is a one-page note from A. Vezza of Project MAC, dated 12 January 1971, asking the Network Working Group to spend part of its February meeting in Urbana settling the shape of a network graphics meeting planned for April. It is not a protocol document; it is a meeting plan, and the plan is specific enough to check with arithmetic.</p>
<p>Project MAC's plan, in plain language. The meeting is expected to run <em>two FULL days</em>. Every organization represented is expected to present at least one working paper, each consisting of a set of written working notes plus an oral presentation; how an organization divides that labour is its own business. The bulk of the two days is prepared oral presentations with discussion after each one. About three hours at the end of the second day are held back for open discussion: critiquing the meeting, planning the next one, and bidding for special assignments. Four kinds of paper are invited: a description of graphical facilities that are or will be on the network; a facility one would like to see the network support; a proposal on network graphic protocol, including proposals meant only to smoke out issues; and a sharing of network graphics "Historic Moments" — what went wrong, how it was solved or lived with, and what is still unanswered.</p>
<p>This lab turns that plan into a feasibility check. It takes the day structure and the submitted working papers, packs the papers into the days in submission order, and reports whether the plan survives contact with the submissions: whether the reserved block at the end of the final day is still intact, how much time is left or missing, and — the finding RFC 87 cares about most — which represented organizations submitted no paper at all.</p>
<p>Day structure: {{.Days}} day(s) of {{.DayMinutes}} usable minutes each, less a {{.ReservedMinutes}}-minute open-discussion block reserved at the end of the final day, leaving {{.UsableMinutes}} usable minutes for papers.</p>
<h2>Running schedule</h2>
<table><thead><tr><th>Day</th><th>Start</th><th>End</th><th>Working paper</th><th>Organization</th><th>Category</th><th>Presentation / discussion</th></tr></thead><tbody>
{{range .Schedule}}<tr><td>{{.Day}}</td><td>{{.Start}}</td><td>{{.End}}</td><td>{{.Title}}</td><td>{{.Organization}}</td><td>{{.Category}}</td><td>{{.Presentation}} / {{.Discussion}}</td></tr>{{end}}</tbody></table>
<p>Start and end are minute offsets inside their own day, counted from the start of that day's usable time.</p>
<h2>Findings</h2>
<p>Presentation time: {{.PresentationMinutes}} minutes · Discussion time: {{.DiscussionMinutes}} minutes · Scheduled: {{.ScheduledMinutes}} minutes · Usable time remaining: {{.RemainingMinutes}} minutes · Overflow: {{.OverflowMinutes}} minutes</p>
<p>Reserved open-discussion block preserved intact: {{.ReservedText}}{{if .Overflows}} · The agenda is over by {{.OverflowMinutes}} minutes of unplaced papers{{end}}</p>
<p><strong>Organizations that submitted no working paper: {{.SilentText}}.</strong> RFC 87 expects every represented organization to present one or more working papers, so a silent organization is the headline finding, not a rounding error.</p>
<p>Content categories covered: {{.CoveredText}} · Categories missing: {{.MissingText}}</p>
<table><thead><tr><th>Organization</th><th>Working papers</th></tr></thead><tbody>
{{range .ByOrganization}}<tr><td>{{.Organization}}</td><td>{{.Papers}}</td></tr>{{end}}</tbody></table>
{{if .Unplaced}}<h2>Papers that did not fit</h2>
<table><thead><tr><th>Working paper</th><th>Organization</th><th>Category</th><th>Minutes</th><th>Reason</th></tr></thead><tbody>
{{range .Unplaced}}<tr><td>{{.Title}}</td><td>{{.Organization}}</td><td>{{.Category}}</td><td>{{.Minutes}}</td><td>{{.Reason}}</td></tr>{{end}}</tbody></table>{{end}}
<p>Accounting identity: presentation + discussion = scheduled + overflow. Remaining minutes count usable time that no paper occupies, including the unused tail of a day that the next paper was too long to enter; a meeting can therefore show both remaining minutes and overflow at once.</p>
<p>RFC 87 says "two FULL days" and "about three hours", which are not numbers a program can use. The concrete day length and reserved block come from the input and are documented choices, not quantities the memo states. Papers are packed in submission order, never reordered; optimal packing is deliberately not attempted, so a different submission order can change the outcome. A paper too long for any single day is reported as unplaced rather than split across a day boundary. This is an educational administrative model of a 1971 meeting plan, not historical compliance and not a wire protocol.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc87.txt">Official RFC 87</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
