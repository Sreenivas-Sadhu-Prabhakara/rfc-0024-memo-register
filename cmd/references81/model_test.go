package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

var areas = []string{"data communications", "communications theory"}

func entry(title, subject string, year int) Entry {
	return Entry{Title: title, Author: "A. Author", Year: year, Subject: subject}
}
func base() Scenario {
	return Scenario{
		SubjectAreas: append([]string{}, areas...),
		InvitedSites: []string{"Site A", "Site B", "Site C"},
		Contributions: []Contribution{
			{Site: "Site A", Liaison: "Liaison A", Entries: []Entry{
				entry("Error control on packet-switched links", "data communications", 1969),
				entry("Channel capacity bounds", "communications theory", 1968),
			}},
			{Site: "Site B", Liaison: "Liaison B", Entries: []Entry{
				entry("  ERROR  control ON packet-switched links ", "Data Communications", 1969),
				entry("Time-sharing executive notes", "operating systems", 1967),
			}},
		},
	}
}
func inspect(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDuplicateAcrossSitesIgnoresCaseAndWhitespace(t *testing.T) {
	r := inspect(t, base())
	if r.DuplicateTitles != 1 || len(r.Duplicates) != 1 {
		t.Fatalf("want exactly one duplicate, got %d: %+v", r.DuplicateTitles, r.Duplicates)
	}
	d := r.Duplicates[0]
	if d.Title != "Error control on packet-switched links" || d.Year != 1969 || d.Copies != 2 ||
		strings.Join(d.Sites, "|") != "Site A|Site B" || d.MatchKey != "error control on packet-switched links|1969" {
		t.Fatalf("duplicate reported wrongly: %+v", d)
	}
	if !r.Records[0].Duplicate || !r.Records[2].Duplicate || r.Records[1].Duplicate || r.Records[3].Duplicate {
		t.Fatalf("duplicate flags on the wrong rows: %+v", r.Records)
	}
	// Same site, same title twice: its own filing, not a cross-site duplicate.
	s := base()
	s.Contributions = s.Contributions[:1]
	s.Contributions[0].Entries = append(s.Contributions[0].Entries, entry("Error control on packet-switched links", "data communications", 1969))
	if r := inspect(t, s); r.DuplicateTitles != 0 || r.TotalEntries != 3 {
		t.Fatalf("same-site repeat counted as cross-site duplicate: %+v", r.Duplicates)
	}
	// Same title, different year: different work under this rule.
	s = base()
	s.Contributions[1].Entries[0].Year = 1970
	if r := inspect(t, s); r.DuplicateTitles != 0 {
		t.Fatalf("matched across years: %+v", r.Duplicates)
	}
}

func TestOutOfScopeIsFlaggedNotDropped(t *testing.T) {
	r := inspect(t, base())
	if r.TotalEntries != 4 || r.OutOfScope != 1 {
		t.Fatalf("want 4 entries with 1 out of scope, got %d/%d", r.TotalEntries, r.OutOfScope)
	}
	out := r.Records[3]
	if out.Title != "Time-sharing executive notes" || out.InScope || out.Area != "" || out.Declared != "operating systems" {
		t.Fatalf("out-of-scope entry not preserved: %+v", out)
	}
	if out.AreaText() != `out of scope (declared "operating systems")` {
		t.Fatalf("area text: %q", out.AreaText())
	}
	// A blank subject area is reported, not rejected.
	s := base()
	s.Contributions[1].Entries[1].Subject = ""
	r = inspect(t, s)
	if r.OutOfScope != 1 || r.Records[3].AreaText() != "out of scope (no subject area given)" {
		t.Fatalf("blank subject area: %d %q", r.OutOfScope, r.Records[3].AreaText())
	}
	// Declared areas are matched after the same normalisation as titles.
	if r.Records[2].Area != "data communications" || !r.Records[2].InScope {
		t.Fatalf("case-differing subject area not assigned: %+v", r.Records[2])
	}
}

func TestNonRespondersAndTallies(t *testing.T) {
	r := inspect(t, base())
	if r.InvitedSites != 3 || r.Responded != 2 || strings.Join(r.Silent, "|") != "Site C" {
		t.Fatalf("non-responders: invited %d replied %d silent %v", r.InvitedSites, r.Responded, r.Silent)
	}
	if r.SilentText() != "Site C" {
		t.Fatalf("silent text: %q", r.SilentText())
	}
	want := []SiteTally{
		{Site: "Site A", Liaison: "Liaison A", Responded: true, Entries: 2, InScope: 2},
		{Site: "Site B", Liaison: "Liaison B", Responded: true, Entries: 2, InScope: 1, OutOfScope: 1},
		{Site: "Site C"},
	}
	for i, w := range want {
		if r.PerSite[i] != w {
			t.Fatalf("per-site %d: got %+v want %+v", i, r.PerSite[i], w)
		}
	}
	if r.PerSite[2].ResponseText() != "no reply" || r.PerSite[0].ResponseText() != "replied" {
		t.Fatal("response text")
	}
	wantArea := []AreaTally{{Area: "data communications", Entries: 2}, {Area: "communications theory", Entries: 1}}
	for i, w := range wantArea {
		if r.PerArea[i] != w {
			t.Fatalf("per-area %d: got %+v want %+v", i, r.PerArea[i], w)
		}
	}
	// Every invited site that replied gets no silent row, even with zero entries.
	s := base()
	s.Contributions = append(s.Contributions, Contribution{Site: "Site C", Liaison: "Liaison C"})
	r = inspect(t, s)
	if len(r.Silent) != 0 || r.SilentText() != "none; every invited site replied" || r.PerSite[2] != (SiteTally{Site: "Site C", Liaison: "Liaison C", Responded: true}) {
		t.Fatalf("empty reply treated as silence: %+v", r.PerSite[2])
	}
}

func TestRejections(t *testing.T) {
	long := strings.Repeat("x", maxTextBytes+1)
	for _, tc := range []struct {
		name   string
		change func(*Scenario)
		want   string
	}{
		{"no subject areas", func(s *Scenario) { s.SubjectAreas = nil }, "no declared subject areas"},
		{"too many subject areas", func(s *Scenario) { s.SubjectAreas = make([]string, maxAreas+1) }, "more than 20 declared"},
		{"blank subject area", func(s *Scenario) { s.SubjectAreas[0] = "  " }, "blank or oversized subject area"},
		{"oversized subject area", func(s *Scenario) { s.SubjectAreas[0] = long }, "blank or oversized subject area"},
		{"duplicate subject area", func(s *Scenario) { s.SubjectAreas[1] = "Data  Communications" }, "duplicate subject area"},
		{"no invited sites", func(s *Scenario) { s.InvitedSites = nil; s.Contributions = nil }, "no invited sites"},
		{"too many invited sites", func(s *Scenario) { s.InvitedSites = make([]string, maxSites+1) }, "more than 100 invited sites"},
		{"blank invited site", func(s *Scenario) { s.InvitedSites[2] = " " }, "blank or oversized invited site"},
		{"invited twice", func(s *Scenario) { s.InvitedSites[2] = "Site A" }, "listed twice"},
		{"too many entries", func(s *Scenario) {
			s.Contributions[0].Entries = make([]Entry, maxEntries+1)
			for i := range s.Contributions[0].Entries {
				s.Contributions[0].Entries[i] = entry("Reference", "data communications", 1970)
			}
		}, "more than 200 entries"},
		{"uninvited site", func(s *Scenario) { s.Contributions[0].Site = "Site Z" }, "was not invited"},
		{"blank site", func(s *Scenario) { s.Contributions[0].Site = "   " }, "blank or oversized site name"},
		{"blank liaison", func(s *Scenario) { s.Contributions[0].Liaison = "" }, "blank or oversized liaison"},
		{"oversized liaison", func(s *Scenario) { s.Contributions[0].Liaison = long }, "blank or oversized liaison"},
		{"site contributed twice", func(s *Scenario) { s.Contributions[1].Site = "Site A" }, "contributed twice"},
		{"blank title", func(s *Scenario) { s.Contributions[0].Entries[0].Title = " \t " }, "blank or oversized title"},
		{"oversized title", func(s *Scenario) { s.Contributions[0].Entries[0].Title = long }, "blank or oversized title"},
		{"oversized author", func(s *Scenario) { s.Contributions[0].Entries[0].Author = long }, "oversized author"},
		{"oversized identifier", func(s *Scenario) { s.Contributions[0].Entries[0].Identifier = long }, "oversized author"},
		{"year too early", func(s *Scenario) { s.Contributions[0].Entries[0].Year = minYear - 1 }, "outside 1900..1971"},
		{"year too late", func(s *Scenario) { s.Contributions[0].Entries[0].Year = maxYear + 1 }, "outside 1900..1971"},
		{"year missing", func(s *Scenario) { s.Contributions[0].Entries[0].Year = 0 }, "outside 1900..1971"},
	} {
		s := base()
		tc.change(&s)
		r, err := plan(s)
		if err == nil {
			t.Fatalf("%s: accepted, report %+v", tc.name, r)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: error %q does not mention %q", tc.name, err, tc.want)
		}
		if len(r.Records) != 0 || len(r.PerSite) != 0 {
			t.Fatalf("%s: partial report returned with the error: %+v", tc.name, r)
		}
	}
	// Exactly maxEntries is accepted.
	s := base()
	s.Contributions[0].Entries = make([]Entry, maxEntries-len(s.Contributions[1].Entries))
	for i := range s.Contributions[0].Entries {
		s.Contributions[0].Entries[i] = entry("Reference", "data communications", 1970)
	}
	if r := inspect(t, s); r.TotalEntries != maxEntries {
		t.Fatalf("boundary entry count: %d", r.TotalEntries)
	}
	// Boundary years are accepted.
	for _, y := range []int{minYear, maxYear} {
		s := base()
		s.Contributions[0].Entries[0].Year = y
		if r := inspect(t, s); r.Records[0].Year != y {
			t.Fatalf("boundary year %d rejected", y)
		}
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("requests.json")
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
	if r.InvitedSites != 5 || r.Responded != 3 || r.TotalEntries != 6 || r.OutOfScope != 1 || r.DuplicateTitles != 1 ||
		strings.Join(r.Silent, "|") != "Site D|Site E" || len(r.Records) != 6 {
		t.Fatalf("sample input report changed: %+v", r)
	}
	if r.PerArea[0].Entries != 3 || r.PerArea[1].Entries != 2 || strings.Join(r.Duplicates[0].Sites, "|") != "Site A|Site B" {
		t.Fatalf("sample tallies changed: %+v %+v", r.PerArea, r.Duplicates)
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"specifies no protocol", "Still to chase: Site D, Site E", `out of scope (declared &#34;operating systems&#34;)`, "Urbana, IL 61801"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML missing %q", want)
		}
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537),
		strings.Replace(string(data), `"year": 1969`, `"year": 1972`, 1)} {
		if err := run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
	s := base()
	s.InvitedSites[0] = "<script>alert(1)</script>"
	s.Contributions[0].Site = s.InvitedSites[0]
	raw, _ := json.Marshal(s)
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil ||
		strings.Contains(out.String(), "<script>alert") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
