package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

const (
	facilities = "present or future facilities"
	desired    = "desired facility"
	protocol   = "protocol proposal"
	historic   = "historic moments"
)

func paper(title, org, category string, presentation, discussion int) Paper {
	return Paper{title, org, category, presentation, discussion}
}

func TestPlannedAgendas(t *testing.T) {
	for _, c := range []struct {
		name                     string
		scenario                 Scenario
		schedule                 []Slot
		usable, scheduled        int
		remaining, overflow      int
		intact                   bool
		silent, covered, missing []string
		unplaced                 []Unplaced
	}{
		{
			name: "two full days exactly filled with the reserved block intact",
			scenario: Scenario{Days: 2, HoursPerDay: 8, Reserved: 180,
				Organizations: []string{"MIT Project MAC", "UCLA"},
				Papers: []Paper{
					paper("A", "MIT Project MAC", facilities, 200, 40),
					paper("B", "UCLA", desired, 180, 60),
					paper("C", "MIT Project MAC", protocol, 120, 30),
					paper("D", "UCLA", historic, 130, 20),
				}},
			schedule: []Slot{
				{"A", "MIT Project MAC", facilities, 1, 0, 240, 200, 40},
				{"B", "UCLA", desired, 1, 240, 480, 180, 60},
				{"C", "MIT Project MAC", protocol, 2, 0, 150, 120, 30},
				{"D", "UCLA", historic, 2, 150, 300, 130, 20},
			},
			usable: 780, scheduled: 780, remaining: 0, overflow: 0, intact: true,
			silent: []string{}, covered: []string{facilities, desired, protocol, historic}, missing: []string{},
			unplaced: []Unplaced{},
		},
		{
			name: "agenda overflows by exactly sixty minutes",
			scenario: Scenario{Days: 1, HoursPerDay: 5, Reserved: 60,
				Organizations: []string{"RAND"},
				Papers: []Paper{
					paper("A", "RAND", facilities, 100, 20),
					paper("B", "RAND", desired, 100, 20),
					paper("C", "RAND", protocol, 50, 10),
				}},
			schedule: []Slot{
				{"A", "RAND", facilities, 1, 0, 120, 100, 20},
				{"B", "RAND", desired, 1, 120, 240, 100, 20},
			},
			usable: 240, scheduled: 240, remaining: 0, overflow: 60, intact: true,
			silent: []string{}, covered: []string{facilities, desired, protocol}, missing: []string{historic},
			unplaced: []Unplaced{{"C", "RAND", protocol, 60, "no time remains in the meeting"}},
		},
		{
			name: "a paper longer than any single day is unplaced, never split",
			scenario: Scenario{Days: 2, HoursPerDay: 8, Reserved: 180,
				Organizations: []string{"SRI"},
				Papers:        []Paper{paper("Marathon", "SRI", protocol, 400, 100)}},
			schedule: []Slot{},
			usable:   780, scheduled: 0, remaining: 780, overflow: 500, intact: true,
			silent: []string{}, covered: []string{protocol}, missing: []string{facilities, desired, historic},
			unplaced: []Unplaced{{"Marathon", "SRI", protocol, 500,
				"needs 500 minutes, longer than the 480 usable minutes of any single day, and must not be split across days"}},
		},
		{
			name: "the reserved block is protected from a paper that would run into it",
			scenario: Scenario{Days: 2, HoursPerDay: 4, Reserved: 180,
				Organizations: []string{"MITRE"},
				Papers: []Paper{
					paper("Fits day one", "MITRE", facilities, 180, 20),
					paper("Would eat the open discussion", "MITRE", historic, 70, 20),
				}},
			schedule: []Slot{{"Fits day one", "MITRE", facilities, 1, 0, 200, 180, 20}},
			usable:   300, scheduled: 200, remaining: 100, overflow: 90, intact: true,
			silent: []string{}, covered: []string{facilities, historic}, missing: []string{desired, protocol},
			unplaced: []Unplaced{{"Would eat the open discussion", "MITRE", historic, 90, "no time remains in the meeting"}},
		},
		{
			name: "a paper ending exactly at the end of a day pushes the next to minute zero",
			scenario: Scenario{Days: 2, HoursPerDay: 4, Reserved: 60,
				Organizations: []string{"UI-CAC"},
				Papers: []Paper{
					paper("Exactly one day", "UI-CAC", facilities, 200, 40),
					paper("Next morning", "UI-CAC", desired, 50, 10),
				}},
			schedule: []Slot{
				{"Exactly one day", "UI-CAC", facilities, 1, 0, 240, 200, 40},
				{"Next morning", "UI-CAC", desired, 2, 0, 60, 50, 10},
			},
			usable: 420, scheduled: 300, remaining: 120, overflow: 0, intact: true,
			silent: []string{}, covered: []string{facilities, desired}, missing: []string{protocol, historic},
			unplaced: []Unplaced{},
		},
		{
			name: "silent organizations and missing categories are findings, not errors",
			scenario: Scenario{Days: 2, HoursPerDay: 8, Reserved: 180,
				Organizations: []string{"MIT Project MAC", "University of Utah", "System Development Corporation"},
				Papers:        []Paper{paper("Only paper", "MIT Project MAC", facilities, 45, 20)}},
			schedule: []Slot{{"Only paper", "MIT Project MAC", facilities, 1, 0, 65, 45, 20}},
			usable:   780, scheduled: 65, remaining: 715, overflow: 0, intact: true,
			silent:  []string{"University of Utah", "System Development Corporation"},
			covered: []string{facilities}, missing: []string{desired, protocol, historic},
			unplaced: []Unplaced{},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.scenario)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(r.Schedule, c.schedule) {
				t.Fatalf("schedule: got %v want %v", r.Schedule, c.schedule)
			}
			if !reflect.DeepEqual(r.Unplaced, c.unplaced) {
				t.Fatalf("unplaced: got %v want %v", r.Unplaced, c.unplaced)
			}
			if !reflect.DeepEqual(r.SilentOrgs, c.silent) {
				t.Fatalf("silent organizations: got %v want %v", r.SilentOrgs, c.silent)
			}
			if !reflect.DeepEqual(r.CategoriesCovered, c.covered) || !reflect.DeepEqual(r.CategoriesMissing, c.missing) {
				t.Fatalf("categories: covered %v missing %v", r.CategoriesCovered, r.CategoriesMissing)
			}
			if r.UsableMinutes != c.usable || r.ScheduledMinutes != c.scheduled || r.RemainingMinutes != c.remaining || r.OverflowMinutes != c.overflow {
				t.Fatalf("minutes: usable %d scheduled %d remaining %d overflow %d", r.UsableMinutes, r.ScheduledMinutes, r.RemainingMinutes, r.OverflowMinutes)
			}
			if r.Overflows != (c.overflow > 0) || r.ReservedIntact != c.intact {
				t.Fatalf("overflow flag %v reserved intact %v", r.Overflows, r.ReservedIntact)
			}
			if r.PresentationMinutes+r.DiscussionMinutes != r.ScheduledMinutes+r.OverflowMinutes {
				t.Fatalf("accounting identity broken: %v", r)
			}
			for _, slot := range r.Schedule {
				limit := r.DayMinutes
				if slot.Day == r.Days {
					limit -= r.ReservedMinutes
				}
				if slot.Start < 0 || slot.End > limit || slot.End-slot.Start != slot.Presentation+slot.Discussion {
					t.Fatalf("slot crosses a day or reserved boundary: %v", slot)
				}
			}
		})
	}
}

func TestPapersByOrganizationCounts(t *testing.T) {
	r, err := plan(Scenario{Days: 2, HoursPerDay: 8, Reserved: 180,
		Organizations: []string{"MIT Project MAC", "UCLA", "RAND"},
		Papers: []Paper{
			paper("A", "MIT Project MAC", facilities, 30, 10),
			paper("B", "UCLA", protocol, 30, 10),
			paper("C", "MIT Project MAC", historic, 30, 10),
		}})
	if err != nil {
		t.Fatal(err)
	}
	want := []OrgPapers{{"MIT Project MAC", 2}, {"UCLA", 1}, {"RAND", 0}}
	if !reflect.DeepEqual(r.ByOrganization, want) {
		t.Fatalf("got %v want %v", r.ByOrganization, want)
	}
	if r.SilentText() != "RAND" || r.MissingText() != "desired facility" || r.ReservedText() != "yes" {
		t.Fatal(r.SilentText(), r.MissingText(), r.ReservedText())
	}
}

func TestRejections(t *testing.T) {
	valid := func() Scenario {
		return Scenario{Days: 2, HoursPerDay: 8, Reserved: 180,
			Organizations: []string{"MIT Project MAC"},
			Papers:        []Paper{paper("A", "MIT Project MAC", facilities, 45, 20)}}
	}
	if _, err := plan(valid()); err != nil {
		t.Fatal("baseline scenario rejected", err)
	}
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"no papers", func(s *Scenario) { s.Papers = nil }},
		{"more than 100 papers", func(s *Scenario) { s.Papers = append(make([]Paper, 100), s.Papers[0]) }},
		{"zero days", func(s *Scenario) { s.Days = 0 }},
		{"negative days", func(s *Scenario) { s.Days = -1 }},
		{"too many days", func(s *Scenario) { s.Days = 15 }},
		{"zero usable hours per day", func(s *Scenario) { s.HoursPerDay = 0 }},
		{"negative usable hours per day", func(s *Scenario) { s.HoursPerDay = -8 }},
		{"more than a day of usable hours", func(s *Scenario) { s.HoursPerDay = 25 }},
		{"reserved block longer than a day", func(s *Scenario) { s.Reserved = 481 }},
		{"negative reserved block", func(s *Scenario) { s.Reserved = -1 }},
		{"zero presentation minutes", func(s *Scenario) { s.Papers[0].Presentation = 0 }},
		{"negative presentation minutes", func(s *Scenario) { s.Papers[0].Presentation = -30 }},
		{"presentation longer than a calendar day", func(s *Scenario) { s.Papers[0].Presentation = 1441 }},
		{"negative discussion minutes", func(s *Scenario) { s.Papers[0].Discussion = -1 }},
		{"discussion longer than a calendar day", func(s *Scenario) { s.Papers[0].Discussion = 1441 }},
		{"blank paper title", func(s *Scenario) { s.Papers[0].Title = "" }},
		{"whitespace paper title", func(s *Scenario) { s.Papers[0].Title = "   " }},
		{"untrimmed paper title", func(s *Scenario) { s.Papers[0].Title = " A" }},
		{"blank organization", func(s *Scenario) { s.Papers[0].Organization = "" }},
		{"whitespace organization", func(s *Scenario) { s.Papers[0].Organization = " " }},
		{"category outside the four RFC 87 names", func(s *Scenario) { s.Papers[0].Category = "lunch" }},
		{"blank category", func(s *Scenario) { s.Papers[0].Category = "" }},
		{"capitalised category", func(s *Scenario) { s.Papers[0].Category = "Historic Moments" }},
		{"empty represented-organizations list", func(s *Scenario) { s.Organizations = nil }},
		{"blank represented organization", func(s *Scenario) { s.Organizations = []string{""} }},
		{"untrimmed represented organization", func(s *Scenario) { s.Organizations = []string{"MIT Project MAC "} }},
		{"duplicate represented organization", func(s *Scenario) {
			s.Organizations = []string{"MIT Project MAC", "MIT Project MAC"}
		}},
		{"too many represented organizations", func(s *Scenario) { s.Organizations = make([]string, 101) }},
		{"paper from an organization that is not represented", func(s *Scenario) {
			s.Papers[0].Organization = "Bolt Beranek and Newman"
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := valid()
			c.change(&s)
			r, err := plan(s)
			if err == nil {
				t.Fatalf("accepted invalid scenario: %v", r)
			}
		})
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("agenda.json")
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
	if len(r.Schedule) != 10 || r.UsableMinutes != 780 || r.ScheduledMinutes != 625 || r.RemainingMinutes != 155 || r.OverflowMinutes != 0 {
		t.Fatalf("sample agenda totals: %+v", r)
	}
	if r.PresentationMinutes != 420 || r.DiscussionMinutes != 205 || !r.ReservedIntact || r.Overflows {
		t.Fatalf("sample agenda findings: %+v", r)
	}
	if !reflect.DeepEqual(r.SilentOrgs, []string{"System Development Corporation", "University of Utah"}) {
		t.Fatalf("sample silent organizations: %v", r.SilentOrgs)
	}
	if len(r.CategoriesMissing) != 0 || len(r.CategoriesCovered) != 4 {
		t.Fatalf("sample categories: %v %v", r.CategoriesCovered, r.CategoriesMissing)
	}
	last := r.Schedule[len(r.Schedule)-1]
	if last.Day != 2 || last.Start != 105 || last.End != 180 {
		t.Fatalf("last sample slot: %+v", last)
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil ||
		!strings.Contains(out.String(), "System Development Corporation; University of Utah") {
		t.Fatal("HTML findings", err)
	}
	for _, bad := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537),
		strings.Replace(string(data), "\"days\": 2", "\"days\": 0", 1)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	escape, _ := json.Marshal(Scenario{Days: 1, HoursPerDay: 8, Reserved: 0,
		Organizations: []string{"<script>alert(1)</script>"},
		Papers:        []Paper{paper("<script>alert(1)</script>", "<script>alert(1)</script>", facilities, 30, 10)}})
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(escape), &out); err != nil ||
		strings.Contains(out.String(), "<script>alert(1)</script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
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
