package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func at(name string, people ...[2]string) Session {
	s := Session{Name: name}
	for _, p := range people {
		s.Attendees = append(s.Attendees, Attendee{Person: p[0], Org: p[1]})
	}
	return s
}

func must(t *testing.T, sessions ...Session) Report {
	t.Helper()
	r, err := plan(Scenario{Sessions: sessions})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func join(v []string) string { return strings.Join(v, "|") }

func TestContinuityAndCounts(t *testing.T) {
	r := must(t,
		at("one", [2]string{"Ann", "BBN"}, [2]string{"Bo", "BBN"}, [2]string{"Cy", "SRI"}),
		at("two", [2]string{"Ann", "BBN"}, [2]string{"Dee", "MITRE"}),
	)
	if r.SessionCount != 2 || r.TotalRecords != 5 {
		t.Fatal("totals", r.SessionCount, r.TotalRecords)
	}
	if join(r.OrgsEvery) != "BBN" {
		t.Fatal("organizations at every session", r.OrgsEvery)
	}
	if join(r.OrgsSome) != "MITRE|SRI" {
		t.Fatal("organizations at some sessions", r.OrgsSome)
	}
	if join(r.OrgsOnce) != "MITRE|SRI" {
		t.Fatal("organizations at exactly one session", r.OrgsOnce)
	}
	if join(r.PeopleEvery) != "Ann" {
		t.Fatal("people at every session", r.PeopleEvery)
	}
	if len(r.Conflicts) != 0 {
		t.Fatal("invented a conflict", r.Conflicts)
	}
	want := map[string][3]int{"BBN": {3, 2, 2}, "SRI": {1, 1, 1}, "MITRE": {1, 1, 1}}
	for _, o := range r.Organizations {
		w, ok := want[o.Org]
		if !ok || o.Records != w[0] || o.People != w[1] || o.Sessions != w[2] {
			t.Fatal("organization counts", o)
		}
	}
	if len(r.Organizations) != 3 || r.Organizations[0].Org != "BBN" || join(r.Organizations[0].Attended) != "one|two" {
		t.Fatal("organization rows", r.Organizations)
	}
	first := r.Sessions[0]
	if first.Headcount != 3 || first.DistinctPeople != 3 || first.OrgCount != 2 {
		t.Fatal("session one", first)
	}
	if len(first.MultiPersonOrg) != 1 || first.MultiPersonOrg[0].Org != "BBN" || first.MultiPersonOrg[0].Count != 2 {
		t.Fatal("multi-person organizations", first.MultiPersonOrg)
	}
	if len(r.Sessions[1].MultiPersonOrg) != 0 {
		t.Fatal("session two should share no organization", r.Sessions[1])
	}
	for _, p := range r.People {
		if p.Person == "Ann" && (p.Records != 2 || p.Sessions != 2 || join(p.Attended) != "one|two" || join(p.Orgs) != "BBN") {
			t.Fatal("person counts", p)
		}
		if p.Person == "Cy" && (p.Sessions != 1 || p.EverySess) {
			t.Fatal("single-session person", p)
		}
	}
}

func TestConflictingOrganizationIsReportedNotResolved(t *testing.T) {
	r := must(t,
		at("one", [2]string{"Ann", "BBN"}),
		at("two", [2]string{"Ann", "MITRE"}),
	)
	if len(r.Conflicts) != 1 || r.Conflicts[0].Person != "Ann" || join(r.Conflicts[0].Orgs) != "BBN|MITRE" {
		t.Fatal("conflict finding", r.Conflicts)
	}
	if join(r.PeopleEvery) != "Ann" {
		t.Fatal("conflict must not drop the person", r.PeopleEvery)
	}
	if join(r.OrgsEvery) != "" || join(r.OrgsOnce) != "BBN|MITRE" {
		t.Fatal("both organizations count once each", r.OrgsEvery, r.OrgsOnce)
	}
}

func TestWithinSessionDuplicateIsFlagged(t *testing.T) {
	r := must(t, at("one", [2]string{"Ann", "BBN"}, [2]string{"Ann", "BBN"}, [2]string{"Bo", "SRI"}))
	s := r.Sessions[0]
	if join(s.Duplicates) != "Ann" || s.Headcount != 3 || s.DistinctPeople != 2 {
		t.Fatal("duplicate finding", s)
	}
	if len(s.MultiPersonOrg) != 1 || s.MultiPersonOrg[0].Count != 2 {
		t.Fatal("a duplicate inflates its organization's count by design", s.MultiPersonOrg)
	}
	if len(r.People) != 2 || r.People[0].Records != 2 || r.People[0].Sessions != 1 {
		t.Fatal("duplicate must not become two people", r.People)
	}
}

func TestNormalisationFoldsCaseAndWhitespace(t *testing.T) {
	r := must(t,
		at("one", [2]string{"  Ann  Lee ", "BBN"}),
		at("two", [2]string{"ANN LEE", "bbn"}),
	)
	if len(r.People) != 1 || r.People[0].Person != "  Ann  Lee " || r.People[0].Sessions != 2 {
		t.Fatal("name folding", r.People)
	}
	if len(r.People[0].Orgs) != 1 || len(r.Conflicts) != 0 {
		t.Fatal("organization folding", r.People[0].Orgs, r.Conflicts)
	}
	if len(r.Organizations) != 1 || r.Organizations[0].Org != "BBN" || !r.Organizations[0].EverySess {
		t.Fatal("first spelling wins", r.Organizations)
	}
	if !strings.Contains(r.Normalisation, "case-fold") {
		t.Fatal("normalisation rule must be stated in the report", r.Normalisation)
	}
}

func TestRejections(t *testing.T) {
	big := at("big")
	for i := 0; i < 501; i++ {
		big.Attendees = append(big.Attendees, Attendee{Person: string(rune('a'+i%26)) + string(rune('a'+i/26)), Org: "BBN"})
	}
	ok := at("one", [2]string{"Ann", "BBN"})
	cases := []struct {
		name     string
		sessions []Session
	}{
		{"no sessions", nil},
		{"twenty-one sessions", make([]Session, 21)},
		{"session with no attendees", []Session{at("empty")}},
		{"blank session name", []Session{at("   ", [2]string{"Ann", "BBN"})}},
		{"blank person name", []Session{at("one", [2]string{" ", "BBN"})}},
		{"blank organization", []Session{at("one", [2]string{"Ann", "\t"})}},
		{"over 500 records", []Session{big}},
	}
	for _, c := range cases {
		r, err := plan(Scenario{Sessions: c.sessions})
		if err == nil {
			t.Fatalf("accepted %s", c.name)
		}
		if r.SessionCount != 0 || r.TotalRecords != 0 || len(r.Sessions) != 0 {
			t.Fatalf("%s returned a partial report: %+v", c.name, r)
		}
	}
	big.Attendees = big.Attendees[:500]
	if _, err := plan(Scenario{Sessions: []Session{big}}); err != nil {
		t.Fatal("rejected exactly 500 records", err)
	}
	if _, err := plan(Scenario{Sessions: []Session{big, ok}}); err == nil {
		t.Fatal("the 500 limit must apply across sessions, not per session")
	}
	if _, err := plan(Scenario{Sessions: make([]Session, 20)}); err == nil || strings.Contains(err.Error(), "1..20") {
		t.Fatal("twenty sessions must fail on their empty rosters, not on the count", err)
	}
}

func TestRealRoster(t *testing.T) {
	data, err := os.ReadFile("roster.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.SessionCount != 3 || r.TotalRecords != 47 {
		t.Fatal("roster size", r.SessionCount, r.TotalRecords)
	}
	if r.Sessions[0].Headcount != 26 || r.Sessions[0].OrgCount != 14 {
		t.Fatal("Monday roster", r.Sessions[0])
	}
	if r.Sessions[1].Headcount != 11 || r.Sessions[2].Headcount != 10 {
		t.Fatal("speaker-derived sessions", r.Sessions[1].Headcount, r.Sessions[2].Headcount)
	}
	if join(r.OrgsEvery) != "BBN|CMU|MIT-MAC|RAND|Raytheon|SRI|UCLA" {
		t.Fatal("organizations at every meeting", r.OrgsEvery)
	}
	if join(r.OrgsOnce) != "MIRUT|ORNL (Oak Ridge)|UCAL-CCN|UI-CAC" {
		t.Fatal("organizations at exactly one meeting", r.OrgsOnce)
	}
	if join(r.PeopleEvery) != "Albert Vezza|Dough Engelbart|Edwin Meyer|Eric Harslem|Frank Heart|Hal van Zoeren|Jon Postel|Steve Crocker|Tom O'Sullivan" {
		t.Fatal("people at every meeting", r.PeopleEvery)
	}
	if len(r.Conflicts) != 0 || len(r.Sessions[0].Duplicates) != 0 {
		t.Fatal("the printed roster has no conflicts or duplicates", r.Conflicts, r.Sessions[0].Duplicates)
	}
	// "Hal van Zoeren"/"Hal Van Zoeren" and "Harvard"/"HARVARD" are the note's own spellings.
	for _, o := range r.Organizations {
		if o.Org == "Harvard" && (o.Sessions != 2 || o.People != 1) {
			t.Fatal("case-folded organization", o)
		}
		if o.Org == "MIT-MAC" && (o.People != 5 || o.Sessions != 3 || o.Records != 9) {
			t.Fatal("MIT-MAC counts", o)
		}
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"biased view of the meetings", "Peggy Karp", "O&#39;Sullivan", "rfc-0024-memo-register"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML missing %q", want)
		}
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("roster.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537), `{"sessions":[]}`} {
		if err := run(nil, strings.NewReader(v), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted %.40q", v)
		}
	}
	raw, _ := json.Marshal(Scenario{Sessions: []Session{at("<script>alert(1)</script>", [2]string{"Ann", "BBN"})}})
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected arg accepted")
	}
}
