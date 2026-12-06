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
	return Scenario{[]Milestone{{"spec", []Claim{{"draft", "2026-12-01"}}}, {"review", []Claim{{"invite", "2026-12-08"}}}}, []Dependency{{"spec", "review", 7}}}
}
func inspect(t *testing.T, s Scenario) Report {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestInclusiveMinimumAndCalendarBoundaries(t *testing.T) {
	for _, v := range []struct {
		before, after string
		min           int
		gap           int64
		status        string
	}{
		{"2026-12-01", "2026-12-08", 7, 7, "meets policy"},
		{"2026-12-01", "2026-12-08", 8, 7, "too soon"},
		{"2026-12-08", "2026-12-01", 0, -7, "too soon"},
		{"2026-12-01", "2026-12-01", 0, 0, "meets policy"},
		{"2024-02-28", "2024-03-01", 2, 2, "meets policy"},
		{"2023-02-28", "2023-03-01", 2, 1, "too soon"},
		{"2026-12-31", "2027-01-01", 1, 1, "meets policy"},
		{"1900-01-01", "2200-01-01", 365, 109573, "meets policy"},
	} {
		s := base()
		s.Milestones[0].Claims[0].Date = v.before
		s.Milestones[1].Claims[0].Date = v.after
		s.Dependencies[0].MinDays = v.min
		r := inspect(t, s)
		c := r.Checks[0]
		if c.GapDays == nil || *c.GapDays != v.gap || c.Status != v.status {
			t.Fatal(v, c)
		}
	}
}
func TestConflictsNeverGuessOrVote(t *testing.T) {
	claims := []Claim{{"a", "1970-04-28"}, {"b", "1970-04-29"}, {"c", "1970-04-28"}}
	for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		s := base()
		s.Milestones[0].Claims = []Claim{claims[order[0]], claims[order[1]], claims[order[2]]}
		r := inspect(t, s)
		if r.Milestones[0].Status != "conflicting" || r.Milestones[0].SelectedDate != "" || strings.Join(r.Milestones[0].Dates, ",") != "1970-04-28,1970-04-29" || r.Checks[0].Status != "unresolved" || r.Checks[0].GapDays != nil {
			t.Fatal(r)
		}
		if r.Milestones[0].Claims[0].Source != claims[order[0]].Source {
			t.Fatal("lost provenance order")
		}
	}
	s := base()
	s.Milestones[1].Claims = append(s.Milestones[1].Claims, Claim{"other", "2026-12-09"})
	if inspect(t, s).Checks[0].GapDays != nil {
		t.Fatal("conflicting after endpoint resolved")
	}
	s = base()
	s.Milestones[0].Claims = append(s.Milestones[0].Claims, Claim{"same date", "2026-12-01"})
	if r := inspect(t, s); r.Milestones[0].Status != "consistent" || r.Milestones[0].SelectedDate != "2026-12-01" {
		t.Fatal(r)
	}
}
func TestStrictDates(t *testing.T) {
	for _, v := range []string{"", "2026-1-01", "2026-01-1", "2026-02-29", "1900-02-29", "1899-12-31", "10000-01-01", "2026-12-01T00:00:00Z", " 2026-12-01", "2026-13-01"} {
		if _, e := day(v); e == nil {
			t.Fatal("accepted date", v)
		}
	}
	for _, v := range []string{"1900-01-01", "2000-02-29", "9999-12-31"} {
		if _, e := day(v); e != nil {
			t.Fatal(v, e)
		}
	}
}
func TestInvalidConfiguration(t *testing.T) {
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Milestones = nil }, func(s *Scenario) { s.Milestones = make([]Milestone, 21) },
		func(s *Scenario) { s.Milestones[0].ID = " " }, func(s *Scenario) { s.Milestones[0].ID = " spec" },
		func(s *Scenario) { s.Milestones = append(s.Milestones, s.Milestones[0]) },
		func(s *Scenario) { s.Milestones[0].Claims = nil }, func(s *Scenario) { s.Milestones[0].Claims = make([]Claim, 21) },
		func(s *Scenario) { s.Milestones[0].Claims = append(s.Milestones[0].Claims, s.Milestones[0].Claims[0]) },
		func(s *Scenario) { s.Milestones[0].Claims[0].Source = "" },
		func(s *Scenario) { s.Milestones[0].Claims[0].Date = "bad" },
		func(s *Scenario) { s.Dependencies = make([]Dependency, 101) },
		func(s *Scenario) { s.Dependencies[0].Before = "missing" }, func(s *Scenario) { s.Dependencies[0].After = "missing" },
		func(s *Scenario) { s.Dependencies[0].After = "spec" }, func(s *Scenario) { s.Dependencies[0].MinDays = -1 },
		func(s *Scenario) { s.Dependencies[0].MinDays = 366 }, func(s *Scenario) { s.Dependencies = append(s.Dependencies, s.Dependencies[0]) },
	} {
		s := base()
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid configuration", i)
		}
	}
	s := base()
	s.Dependencies = nil
	if r := inspect(t, s); len(r.Checks) != 0 || len(r.Milestones) != 2 {
		t.Fatal(r)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("plan.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Milestones) != 5 || len(r.Checks) != 4 {
		t.Fatal(e)
	}
	want := []string{"unresolved", "too soon", "too soon", "meets policy"}
	for i, w := range want {
		if r.Checks[i].Status != w {
			t.Fatal(r.Checks[i])
		}
	}
	if r.Milestones[0].SelectedDate != "" || r.Checks[0].GapDays != nil {
		t.Fatal("RFC date ambiguity silently resolved")
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"min_days\": 7", "\"min_days\": 1.5", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := base()
	s.Milestones[0].Claims[0].Source = "<script>alert(1)</script>"
	s.Milestones[1].Claims[0].Date = "2026-12-01"
	s.Dependencies[0].MinDays = 0
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	if !strings.Contains(out.String(), "<td>0</td><td>meets policy</td>") {
		t.Fatal("zero gap displayed as unresolved")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("output error lost")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg")
	}
}
