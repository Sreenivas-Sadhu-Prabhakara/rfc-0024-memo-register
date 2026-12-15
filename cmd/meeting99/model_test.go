package main

import (
	"bytes"
	"strings"
	"testing"
)

// base is the smallest valid scenario: one session inside the RFC 99 window and
// one attendee who covers it. Tests mutate a copy.
func base() Scenario {
	return Scenario{
		Venue:    "The Wicker Room",
		Booking:  Window{Start: "1971-05-16T20:00", End: "1971-05-20T18:00"},
		Sessions: []Session{{Name: "opening", Start: "1971-05-16T20:00", End: "1971-05-16T22:00"}},
		Attendees: []Attendee{{
			Name: "a", Arrival: "1971-05-16", Departure: "1971-05-17", Nights: 1,
			CentralDesk: true, ExpectedAt: []string{"opening"},
		}},
	}
}

func accept(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatalf("rejected a valid scenario: %v", err)
	}
	return r
}

func TestSessionFitAgainstTheWindowBoundary(t *testing.T) {
	window := Window{Start: "1971-05-16T20:00", End: "1971-05-16T22:00"}
	for _, c := range []struct {
		name         string
		start, end   string
		inside       bool
		early, over  int
		scheduled    int
		idleExpected int
	}{
		{"exactly fills the window", "1971-05-16T20:00", "1971-05-16T22:00", true, 0, 0, 120, 0},
		{"one minute early", "1971-05-16T19:59", "1971-05-16T22:00", false, 1, 0, 120, 0},
		{"one minute over", "1971-05-16T20:00", "1971-05-16T22:01", false, 0, 1, 120, 0},
		{"early and over", "1971-05-16T19:59", "1971-05-16T22:01", false, 1, 1, 120, 0},
		{"wholly inside", "1971-05-16T20:30", "1971-05-16T21:00", true, 0, 0, 30, 90},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			s.Booking = window
			s.Sessions = []Session{{Name: "s", Start: c.start, End: c.end}}
			s.Attendees = nil
			r := accept(t, s)
			fit := r.Sessions[0]
			if fit.Inside != c.inside || fit.MinutesEarly != c.early || fit.MinutesOver != c.over {
				t.Fatalf("fit = %+v, want inside=%v early=%d over=%d", fit, c.inside, c.early, c.over)
			}
			if c.inside && r.Outside != 0 {
				t.Fatalf("Outside = %d, want 0", r.Outside)
			}
			if !c.inside && r.Outside != 1 {
				t.Fatalf("Outside = %d, want 1", r.Outside)
			}
			// Utilisation clips a session to the window, so an over-run never
			// inflates the scheduled time.
			if r.Usage.WindowMinutes != 120 || r.Usage.ScheduledMinutes != c.scheduled || r.Usage.IdleMinutes != c.idleExpected {
				t.Fatalf("usage = %+v, want scheduled=%d idle=%d", r.Usage, c.scheduled, c.idleExpected)
			}
		})
	}
}

// Boundary rule: intervals are half-open, so a session ending exactly when the
// next starts does NOT collide; one minute of real intersection does.
func TestOverlapBoundaryIsHalfOpen(t *testing.T) {
	for _, c := range []struct {
		name          string
		second        Session
		wantCollision bool
		wantMinutes   int
	}{
		{"end-to-start touch is not an overlap",
			Session{Name: "second", Start: "1971-05-17T10:00", End: "1971-05-17T11:00"}, false, 0},
		{"one minute of intersection is an overlap",
			Session{Name: "second", Start: "1971-05-17T09:59", End: "1971-05-17T11:00"}, true, 1},
		{"nested session overlaps for its whole length",
			Session{Name: "second", Start: "1971-05-17T09:15", End: "1971-05-17T09:45"}, true, 30},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			s.Attendees = nil
			s.Sessions = []Session{
				{Name: "first", Start: "1971-05-17T09:00", End: "1971-05-17T10:00"},
				c.second,
			}
			r := accept(t, s)
			if !c.wantCollision {
				if len(r.Collisions) != 0 {
					t.Fatalf("collisions = %+v, want none", r.Collisions)
				}
				return
			}
			// Reported once, not once per direction.
			if len(r.Collisions) != 1 {
				t.Fatalf("collisions = %+v, want exactly one pair", r.Collisions)
			}
			got := r.Collisions[0]
			if got.First != "first" || got.Second != "second" || got.Minutes != c.wantMinutes {
				t.Fatalf("collision = %+v, want first/second overlapping %d min", got, c.wantMinutes)
			}
		})
	}
}

func TestIdleTimeMergesOverlapsAndCountsGaps(t *testing.T) {
	s := base()
	s.Attendees = nil
	s.Booking = Window{Start: "1971-05-17T20:00", End: "1971-05-17T23:00"}
	s.Sessions = []Session{
		{Name: "a", Start: "1971-05-17T20:00", End: "1971-05-17T21:00"},
		{Name: "b", Start: "1971-05-17T20:30", End: "1971-05-17T22:00"},
	}
	r := accept(t, s)
	// Union is 20:00..22:00 = 120 min even though the durations sum to 150.
	if r.Usage.WindowMinutes != 180 || r.Usage.ScheduledMinutes != 120 || r.Usage.IdleMinutes != 60 {
		t.Fatalf("usage = %+v, want 180/120/60", r.Usage)
	}
	if r.Usage.PercentText() != "66.7" {
		t.Fatalf("PercentText = %q, want 66.7", r.Usage.PercentText())
	}
}

func TestReservationCoverageAndCounts(t *testing.T) {
	s := base()
	s.Sessions = []Session{
		{Name: "opening", Start: "1971-05-16T20:00", End: "1971-05-16T22:00"},
		{Name: "closing", Start: "1971-05-20T16:00", End: "1971-05-20T17:00"},
	}
	s.Attendees = []Attendee{
		{Name: "late", Arrival: "1971-05-17", Departure: "1971-05-20", Nights: 3,
			CentralDesk: true, ExpectedAt: []string{"opening"}},
		{Name: "early leaver", Arrival: "1971-05-16", Departure: "1971-05-18", Nights: 2,
			CentralDesk: false, ExpectedAt: []string{"opening", "closing"}},
		{Name: "covered", Arrival: "1971-05-16", Departure: "1971-05-20", Nights: 4,
			CentralDesk: true, ExpectedAt: []string{"opening", "closing"}},
	}
	r := accept(t, s)
	if r.Central != 2 || r.Independent != 1 {
		t.Fatalf("central/independent = %d/%d, want 2/1", r.Central, r.Independent)
	}
	if len(r.Misses) != 2 {
		t.Fatalf("misses = %+v, want 2", r.Misses)
	}
	if r.Misses[0].Attendee != "late" || r.Misses[0].Session != "opening" ||
		!strings.Contains(r.Misses[0].Reason, "arrives 1971-05-17, after the session starts 1971-05-16T20:00") {
		t.Fatalf("miss[0] = %+v", r.Misses[0])
	}
	if r.Misses[1].Attendee != "early leaver" || r.Misses[1].Session != "closing" ||
		!strings.Contains(r.Misses[1].Reason, "departs 1971-05-18, before the session ends 1971-05-20T17:00") {
		t.Fatalf("miss[1] = %+v", r.Misses[1])
	}
}

// Night rule: the night of arrival is occupied, the departure night is not.
func TestPerNightOccupancy(t *testing.T) {
	s := base()
	s.Attendees = []Attendee{
		{Name: "three nights", Arrival: "1971-05-16", Departure: "1971-05-19", Nights: 3,
			CentralDesk: true, ExpectedAt: []string{"opening"}},
		{Name: "one night", Arrival: "1971-05-18", Departure: "1971-05-19", Nights: 1,
			CentralDesk: false},
		{Name: "day tripper", Arrival: "1971-05-17", Departure: "1971-05-17", Nights: 0,
			CentralDesk: false},
	}
	r := accept(t, s)
	want := []Night{
		{Date: "1971-05-16", Occupancy: 1},
		{Date: "1971-05-17", Occupancy: 1},
		{Date: "1971-05-18", Occupancy: 2, Busiest: true},
		{Date: "1971-05-19", Occupancy: 0},
	}
	if len(r.Nights) != len(want) {
		t.Fatalf("nights = %+v, want %+v", r.Nights, want)
	}
	for i, w := range want {
		if r.Nights[i] != w {
			t.Fatalf("night %d = %+v, want %+v", i, r.Nights[i], w)
		}
	}
	if r.PeakNight != "1971-05-18" || r.PeakOccupancy != 2 {
		t.Fatalf("peak = %s/%d, want 1971-05-18/2", r.PeakNight, r.PeakOccupancy)
	}
}

func TestRejections(t *testing.T) {
	many := func(n int) []Session {
		out := make([]Session, n)
		for i := range out {
			out[i] = Session{Name: "s", Start: "1971-05-17T09:00", End: "1971-05-17T10:00"}
		}
		return out
	}
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"booking end equals start", func(s *Scenario) { s.Booking.End = s.Booking.Start }},
		{"booking end before start", func(s *Scenario) { s.Booking.End = "1971-05-15T20:00" }},
		{"booking start unparseable", func(s *Scenario) { s.Booking.Start = "16 May 1971" }},
		{"booking end unparseable", func(s *Scenario) { s.Booking.End = "1971-05-20" }},
		{"no sessions", func(s *Scenario) { s.Sessions = nil }},
		{"more than fifty sessions", func(s *Scenario) { s.Sessions = many(51) }},
		{"blank session name", func(s *Scenario) { s.Sessions[0].Name = "   " }},
		{"duplicate session name", func(s *Scenario) { s.Sessions = append(s.Sessions, s.Sessions[0]) }},
		{"session end equals start", func(s *Scenario) { s.Sessions[0].End = s.Sessions[0].Start }},
		{"session end before start", func(s *Scenario) { s.Sessions[0].End = "1971-05-16T19:00" }},
		{"session start unparseable", func(s *Scenario) { s.Sessions[0].Start = "1971-05-16 20:00" }},
		{"session end unparseable", func(s *Scenario) { s.Sessions[0].End = "" }},
		{"more than two hundred attendees", func(s *Scenario) { s.Attendees = make([]Attendee, 201) }},
		{"blank attendee name", func(s *Scenario) { s.Attendees[0].Name = " " }},
		{"arrival unparseable", func(s *Scenario) { s.Attendees[0].Arrival = "1971-05-16T00:00" }},
		{"departure unparseable", func(s *Scenario) { s.Attendees[0].Departure = "not a date" }},
		{"departure before arrival", func(s *Scenario) { s.Attendees[0].Departure = "1971-05-15" }},
		{"night count disagrees with the dates", func(s *Scenario) { s.Attendees[0].Nights = 2 }},
		{"stay longer than the night limit", func(s *Scenario) {
			s.Attendees[0].Departure, s.Attendees[0].Nights = "1971-07-20", 65
		}},
		{"expected at an unknown session", func(s *Scenario) {
			s.Attendees[0].ExpectedAt = []string{"plenary"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := base()
			c.change(&s)
			if _, err := plan(s); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
}

// A session outside the window, a collision and an uncovered stay are findings,
// not errors: the scenario must still report.
func TestFindingsAreNotErrors(t *testing.T) {
	s := base()
	s.Sessions = append(s.Sessions,
		Session{Name: "over-runs", Start: "1971-05-20T16:00", End: "1971-05-20T19:30"},
		Session{Name: "collides", Start: "1971-05-16T21:00", End: "1971-05-16T23:00"})
	s.Attendees[0].ExpectedAt = []string{"opening", "over-runs"}
	r := accept(t, s)
	if r.Outside != 1 || len(r.Collisions) != 1 || len(r.Misses) != 1 {
		t.Fatalf("report = %+v", r)
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "updated by RFC 116") || !strings.Contains(buf.String(), "illustrative") {
		t.Fatal("page is missing its provenance notes")
	}
}

func TestEmptyScenarioFieldsRenderWithoutAttendees(t *testing.T) {
	s := base()
	s.Attendees = nil
	r := accept(t, s)
	if r.Central != 0 || r.Independent != 0 || r.PeakNight != "" || r.PeakOccupancy != 0 {
		t.Fatalf("report = %+v, want no reservation findings", r)
	}
	if len(r.Nights) != 4 || r.Nights[0].Date != "1971-05-16" || r.Nights[3].Date != "1971-05-19" {
		t.Fatalf("nights = %+v, want the four nights the window spans", r.Nights)
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, r); err != nil {
		t.Fatal(err)
	}
}
