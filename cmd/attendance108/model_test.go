package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func site(names ...string) []RosterEntry {
	roster := make([]RosterEntry, len(names))
	for i, n := range names {
		roster[i] = RosterEntry{Org: n, Kind: "connected"}
	}
	return roster
}

func here(pairs ...string) []Attendee {
	as := make([]Attendee, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		as = append(as, Attendee{Person: pairs[i], Org: pairs[i+1]})
	}
	return as
}

func must(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func loadScenario(t *testing.T) Scenario {
	t.Helper()
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var s Scenario
	if err := decoder.Decode(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func orgNames(rows []Delegation) string {
	names := make([]string, len(rows))
	for i, d := range rows {
		names[i] = d.Org
	}
	return strings.Join(names, ",")
}

func absentNames(rows []Absence) string {
	names := make([]string, len(rows))
	for i, a := range rows {
		names[i] = a.Org + "/" + a.Kind
	}
	return strings.Join(names, ",")
}

func TestRepresentationAndRosterGaps(t *testing.T) {
	r := must(t, Scenario{
		Meeting: "Urbana",
		Roster: []RosterEntry{
			{Org: "BBN", Kind: "connected"},
			{Org: "Stanford", Kind: "planned"},
			{Org: "Raytheon", Kind: "invited"},
		},
		Attendees: here("Robert Kahn", "BBN", "Tom O'Sullivan", "Raytheon", "A. Vezza", "MIT-MAC"),
	})
	if got := absentNames(r.Absent); got != "Stanford/planned" {
		t.Fatalf("absent list = %q", got)
	}
	if got := orgNames(r.Unrostered); got != "MIT-MAC" {
		t.Fatalf("unrostered list = %q", got)
	}
	if r.Unrostered[0].Kind != "not on roster" {
		t.Fatalf("unrostered kind = %q", r.Unrostered[0].Kind)
	}
	if r.RosterSize != 3 || r.Records != 3 || r.DistinctPeople != 3 || r.Counted != 3 {
		t.Fatalf("totals %+v", r)
	}
	if r.Continuity != nil {
		t.Fatal("continuity reported without a prior meeting")
	}
	for _, d := range r.Sending {
		if d.Org == "BBN" && (d.Kind != "connected" || d.Records != 1 || d.People != 1 || d.Share != 0.3333) {
			t.Fatalf("BBN row %+v", d)
		}
	}
}

func TestDelegationSizeAndTieRule(t *testing.T) {
	r := must(t, Scenario{
		Roster:    site("BBN", "ILLINOIS", "SRI", "UCSB", "Utah"),
		Attendees: here("a", "ILLINOIS", "b", "ILLINOIS", "c", "ILLINOIS", "d", "BBN", "e", "SRI", "f", "SRI", "g", "UCSB"),
	})
	if got := orgNames(r.Sending); got != "ILLINOIS,SRI,BBN,UCSB" {
		t.Fatalf("sending order = %q", got)
	}
	if got := orgNames(r.Largest); got != "ILLINOIS" {
		t.Fatalf("largest = %q", got)
	}
	// BBN and UCSB both sent one: the tie rule lists every organization at the extreme, name-ordered.
	if got := orgNames(r.Smallest); got != "BBN,UCSB" {
		t.Fatalf("smallest = %q", got)
	}
	if r.TopN != 3 || r.TopShare != 0.8571 {
		t.Fatalf("top share %d %v", r.TopN, r.TopShare)
	}
	// A tie at the top is listed in full too.
	r = must(t, Scenario{
		Roster:    site("BBN", "SRI"),
		Attendees: here("a", "SRI", "b", "SRI", "c", "BBN", "d", "BBN"),
	})
	if got := orgNames(r.Largest); got != "BBN,SRI" {
		t.Fatalf("tied largest = %q", got)
	}
	if got := orgNames(r.Smallest); got != "BBN,SRI" {
		t.Fatalf("tied smallest = %q", got)
	}
	if r.TopN != 2 || r.TopShare != 1 {
		t.Fatalf("top share with two organizations: %d %v", r.TopN, r.TopShare)
	}
}

func TestDataQualityFindings(t *testing.T) {
	r := must(t, Scenario{
		Roster: site("BBN", "SRI", "UCLA"),
		Attendees: here(
			"Ray Tomlinson", "BBN", "  ray tomlinson ", "BBN", "RAY TOMLINSON", "BBN",
			"Jon Postel", "UCLA", " jon postel", "SRI",
		),
	})
	if len(r.Duplicates) != 1 || r.Duplicates[0].Person != "Ray Tomlinson" || r.Duplicates[0].Org != "BBN" || r.Duplicates[0].Times != 3 {
		t.Fatalf("duplicates = %+v", r.Duplicates)
	}
	if len(r.Straddlers) != 1 || r.Straddlers[0].Person != "Jon Postel" || strings.Join(r.Straddlers[0].Orgs, ",") != "UCLA,SRI" {
		t.Fatalf("straddlers = %+v", r.Straddlers)
	}
	if r.Records != 5 || r.DistinctPeople != 2 {
		t.Fatalf("case and whitespace not folded: %d records, %d people", r.Records, r.DistinctPeople)
	}
	// Delegation size counts people, not records; Jon Postel occupies a place in both delegations.
	if r.Counted != 3 {
		t.Fatalf("counted attendance = %d", r.Counted)
	}
	for _, d := range r.Sending {
		if d.Org == "BBN" && (d.Records != 3 || d.People != 1) {
			t.Fatalf("BBN row %+v", d)
		}
	}
	if got := orgNames(r.Largest); got != "BBN,SRI,UCLA" {
		t.Fatalf("all delegations are size one: %q", got)
	}
}

func TestContinuityAgainstPriorMeeting(t *testing.T) {
	r := must(t, Scenario{
		Roster:    site("BBN", "SRI", "UCLA"),
		Attendees: here("Steve Crocker", "UCLA", "Jon Postel", "UCLA", "Dick Watson", "SRI"),
		Prior: &PriorMeeting{
			Name:      "Houston",
			Attendees: here("steve crocker", "UCLA", "Frank Heart", "BBN", "Eric Harslem", "RAND"),
		},
	})
	c := r.Continuity
	if c == nil {
		t.Fatal("no continuity block")
	}
	if c.Prior != "Houston" || c.PriorRecords != 3 {
		t.Fatalf("prior header %+v", c)
	}
	if strings.Join(c.OrgsBoth, ",") != "UCLA" {
		t.Fatalf("orgs at both = %v", c.OrgsBoth)
	}
	if strings.Join(c.OrgsNew, ",") != "SRI" {
		t.Fatalf("orgs newly present = %v", c.OrgsNew)
	}
	if strings.Join(c.OrgsDropped, ",") != "BBN,RAND" {
		t.Fatalf("orgs dropped = %v", c.OrgsDropped)
	}
	if strings.Join(c.PeopleBoth, ",") != "Steve Crocker" {
		t.Fatalf("people at both = %v", c.PeopleBoth)
	}
	if strings.Join(c.PeopleNew, ",") != "Dick Watson,Jon Postel" {
		t.Fatalf("people newly present = %v", c.PeopleNew)
	}
	if strings.Join(c.PeopleDropped, ",") != "Eric Harslem,Frank Heart" {
		t.Fatalf("people dropped = %v", c.PeopleDropped)
	}
}

func TestRejections(t *testing.T) {
	valid := func() Scenario {
		return Scenario{
			Meeting:   "Urbana",
			Roster:    site("BBN"),
			Attendees: here("Robert Kahn", "BBN"),
		}
	}
	if _, err := plan(valid()); err != nil {
		t.Fatal("rejected a valid scenario:", err)
	}
	for _, tc := range []struct {
		name   string
		change func(*Scenario)
		want   string
	}{
		{"no attendees", func(s *Scenario) { s.Attendees = nil }, "no attendees listed"},
		{"too many attendees", func(s *Scenario) {
			s.Attendees = make([]Attendee, maxAttendees+1)
			for i := range s.Attendees {
				s.Attendees[i] = Attendee{Person: "p", Org: "BBN"}
			}
		}, "exceeds the limit of 500"},
		{"blank person", func(s *Scenario) { s.Attendees[0].Person = "   " }, "blank person name"},
		{"blank organization", func(s *Scenario) { s.Attendees[0].Org = "" }, "blank organization"},
		{"empty roster", func(s *Scenario) { s.Roster = nil }, "roster is empty"},
		{"blank roster organization", func(s *Scenario) { s.Roster[0].Org = " " }, "blank organization"},
		{"unknown roster kind", func(s *Scenario) { s.Roster[0].Kind = "observer" }, `kind "observer"`},
		{"missing roster kind", func(s *Scenario) { s.Roster[0].Kind = "" }, `kind ""`},
		{"duplicate roster organization", func(s *Scenario) {
			s.Roster = append(s.Roster, RosterEntry{Org: " bbn ", Kind: "planned"})
		}, "repeats organization"},
		{"prior meeting present but empty", func(s *Scenario) {
			s.Prior = &PriorMeeting{Name: "Houston"}
		}, "prior meeting: no attendees listed"},
		{"prior meeting blank name", func(s *Scenario) {
			s.Prior = &PriorMeeting{Name: "Houston", Attendees: here(" ", "BBN")}
		}, "prior meeting: attendee 1 has a blank person name"},
	} {
		s := valid()
		tc.change(&s)
		_, err := plan(s)
		if err == nil {
			t.Fatalf("%s: accepted", tc.name)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: error %q does not contain %q", tc.name, err, tc.want)
		}
	}
}

func TestExactlyFiveHundredAttendeesAccepted(t *testing.T) {
	as := make([]Attendee, maxAttendees)
	for i := range as {
		as[i] = Attendee{Person: string(rune('a'+i%26)) + strings.Repeat("x", i/26+1), Org: "BBN"}
	}
	r := must(t, Scenario{Roster: site("BBN"), Attendees: as})
	if r.Records != maxAttendees || r.DistinctPeople != maxAttendees {
		t.Fatalf("%d records, %d people", r.Records, r.DistinctPeople)
	}
}

func TestHTMLEscapesAttendeeNames(t *testing.T) {
	r := must(t, Scenario{
		Meeting:   "Urbana",
		Roster:    site("<script>"),
		Attendees: here("<script>alert(1)</script>", "<script>"),
	})
	var out strings.Builder
	if err := page.Execute(&out, r); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>alert") {
		t.Fatal("attendee name rendered unescaped")
	}
}

func TestScenarioFileReproducesTheNote(t *testing.T) {
	r := must(t, loadScenario(t))
	if r.Records != 35 || r.DistinctPeople != 35 || len(r.Sending) != 18 {
		t.Fatalf("RFC 108 lists 35 people in 18 organizations: got %d records, %d people, %d organizations", r.Records, r.DistinctPeople, len(r.Sending))
	}
	if got := absentNames(r.Absent); got != "Burroughs/planned,Carnegie-Mellon/connected,NASA Ames/planned,Stanford/connected" {
		t.Fatalf("absent = %q", got)
	}
	if got := orgNames(r.Unrostered); got != "MIT-MAC" {
		t.Fatalf("unrostered = %q", got)
	}
	if got := orgNames(r.Largest); got != "ILLINOIS" || r.Largest[0].People != 7 {
		t.Fatalf("largest = %q", got)
	}
	if len(r.Duplicates) != 0 || len(r.Straddlers) != 0 {
		t.Fatalf("the transcribed note has no duplicates: %+v %+v", r.Duplicates, r.Straddlers)
	}
	// Raytheon must be its own organization, not folded into RAND.
	for _, d := range r.Sending {
		if (d.Org == "RAND" || d.Org == "Raytheon") && d.People != 1 {
			t.Fatalf("%s delegation = %d; Raytheon was merged into RAND", d.Org, d.People)
		}
	}
	if !strings.Contains(strings.Join(r.Continuity.PeopleBoth, ","), "Tom O'Sullivan") {
		t.Fatalf("people at both = %v", r.Continuity.PeopleBoth)
	}
}
