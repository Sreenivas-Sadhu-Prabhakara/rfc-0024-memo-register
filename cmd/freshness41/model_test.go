package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func limit(n uint32) *uint32 { return &n }
func scenario(sent string) Scenario {
	return Scenario{"2026-12-02T00:30:00Z", limit(3600), []Message{{"case", sent}}}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestEquivalentOffsetsAndDateCrossing(t *testing.T) {
	for _, s := range []string{"2026-12-02T06:00:00+05:30", "2026-12-02T08:30:00+08:00", "2026-12-01T19:30:00-05:00", "2026-12-02T00:30:00Z", "2026-12-02T00:30:00+00:00"} {
		r := inspect(t, scenario(s))
		if r.UTC != "2026-12-02T00:30:00Z" || r.AgeSeconds == nil || *r.AgeSeconds != 0 || r.Status != "within window" {
			t.Fatal(r)
		}
	}
}
func TestAgeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		sent, status string
		age          int64
	}{
		{"2026-12-02T00:15:00Z", "within window", 900},
		{"2026-12-01T23:30:00Z", "within window", 3600},
		{"2026-12-01T23:29:59Z", "outside window", 3601},
		{"2026-12-02T00:30:01Z", "future", -1},
	} {
		r := inspect(t, scenario(tc.sent))
		if r.Status != tc.status || r.AgeSeconds == nil || *r.AgeSeconds != tc.age {
			t.Fatal(r)
		}
	}
	s := scenario("2026-12-02T00:30:00Z")
	s.MaxAgeSeconds = limit(0)
	if r := inspect(t, s); r.Status != "within window" {
		t.Fatal(r)
	}
	s = Scenario{"9998-12-31T00:00:00Z", limit(3600), []Message{{"old", "0001-01-01T00:00:00Z"}}}
	if r := inspect(t, s); r.AgeSeconds == nil || *r.AgeSeconds < 300000000000 || r.Status != "outside window" {
		t.Fatal("duration saturation", r)
	}
}
func TestInvalidMessageTimestamps(t *testing.T) {
	for _, v := range []string{"", "2026-12-02T00:15:00", "2026-12-02T00:15:00IST", "2026-12-02T00:15:00-00:00", "2026-12-02T00:15:00+24:00", "2026-12-02T00:15:00+05:60", "2026-02-29T00:00:00Z", "2026-12-02T24:00:00Z", "2026-12-02T00:15:00.1Z", "0000-01-01T00:00:00Z"} {
		r := inspect(t, scenario(v))
		if r.Status != "invalid" || r.AgeSeconds != nil || r.UTC != "" || r.Issue == "" {
			t.Fatal(r)
		}
	}
	if r := inspect(t, scenario("2024-02-29T00:00:00Z")); r.Status == "invalid" {
		t.Fatal("valid leap day")
	}
}
func TestScenarioErrors(t *testing.T) {
	for _, change := range []func(*Scenario){
		func(s *Scenario) { s.Reference = "bad" }, func(s *Scenario) { s.MaxAgeSeconds = nil }, func(s *Scenario) { s.MaxAgeSeconds = limit(604801) },
		func(s *Scenario) { s.Messages = nil }, func(s *Scenario) { s.Messages = make([]Message, 101) },
		func(s *Scenario) { s.Messages = append(s.Messages, s.Messages[0]) }, func(s *Scenario) { s.Messages[0].Name = " " },
	} {
		s := scenario("2026-12-02T00:30:00Z")
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid scenario")
		}
	}
}
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("messages.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 6 {
		t.Fatal("JSON", e)
	}
	counts := map[string]int{}
	for _, v := range r.Results {
		counts[v.Status]++
	}
	if counts["within window"] != 2 || counts["outside window"] != 1 || counts["future"] != 1 || counts["invalid"] != 2 {
		t.Fatal(counts)
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "5400") {
		t.Fatal("HTML", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":true}", strings.Repeat(" ", 65537)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := scenario("2026-12-02T00:30:00Z")
	s.Messages[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") {
		t.Fatal("escaping", e)
	}
}
