package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func base() Scenario {
	return Scenario{
		Policy: Policy{AsOf: "1971-01-15", IntervalMonths: 3, ToleranceDays: 7, RSVPLeadDays: 17, ProjectCount: 1,
			Sites: []Site{{Name: "University of California, Los Angeles", LastHosted: "1970-03-16"}}},
		Meetings: []Meeting{{Name: "Illini Union general meeting", Host: "University of Illinois", Start: "1971-02-17", End: "1971-02-19"}},
	}
}
func rows(t *testing.T, s Scenario) []Row {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Rows
}

func TestProjectionAcrossYearBoundary(t *testing.T) {
	s := base()
	s.Meetings[0].Start, s.Meetings[0].End = "1971-11-16", "1971-11-18"
	s.Policy.ProjectCount = 2
	got := rows(t, s)
	if got[1].Start != "1972-02-16" || got[1].End != "1972-02-18" || got[1].NaiveStart != "1972-02-16" || got[1].DriftDays != 0 {
		t.Fatal("three months past November must land in February of the next year", got[1])
	}
	if *got[1].GapDays != 92 || *got[1].Deviation != 0 || len(got[1].Flags) != 0 {
		t.Fatal("year-boundary gap", got[1])
	}
	if got[2].Start != "1972-05-16" {
		t.Fatal("second projection", got[2])
	}
}
func TestAnchorSnapAndDrift(t *testing.T) {
	s := base()
	s.Policy.Anchors = []Anchor{{Name: "SJCC 1971", Host: "Atlantic City", Start: "1971-05-18", End: "1971-05-20"}}
	got := rows(t, s)[1]
	if got.NaiveStart != "1971-05-17" || got.Start != "1971-05-18" || got.End != "1971-05-20" || got.DriftDays != 1 {
		t.Fatal("Spring slot must snap forward one day to the conference", got)
	}
	if !got.Anchored || got.Anchor != "SJCC 1971" || got.Host != "Atlantic City" || got.HostProposed {
		t.Fatal("anchored meetings take the conference host", got)
	}
	s.Policy.Anchors[0].Start, s.Policy.Anchors[0].End = "1971-05-13", "1971-05-15"
	got = rows(t, s)[1]
	if got.Start != "1971-05-13" || got.DriftDays != -4 || *got.Deviation != -4 {
		t.Fatal("backward snap must report negative drift", got)
	}
	s.Policy.Anchors[0].Start, s.Policy.Anchors[0].End = "1971-06-18", "1971-06-20"
	got = rows(t, s)[1]
	if got.Anchored || got.Start != "1971-05-17" || got.DriftDays != 0 {
		t.Fatal("an anchor in another month must not capture the slot", got)
	}
}
func TestRSVPDeadlineAndPassedFlag(t *testing.T) {
	got := rows(t, base())[0]
	if got.RSVPBy != "1971-01-31" {
		t.Fatal("17 days before 17 February 1971 is 31 January", got)
	}
	if len(got.Flags) != 0 {
		t.Fatal("a deadline later than the as-of date is not passed", got)
	}
	s := base()
	s.Policy.AsOf = "1971-01-31"
	if len(rows(t, s)[0].Flags) != 0 {
		t.Fatal("the deadline day itself has not passed")
	}
	s.Policy.AsOf = "1971-02-01"
	got = rows(t, s)[0]
	if len(got.Flags) != 1 || got.Flags[0] != "RSVP deadline passed" {
		t.Fatal("a deadline before the as-of date must be flagged", got)
	}
	report, e := plan(s)
	if e != nil || report.Flagged != 1 {
		t.Fatal("flag count", report.Flagged, e)
	}
	s.Policy.RSVPLeadDays = 0
	if rows(t, s)[0].RSVPBy != "1971-02-17" {
		t.Fatal("a zero lead puts the deadline on the start date")
	}
}
func TestCadenceGapFlag(t *testing.T) {
	s := base()
	s.Meetings = append(s.Meetings, Meeting{Name: "On cadence", Host: "Stanford Research Institute", Start: "1971-05-20", End: "1971-05-22"})
	got := rows(t, s)[1]
	if *got.GapDays != 92 || *got.Deviation != 3 || len(got.Flags) != 0 {
		t.Fatal("a three-day deviation is inside the seven-day tolerance", got)
	}
	s.Meetings[1].Start, s.Meetings[1].End = "1971-07-01", "1971-07-03"
	got = rows(t, s)[1]
	if *got.GapDays != 134 || *got.Deviation != 45 {
		t.Fatal("off-cadence arithmetic", got)
	}
	if len(got.Flags) != 1 || got.Flags[0] != "gap of 134 days is +45 days off the 3-month cadence" {
		t.Fatal("an off-cadence gap must be flagged", got.Flags)
	}
	if rows(t, s)[0].GapDays != nil || rows(t, s)[0].Deviation != nil || rows(t, s)[0].GapText() != "n/a" {
		t.Fatal("the first meeting has no previous meeting")
	}
	s.Policy.ToleranceDays = 45
	if len(rows(t, s)[1].Flags) != 0 {
		t.Fatal("a deviation equal to the tolerance is inside it")
	}
}
func TestLeastRecentHostChosen(t *testing.T) {
	s := base()
	s.Policy.ProjectCount, s.Policy.Sites = 3, []Site{
		{Name: "University of California, Los Angeles", LastHosted: "1970-03-16"},
		{Name: "University of Utah", LastHosted: "1969-06-10"},
		{Name: "Bolt Beranek and Newman", LastHosted: "1969-12-08"},
	}
	got := rows(t, s)
	for i, want := range []string{"University of Utah", "Bolt Beranek and Newman", "University of California, Los Angeles"} {
		if got[i+1].Host != want || !got[i+1].HostProposed {
			t.Fatal("hosting burden must rotate oldest first", i, got[i+1])
		}
	}
	if got[1].HostText() != "University of Utah (proposed)" {
		t.Fatal(got[1].HostText())
	}
	s.Policy.Sites = append(s.Policy.Sites, Site{Name: "Massachusetts Institute of Technology"})
	if rows(t, s)[1].Host != "Massachusetts Institute of Technology" {
		t.Fatal("a site that has never hosted comes first")
	}
	s.Policy.Sites = append(s.Policy.Sites, Site{Name: "University of Illinois"})
	if rows(t, s)[1].Host != "Massachusetts Institute of Technology" {
		t.Fatal("the scheduled Illini meeting must count as recent hosting")
	}
	s.Policy.Sites[4].LastHosted = "1960-01-01"
	if rows(t, s)[1].Host != "Massachusetts Institute of Technology" {
		t.Fatal("a scheduled meeting must override an older supplied record")
	}
}
func TestLeapDay(t *testing.T) {
	s := base()
	s.Meetings[0].Start, s.Meetings[0].End = "2023-11-29", "2023-12-01"
	s.Policy.AsOf = "2023-11-01"
	got := rows(t, s)[1]
	if got.Start != "2024-02-29" || got.End != "2024-03-02" || got.RSVPBy != "2024-02-12" || *got.GapDays != 92 {
		t.Fatal("the projection must land on 29 February 2024", got)
	}
	s.Meetings[0].Start, s.Meetings[0].End = "2024-02-29", "2024-03-02"
	s.Policy.IntervalMonths = 12
	s.Policy.ToleranceDays = 366
	got = rows(t, s)[1]
	if got.Start != "2025-03-01" || *got.GapDays != 366 {
		t.Fatal("a leap day projected into a common year normalizes to 1 March", got)
	}
	s.Policy.IntervalMonths = 3
	if rows(t, s)[1].Start != "2024-05-29" {
		t.Fatal("three months past the leap day is 29 May")
	}
}
func TestRejections(t *testing.T) {
	for name, change := range map[string]func(*Scenario){
		"no meetings":         func(s *Scenario) { s.Meetings = nil },
		"too many meetings":   func(s *Scenario) { s.Meetings = make([]Meeting, 51) },
		"no projection":       func(s *Scenario) { s.Policy.ProjectCount = 0 },
		"absurd projection":   func(s *Scenario) { s.Policy.ProjectCount = 21 },
		"zero interval":       func(s *Scenario) { s.Policy.IntervalMonths = 0 },
		"negative interval":   func(s *Scenario) { s.Policy.IntervalMonths = -3 },
		"absurd interval":     func(s *Scenario) { s.Policy.IntervalMonths = 61 },
		"negative rsvp lead":  func(s *Scenario) { s.Policy.RSVPLeadDays = -1 },
		"absurd rsvp lead":    func(s *Scenario) { s.Policy.RSVPLeadDays = 3651 },
		"negative tolerance":  func(s *Scenario) { s.Policy.ToleranceDays = -1 },
		"absurd tolerance":    func(s *Scenario) { s.Policy.ToleranceDays = 367 },
		"no host sites":       func(s *Scenario) { s.Policy.Sites = nil },
		"too many host sites": func(s *Scenario) { s.Policy.Sites = make([]Site, 51) },
		"blank site":          func(s *Scenario) { s.Policy.Sites[0].Name = "" },
		"untrimmed site":      func(s *Scenario) { s.Policy.Sites[0].Name = " MIT" },
		"duplicate site":      func(s *Scenario) { s.Policy.Sites = append(s.Policy.Sites, s.Policy.Sites[0]) },
		"unparseable record":  func(s *Scenario) { s.Policy.Sites[0].LastHosted = "1970-13-01" },
		"sloppy record":       func(s *Scenario) { s.Policy.Sites[0].LastHosted = "1970-3-1" },
		"unparseable as-of":   func(s *Scenario) { s.Policy.AsOf = "15 January 1971" },
		"blank as-of":         func(s *Scenario) { s.Policy.AsOf = "" },
		"too many anchors":    func(s *Scenario) { s.Policy.Anchors = make([]Anchor, 51) },
		"blank anchor":        func(s *Scenario) { s.Policy.Anchors = []Anchor{{Host: "x", Start: "1971-05-18", End: "1971-05-20"}} },
		"hostless anchor":     func(s *Scenario) { s.Policy.Anchors = []Anchor{{Name: "x", Start: "1971-05-18", End: "1971-05-20"}} },
		"backwards anchor": func(s *Scenario) {
			s.Policy.Anchors = []Anchor{{Name: "x", Host: "y", Start: "1971-05-20", End: "1971-05-18"}}
		},
		"unparseable anchor": func(s *Scenario) {
			s.Policy.Anchors = []Anchor{{Name: "x", Host: "y", Start: "1971-05-32", End: "1971-05-20"}}
		},
		"blank meeting":     func(s *Scenario) { s.Meetings[0].Name = "" },
		"hostless meeting":  func(s *Scenario) { s.Meetings[0].Host = "" },
		"backwards meeting": func(s *Scenario) { s.Meetings[0].End = "1971-02-16" },
		"unparseable start": func(s *Scenario) { s.Meetings[0].Start = "1971-02-30" },
		"unparseable end":   func(s *Scenario) { s.Meetings[0].End = "yesterday" },
		"out of order": func(s *Scenario) {
			s.Meetings = append(s.Meetings, Meeting{Name: "earlier", Host: "h", Start: "1970-11-17", End: "1970-11-19"})
		},
	} {
		s := base()
		change(&s)
		if r, e := plan(s); e == nil {
			t.Fatal("accepted invalid policy:", name, r)
		}
	}
	if _, e := plan(base()); e != nil {
		t.Fatal("rejected the valid base scenario", e)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("meetings.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if len(r.Rows) != 7 || r.Flagged != 1 || r.AsOf != "1971-01-15" {
		t.Fatal("sample shape", r.Rows, r.Flagged)
	}
	for i, w := range []struct {
		start, end, host, rsvp string
		anchored               bool
		gap, drift             int
	}{
		{"1970-11-17", "1970-11-19", "Fall Joint Computer Conference, Houston", "1970-10-31", false, 0, 0},
		{"1971-02-17", "1971-02-19", "University of Illinois", "1971-01-31", false, 92, 0},
		{"1971-05-18", "1971-05-20", "Atlantic City", "1971-05-01", true, 90, 1},
		{"1971-08-18", "1971-08-20", "Massachusetts Institute of Technology", "1971-08-01", false, 92, 0},
		{"1971-11-16", "1971-11-18", "Las Vegas", "1971-10-30", true, 90, -2},
		{"1972-02-16", "1972-02-18", "University of Utah", "1972-01-30", false, 92, 0},
		{"1972-05-16", "1972-05-18", "Atlantic City", "1972-04-29", true, 90, 0},
	} {
		v := r.Rows[i]
		if v.Sequence != i+1 || v.Start != w.start || v.End != w.end || v.Host != w.host || v.RSVPBy != w.rsvp || v.Anchored != w.anchored || v.DriftDays != w.drift {
			t.Fatal("sample row", i, v)
		}
		if i > 0 && (v.GapDays == nil || *v.GapDays != w.gap) {
			t.Fatal("sample gap", i, v)
		}
	}
	if r.Rows[0].FlagText() != "RSVP deadline passed" || r.Rows[1].FlagText() != "none" || r.Rows[2].Kind() != "projected, anchored" || r.Rows[3].Kind() != "projected, free" || r.Rows[0].Kind() != "scheduled" {
		t.Fatal("report text helpers")
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "Massachusetts Institute of Technology (proposed)") || !strings.Contains(out.String(), "1971-11-18 -2") {
		t.Fatal("HTML rendering", e)
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537),
		strings.Replace(string(data), `"interval_months": 3`, `"interval_months": "three"`, 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := base()
	s.Meetings[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected argument accepted")
	}
}
