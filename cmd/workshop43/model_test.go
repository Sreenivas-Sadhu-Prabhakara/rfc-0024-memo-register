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
	return Scenario{Title: "Workshop", MeetingAt: "2026-12-10T09:00:00Z", AsOf: "2026-12-04T00:00:00Z", LeadHours: 168,
		Documents:    []Document{{"design", "v2"}},
		Participants: []Participant{{"A", []string{"design"}}},
		Dispatches:   []Dispatch{{"A", "design", "v2", "2026-12-03T09:00:00Z"}}}
}
func inspect(t *testing.T, s Scenario) Report {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestDeadlineBoundaryAndOffsets(t *testing.T) {
	for _, v := range []struct{ sent, status string }{
		{"2026-12-03T08:59:59.999999999Z", "on time"},
		{"2026-12-03T09:00:00Z", "on time"},
		{"2026-12-03T14:30:00+05:30", "on time"},
		{"2026-12-03T09:00:00.000000001Z", "late"},
	} {
		s := base()
		s.Dispatches[0].SentAt = v.sent
		r := inspect(t, s)
		if r.Deadline != "2026-12-03T09:00:00Z" || r.Rows[0].Status != v.status {
			t.Fatal(v, r)
		}
	}
}
func TestMissingPendingAndRevisionPriority(t *testing.T) {
	for _, v := range []struct{ asof, status string }{
		{"2026-12-03T08:59:59.999999999Z", "pending"},
		{"2026-12-03T09:00:00Z", "missing"},
		{"2026-12-11T09:00:00Z", "missing"},
	} {
		s := base()
		s.AsOf = v.asof
		s.Dispatches = nil
		r := inspect(t, s)
		if r.Rows[0].Status != v.status {
			t.Fatal(v, r)
		}
	}
	s := base()
	s.Dispatches[0].Version = "v1"
	s.Dispatches[0].SentAt = "2026-12-03T10:00:00Z"
	r := inspect(t, s)
	if r.Rows[0].Status != "outdated" || r.Rows[0].SentVersion != "v1" || r.Counts.Outdated != 1 || r.Counts.Late != 0 {
		t.Fatal(r)
	}
}
func TestSnapshotAndChronology(t *testing.T) {
	s := base()
	s.AsOf = s.Dispatches[0].SentAt
	if inspect(t, s).Counts.OnTime != 1 {
		t.Fatal("dispatch at snapshot excluded")
	}
	s.AsOf = "2026-12-03T08:59:59Z"
	if _, e := plan(s); e == nil {
		t.Fatal("accepted future dispatch")
	}
	s = base()
	s.MeetingAt = "2026-01-01T00:30:00+05:30"
	s.LeadHours = 1
	s.AsOf = "2026-01-02T00:00:00Z"
	s.Dispatches = nil
	if r := inspect(t, s); r.MeetingAt != "2025-12-31T19:00:00Z" || r.Deadline != "2025-12-31T18:00:00Z" {
		t.Fatal(r)
	}
}
func TestStrictTimestamps(t *testing.T) {
	for _, v := range []string{"", "2026-12-03", "2026-12-03T09:00:00", "2026-02-30T09:00:00Z", "2026-12-03T09:00:00-00:00", "2026-12-03T09:00:00+24:00", "2026-12-03T09:00:00+00:60", "2026-12-03T09:00:60Z", "2026-12-03T09:00:00,5Z", "1899-12-31T09:00:00Z", "9999-12-31T23:59:59-01:00"} {
		if _, e := timestamp(v); e == nil {
			t.Fatal("accepted", v)
		}
	}
}
func TestInvalidRegistries(t *testing.T) {
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Title = " " },
		func(s *Scenario) { s.LeadHours = 0 }, func(s *Scenario) { s.LeadHours = 8761 },
		func(s *Scenario) { s.Documents = nil }, func(s *Scenario) { s.Participants = nil },
		func(s *Scenario) { s.Documents = append(s.Documents, s.Documents[0]) },
		func(s *Scenario) { s.Documents[0].Version = "" }, func(s *Scenario) { s.Participants = append(s.Participants, s.Participants[0]) },
		func(s *Scenario) { s.Participants[0].Documents = nil },
		func(s *Scenario) { s.Participants[0].Documents = []string{"missing"} },
		func(s *Scenario) { s.Participants[0].Documents = []string{"design", "design"} },
		func(s *Scenario) { s.Dispatches = append(s.Dispatches, s.Dispatches[0]) },
		func(s *Scenario) { s.Dispatches[0].Participant = "unknown" },
		func(s *Scenario) { s.Dispatches[0].Document = "unknown" },
		func(s *Scenario) { s.Dispatches[0].Version = "" },
		func(s *Scenario) { s.Dispatches[0].SentAt = "bad" },
		func(s *Scenario) { s.MeetingAt = "bad" }, func(s *Scenario) { s.AsOf = "bad" },
	} {
		s := base()
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid configuration", i)
		}
	}
}
func TestStableRequirementOrder(t *testing.T) {
	s := base()
	s.Documents = append(s.Documents, Document{"appendix", "v1"})
	s.Participants = []Participant{{"B", []string{"appendix", "design"}}, {"A", []string{"design"}}}
	r := inspect(t, s)
	if len(r.Rows) != 3 || r.Rows[0].Participant != "B" || r.Rows[0].Document != "appendix" || r.Rows[2].Participant != "A" || r.Counts.Missing != 2 || r.Counts.OnTime != 1 {
		t.Fatal(r)
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("workshop.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Rows) != 5 {
		t.Fatal(e)
	}
	want := []string{"on time", "on time", "late", "outdated", "missing"}
	for i, w := range want {
		if r.Rows[i].Status != w {
			t.Fatal(r.Rows[i])
		}
	}
	if r.Counts != (Counts{OnTime: 2, Late: 1, Missing: 1, Outdated: 1}) {
		t.Fatal(r.Counts)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"lead_hours\": 168", "\"lead_hours\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
	s := base()
	s.Title = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failingWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"extra"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg")
	}
}
