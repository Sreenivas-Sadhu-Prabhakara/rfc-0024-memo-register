package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func n(v uint32) *uint32 { return &v }
func b(v bool) *bool     { return &v }
func inspect(t *testing.T, c Case) Result {
	t.Helper()
	r, e := plan(Scenario{[]Case{c}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestOperationStateMatrix(t *testing.T) {
	for _, tc := range []struct {
		op                 string
		connected, blocked bool
		class, code        string
	}{
		{"send", false, false, "content", "UNCONNECTED_LINK"}, {"send", true, true, "status", "BLOCKED_LINK"}, {"send", true, false, "none", "OK"},
		{"resume", false, false, "content", "UNCONNECTED_LINK"}, {"resume", true, false, "status", "ALREADY_UNBLOCKED"}, {"resume", true, true, "none", "OK"},
		{"close", false, false, "content", "UNCONNECTED_LINK"}, {"close", true, false, "none", "OK"}, {"close", true, true, "none", "OK"},
	} {
		r := inspect(t, Case{"case", tc.op, Snapshot{Connected: tc.connected, Blocked: tc.blocked}})
		if r.Class != tc.class || r.Code != tc.code || (r.Outcome == "allow") != (tc.class == "none") {
			t.Fatal(r)
		}
		if r.HistoricalFollowUp != "" {
			t.Fatal("unexpected resource follow-up")
		}
	}
}
func TestResourcesAndPrecedence(t *testing.T) {
	for _, tc := range []struct {
		connected, program bool
		used, cap          uint32
		class, code        string
	}{
		{false, false, 1, 4, "resource", "UNKNOWN_PROGRAM"}, {false, true, 4, 4, "resource", "CONNECTION_TABLE_FULL"},
		{false, true, 0, 0, "resource", "CONNECTION_TABLE_FULL"}, {false, true, 3, 4, "none", "OK"},
		{false, false, 4, 4, "resource", "UNKNOWN_PROGRAM"}, {true, false, 4, 4, "status", "ALREADY_CONNECTED"},
	} {
		c := Case{"case", "connect", Snapshot{Connected: tc.connected, ProgramExists: b(tc.program), TableUsed: n(tc.used), TableCapacity: n(tc.cap)}}
		before, _ := json.Marshal(c)
		r := inspect(t, c)
		after, _ := json.Marshal(c)
		if !bytes.Equal(before, after) {
			t.Fatal("snapshot mutated")
		}
		if r.Class != tc.class || r.Code != tc.code || (r.HistoricalFollowUp != "") != (tc.class == "resource") {
			t.Fatal(r)
		}
	}
}
func TestInvalidInput(t *testing.T) {
	for _, s := range []Scenario{
		{}, {Cases: make([]Case, 101)}, {Cases: []Case{{" ", "send", Snapshot{}}}}, {Cases: []Case{{"x", "invalid", Snapshot{}}}},
		{Cases: []Case{{"x", "send", Snapshot{Blocked: true}}}}, {Cases: []Case{{"x", "connect", Snapshot{}}}},
		{Cases: []Case{{"x", "connect", Snapshot{ProgramExists: b(true), TableUsed: n(5), TableCapacity: n(4)}}}},
		{Cases: []Case{{"x", "send", Snapshot{ProgramExists: b(true)}}}},
		{Cases: []Case{{"x", "send", Snapshot{}}, {"x", "close", Snapshot{}}}},
	} {
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
}
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("cases.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 7 {
		t.Fatal("JSON", e)
	}
	want := []int{2, 1, 2, 2}
	for i, v := range want {
		if r.Counts[i].Cases != v {
			t.Fatal("summary", r.Counts)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "CONNECTION_TABLE_FULL") {
		t.Fatal("HTML", e)
	}
	for _, s := range []string{"null", string(data) + "{}", "{\"cases\":[],\"unknown\":true}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"table_used\": 1", "\"table_used\": -1", 1)} {
		if e = run(nil, strings.NewReader(s), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	c := Case{"<script>alert(1)</script>", "send", Snapshot{}}
	v, _ := json.Marshal(Scenario{[]Case{c}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(v), &out); e != nil || strings.Contains(out.String(), "<script>") {
		t.Fatal("escaping", e)
	}
}
