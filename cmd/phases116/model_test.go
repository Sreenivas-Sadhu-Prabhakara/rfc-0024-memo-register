package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// No test reads the system clock; every date below is literal input.
func minutes(v int) *int { return &v }

func base() Scenario {
	return Scenario{
		Meeting:    "May 1971 NWG meeting, Atlantic City",
		Deadline:   "1971-05-01",
		AsOf:       "1971-04-26",
		MinMinutes: 5,
		MaxMinutes: 10,
		Sites:      []Site{{Name: "UCLA"}},
	}
}

func composed(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPhaseOneBudgetRangeAndNotifiedOverride(t *testing.T) {
	s := base()
	s.Sites = []Site{
		{Name: "UCLA"},
		{Name: "SRI"},
		{Name: "Harvard", Notified: minutes(20)},
		{Name: "Stanford AI Laboratory", New: true},
		{Name: "Carnegie Mellon University", New: true, NotReporting: true},
	}
	one := composed(t, s).PhaseOne
	if one.Expected != 5 || one.Reporting != 4 {
		t.Fatal("site counts", one.Expected, one.Reporting)
	}
	// 5+5+20+5 at the minimum, 10+10+20+10 at the maximum; the absent site takes no time.
	if one.MinMinutes != 35 || one.MaxMinutes != 50 {
		t.Fatal("budget range", one.MinMinutes, one.MaxMinutes)
	}
	harvard := one.Sites[2]
	if !harvard.Notified || harvard.Min != 20 || harvard.Max != 20 {
		t.Fatal("notified override not honoured", harvard)
	}
	if one.Sites[0].Notified || one.Sites[0].Min != 5 || one.Sites[0].Max != 10 {
		t.Fatal("default allowance", one.Sites[0])
	}
	if one.Sites[4].Reporting {
		t.Fatal("absent site given a slot", one.Sites[4])
	}
}

func TestDeadlineBoundaryFallsOnTime(t *testing.T) {
	s := base()
	s.Sites = []Site{{Name: "SRI"}, {Name: "University of Utah"}}
	s.Submissions = []Submission{
		{Title: "SRI status", Author: "W. Duvall", Kind: kindReport, Subject: "SRI", Published: "1971-05-01"},
		{Title: "Utah status", Author: "S. Carr", Kind: kindReport, Subject: "University of Utah", Published: "1971-05-02"},
	}
	c := composed(t, s).Compliance
	// Published exactly on 1 May 1971 is on time; one day later is late.
	if len(c.OnTime) != 1 || c.OnTime[0].Title != "SRI status" || !c.OnTime[0].OnTime || c.OnTime[0].DaysLate != 0 {
		t.Fatal("deadline day not counted on time", c.OnTime)
	}
	if len(c.Late) != 1 || c.Late[0].Title != "Utah status" || c.Late[0].OnTime || c.Late[0].DaysLate != 1 {
		t.Fatal("day after deadline not counted late", c.Late)
	}
	if len(c.NoStatusReport) != 0 {
		t.Fatal("late is still filed", c.NoStatusReport)
	}
	if c.DaysToDeadline != 5 || c.DeadlinePassed {
		t.Fatal("as-of arithmetic", c.DaysToDeadline, c.DeadlinePassed)
	}
	s.AsOf = "1971-05-10"
	c = composed(t, s).Compliance
	if c.DaysToDeadline != -9 || !c.DeadlinePassed || !strings.Contains(c.DeadlineText(), "9 day(s) before") {
		t.Fatal("as-of after deadline", c.DaysToDeadline, c.DeadlineText())
	}
}

func TestSiteWithoutAWrittenStatusReport(t *testing.T) {
	s := base()
	s.Sites = []Site{{Name: "UCLA"}, {Name: "RAND"}, {Name: "MIT", NotReporting: true}}
	s.Submissions = []Submission{{Title: "UCLA status", Author: "S. D. Crocker", Kind: kindReport, Subject: "UCLA", Published: "1971-04-20"}}
	r := composed(t, s)
	if len(r.Compliance.NoStatusReport) != 2 || r.Compliance.NoStatusReport[0] != "RAND" || r.Compliance.NoStatusReport[1] != "MIT" {
		t.Fatal("missing status reports", r.Compliance.NoStatusReport)
	}
	if r.Agenda[0].Note != "" || r.Agenda[1].Note != "no written status report filed" {
		t.Fatal("agenda notes", r.Agenda[0], r.Agenda[1])
	}
	if len(r.Agenda) != 2 {
		t.Fatal("absent site reached the agenda", r.Agenda)
	}
}

func TestPhaseTwoCommitteeVersusNoCommittee(t *testing.T) {
	s := base()
	s.PhaseTwo = []Topic{
		{Name: "Network Information Center", Committee: "NIC committee"},
		{Name: "Telnet", Committee: "Telnet committee"},
		{Name: "Form Machine"},
		{Name: "Logger Protocol"},
	}
	s.Submissions = []Submission{
		{Title: "NIC services", Author: "R. Watson", Kind: kindReport, Subject: "Network Information Center", Published: "1971-04-24"},
		{Title: "A view on the Form Machine", Author: "A. Shoshani", Kind: kindPaper, Subject: "Form Machine", Published: "1971-04-27"},
	}
	two := composed(t, s).PhaseTwo
	if len(two.Ready) != 1 || two.Ready[0].Name != "Network Information Center" || two.Ready[0].Report != "NIC services" || two.Ready[0].MaterialLate {
		t.Fatal("committee report filed", two.Ready)
	}
	if len(two.ReportOutstand) != 1 || two.ReportOutstand[0].Name != "Telnet" || two.ReportOutstand[0].Committee != "Telnet committee" || !two.ReportOutstand[0].MaterialLate {
		t.Fatal("committee but no report", two.ReportOutstand)
	}
	if len(two.NoCommittee) != 2 {
		t.Fatal("uncommitteed topics", two.NoCommittee)
	}
	if two.NoCommittee[0].State != "no committee; covered by a position paper" || two.NoCommittee[0].Paper != "A view on the Form Machine" || two.NoCommittee[0].MaterialLate {
		t.Fatal("no committee but a paper exists", two.NoCommittee[0])
	}
	if two.NoCommittee[1].State != "no committee and no position paper" || two.NoCommittee[1].Paper != "" || !two.NoCommittee[1].MaterialLate {
		t.Fatal("no committee and no paper", two.NoCommittee[1])
	}
}

func TestPhaseThreeIntroductoryPaper(t *testing.T) {
	s := base()
	s.PhaseThree = []Topic{
		{Name: "Long range goals of the NWG"},
		{Name: "More or less structure for the NWG"},
		{Name: "Operational goals for the next six months"},
	}
	s.Submissions = []Submission{
		{Title: "Long range goals", Author: "S. D. Crocker", Kind: kindPaper, Subject: "Long range goals of the NWG", Published: "1971-04-19"},
		{Title: "Six month goals", Author: "A. McKenzie", Kind: kindPaper, Subject: "Operational goals for the next six months", Published: "1971-05-06"},
	}
	r := composed(t, s)
	three := r.PhaseThree
	if len(three.Opened) != 2 || three.Opened[0].Paper != "Long range goals" || three.Opened[0].MaterialLate {
		t.Fatal("opened topics", three.Opened)
	}
	if !three.Opened[1].PaperLate || three.Opened[1].Paper != "Six month goals" {
		t.Fatal("late introductory paper", three.Opened[1])
	}
	if len(three.Unopened) != 1 || three.Unopened[0].Name != "More or less structure for the NWG" || three.Unopened[0].State != "no introductory position paper" {
		t.Fatal("unopened topic not flagged", three.Unopened)
	}
	// A report, not a position paper, does not open a new topic.
	s.Submissions[0].Kind = kindReport
	if three = composed(t, s).PhaseThree; len(three.Unopened) != 2 {
		t.Fatal("a report counted as an introductory paper", three.Unopened)
	}
}

func TestAgendaOrderAndEmptyPhases(t *testing.T) {
	s := base()
	s.Sites = []Site{{Name: "UCLA"}, {Name: "SRI", New: true}}
	s.PhaseTwo = []Topic{{Name: "Telnet", Committee: "Telnet committee"}}
	s.PhaseThree = []Topic{{Name: "Long range goals of the NWG"}}
	r := composed(t, s)
	want := []struct {
		phase int
		title string
		timed bool
		allow string
	}{
		{1, "Status report: UCLA", true, "5-10 min"},
		{1, "Introduction and attachment plans: SRI", true, "5-10 min"},
		{2, "Telnet", false, "no fixed allowance"},
		{3, "Long range goals of the NWG", false, "no fixed allowance"},
	}
	if len(r.Agenda) != len(want) {
		t.Fatal("agenda length", r.Agenda)
	}
	for i, w := range want {
		got := r.Agenda[i]
		if got.Order != i+1 || got.Phase != w.phase || got.Title != w.title || got.Timed != w.timed || got.AllowanceText() != w.allow {
			t.Fatal("agenda item", i, got)
		}
	}
	if r.Agenda[0].NoteText() != "no written status report filed" || r.Agenda[2].NoteText() != "committee report outstanding" {
		t.Fatal("agenda material notes", r.Agenda[0].NoteText(), r.Agenda[2].NoteText())
	}

	// Each phase may be empty on its own, as long as something remains to schedule.
	for name, change := range map[string]func(*Scenario){
		"no sites":            func(s *Scenario) { s.Sites = nil },
		"no phase two":        func(s *Scenario) { s.PhaseTwo = nil },
		"no phase three":      func(s *Scenario) { s.PhaseThree = nil },
		"only phase three":    func(s *Scenario) { s.Sites, s.PhaseTwo = nil, nil },
		"no submissions left": func(s *Scenario) { s.Submissions = nil },
	} {
		c := base()
		c.Sites, c.PhaseTwo, c.PhaseThree = s.Sites, s.PhaseTwo, s.PhaseThree
		change(&c)
		if _, err := plan(c); err != nil {
			t.Fatal(name, err)
		}
	}
}

func TestRejections(t *testing.T) {
	long := strings.Repeat("x", 101)
	cases := map[string]func(*Scenario){
		"no sites and no topics": func(s *Scenario) { s.Sites = nil },
		"too many sites": func(s *Scenario) {
			s.Sites = make([]Site, 51)
			for i := range s.Sites {
				s.Sites[i].Name = string(rune('a'+i%26)) + strings.Repeat("y", i)
			}
		},
		"too many phase two": func(s *Scenario) {
			s.PhaseTwo = make([]Topic, 51)
			for i := range s.PhaseTwo {
				s.PhaseTwo[i].Name = strings.Repeat("t", i+1)
			}
		},
		"too many phase three": func(s *Scenario) {
			s.PhaseThree = make([]Topic, 51)
			for i := range s.PhaseThree {
				s.PhaseThree[i].Name = strings.Repeat("n", i+1)
			}
		},
		"blank meeting":           func(s *Scenario) { s.Meeting = "" },
		"untrimmed meeting":       func(s *Scenario) { s.Meeting = " meeting" },
		"overlong meeting":        func(s *Scenario) { s.Meeting = long },
		"blank site name":         func(s *Scenario) { s.Sites[0].Name = "" },
		"untrimmed site name":     func(s *Scenario) { s.Sites[0].Name = "UCLA " },
		"blank phase two topic":   func(s *Scenario) { s.PhaseTwo = []Topic{{Name: ""}} },
		"blank phase three topic": func(s *Scenario) { s.PhaseThree = []Topic{{Name: "  "}} },
		"blank committee":         func(s *Scenario) { s.PhaseTwo = []Topic{{Name: "Telnet", Committee: " "}} },
		"duplicate site":          func(s *Scenario) { s.Sites = append(s.Sites, Site{Name: "UCLA"}) },
		"topic shadows a site":    func(s *Scenario) { s.PhaseTwo = []Topic{{Name: "UCLA"}} },
		"missing deadline":        func(s *Scenario) { s.Deadline = "" },
		"missing as-of":           func(s *Scenario) { s.AsOf = "" },
		"unparsable deadline":     func(s *Scenario) { s.Deadline = "1 May 1971" },
		"sloppy deadline":         func(s *Scenario) { s.Deadline = "1971-5-1" },
		"impossible as-of":        func(s *Scenario) { s.AsOf = "1971-02-30" },
		"minimum above maximum":   func(s *Scenario) { s.MinMinutes, s.MaxMinutes = 11, 10 },
		"zero minimum":            func(s *Scenario) { s.MinMinutes = 0 },
		"negative minimum":        func(s *Scenario) { s.MinMinutes = -5 },
		"zero maximum":            func(s *Scenario) { s.MaxMinutes = 0 },
		"maximum beyond the cap":  func(s *Scenario) { s.MaxMinutes = 601 },
		"zero notified override":  func(s *Scenario) { s.Sites[0].Notified = minutes(0) },
		"negative override":       func(s *Scenario) { s.Sites[0].Notified = minutes(-10) },
		"override beyond the cap": func(s *Scenario) { s.Sites[0].Notified = minutes(601) },
		"unknown subject": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "t", Author: "a", Kind: kindReport, Subject: "MIT", Published: "1971-04-01"}}
		},
		"blank submission title": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "", Author: "a", Kind: kindReport, Subject: "UCLA", Published: "1971-04-01"}}
		},
		"blank submission author": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "t", Author: "", Kind: kindReport, Subject: "UCLA", Published: "1971-04-01"}}
		},
		"blank submission subject": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "t", Author: "a", Kind: kindReport, Subject: "", Published: "1971-04-01"}}
		},
		"unknown submission kind": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "t", Author: "a", Kind: "memo", Subject: "UCLA", Published: "1971-04-01"}}
		},
		"unparsable published": func(s *Scenario) {
			s.Submissions = []Submission{{Title: "t", Author: "a", Kind: kindReport, Subject: "UCLA", Published: "April"}}
		},
		"too many submissions": func(s *Scenario) {
			s.Submissions = make([]Submission, 201)
			for i := range s.Submissions {
				s.Submissions[i] = Submission{Title: "t", Author: "a", Kind: kindReport, Subject: "UCLA", Published: "1971-04-01"}
			}
		},
	}
	for name, change := range cases {
		s := base()
		change(&s)
		if _, err := plan(s); err == nil {
			t.Fatal("accepted invalid scenario:", name)
		}
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Deadline != "1971-05-01" || r.PhaseOne.Expected != 14 || r.PhaseOne.Reporting != 13 {
		t.Fatal("scenario phase one", r.PhaseOne)
	}
	// Eleven default sites at 5-10 minutes, Harvard notified 20, the ILLIAC IV review 15.
	if r.PhaseOne.MinMinutes != 90 || r.PhaseOne.MaxMinutes != 145 {
		t.Fatal("scenario budget", r.PhaseOne.MinMinutes, r.PhaseOne.MaxMinutes)
	}
	if len(r.Compliance.Late) != 3 || len(r.Compliance.OnTime) != 10 {
		t.Fatal("scenario compliance", len(r.Compliance.OnTime), len(r.Compliance.Late))
	}
	if len(r.Agenda) != 20 || r.Agenda[0].Phase != 1 || r.Agenda[13].Phase != 2 || r.Agenda[19].Phase != 3 {
		t.Fatal("scenario agenda", len(r.Agenda))
	}

	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil || !strings.Contains(out.String(), "90 to 145 minutes") {
		t.Fatal("HTML budget", err)
	}

	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"meeting":"m","deadline":"1971-05-01","as_of":"1971-04-26","min_minutes":5,"max_minutes":10}`} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid input:", bad[:min(len(bad), 40)])
		}
	}

	escaped := base()
	escaped.Sites[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(escaped)
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil || strings.Contains(out.String(), "<script>alert") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err = run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err = run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
