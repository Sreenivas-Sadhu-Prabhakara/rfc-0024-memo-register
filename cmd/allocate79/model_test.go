package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(t *testing.T, commands ...string) Result {
	t.Helper()
	r, e := plan(Scenario{[]Trace{{"case", commands}}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

func TestWalkVerdicts(t *testing.T) {
	for _, c := range []struct {
		name     string
		commands []string
		ordering string
		conforms bool
		first    int // 0 means no violation
		accepted int
		rejected int
		states   string // state after each step
		verdicts string // "a" accepted, "r" rejected
	}{
		{"RFC 66 as diagrammed", []string{"RTS", "ALL", "STR", "CLS"},
			"RFC 66 ordering", false, 2, 3, 1, "requested requested open closed", "araa"},
		{"corrected ordering", []string{"RTS", "STR", "ALL", "ALL", "CLS"},
			"Document 1 ordering", true, 0, 5, 0, "requested open open open closed", "aaaaa"},
		{"ALL after CLS", []string{"STR", "RTS", "ALL", "CLS", "ALL"},
			"other", false, 5, 4, 1, "requested open open closed closed", "aaaar"},
		{"opens correctly, STR then RTS", []string{"STR", "RTS"},
			"other", true, 0, 2, 0, "requested open", "aa"},
		{"several violations", []string{"ALL", "ALL", "RTS", "ALL"},
			"RFC 66 ordering", false, 1, 1, 3, "closed closed requested requested", "rrar"},
		{"duplicate request", []string{"RTS", "RTS", "STR", "ALL"},
			"Document 1 ordering", false, 2, 3, 1, "requested requested open open", "araa"},
		{"CLS on a closed connection", []string{"CLS"},
			"other", false, 1, 0, 1, "closed", "r"},
	} {
		r := one(t, c.commands...)
		if r.Ordering != c.ordering || r.Conforms != c.conforms || r.Accepted != c.accepted || r.Rejected != c.rejected {
			t.Fatalf("%s: %+v", c.name, r)
		}
		if c.first == 0 {
			if r.FirstViolation != nil || r.FirstViolationText() != "none" {
				t.Fatalf("%s: unexpected first violation %v", c.name, r.FirstViolation)
			}
		} else if r.FirstViolation == nil || *r.FirstViolation != c.first {
			t.Fatalf("%s: first violation %v, want %d", c.name, r.FirstViolation, c.first)
		}
		states, verdicts := strings.Fields(c.states), ""
		if len(r.Steps) != len(c.commands) || len(states) != len(c.commands) {
			t.Fatalf("%s: step count %d", c.name, len(r.Steps))
		}
		for i, s := range r.Steps {
			want := closed
			if i > 0 {
				want = states[i-1]
			}
			if s.Index != i+1 || s.Command != c.commands[i] || s.Before != want || s.After != states[i] {
				t.Fatalf("%s: step %+v", c.name, s)
			}
			if s.Accepted != (s.Verdict == "accepted") || s.Reason == "" {
				t.Fatalf("%s: verdict/reason %+v", c.name, s)
			}
			verdicts += map[bool]string{true: "a", false: "r"}[s.Accepted]
		}
		if verdicts != c.verdicts {
			t.Fatalf("%s: verdicts %q, want %q", c.name, verdicts, c.verdicts)
		}
	}
}

func TestAllBeforeOpenCitesDocument1(t *testing.T) {
	r := one(t, "RTS", "ALL")
	reason := r.Steps[1].Reason
	if !strings.Contains(reason, "Protocol Document 1") || !strings.Contains(reason, "RFC 79") || !strings.Contains(reason, "requested") {
		t.Fatal(reason)
	}
	if ok := one(t, "RTS", "STR", "ALL").Steps[2].Reason; !strings.Contains(ok, "Protocol Document 1") {
		t.Fatal(ok)
	}
}

func TestInvalidScenarios(t *testing.T) {
	for _, c := range []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{"no traces", Scenario{}, "at least one trace"},
		{"too many traces", Scenario{make([]Trace, 21)}, "at most 20 traces"},
		{"no steps", Scenario{[]Trace{{"case", nil}}}, "no commands"},
		{"empty name", Scenario{[]Trace{{"", []string{"RTS"}}}}, "must not be blank"},
		{"blank name", Scenario{[]Trace{{"   ", []string{"RTS"}}}}, "must not be blank"},
		{"unknown command", Scenario{[]Trace{{"case", []string{"RTS", "NOP"}}}}, "unknown command \"NOP\", expected one of RTS, STR, ALL, CLS"},
	} {
		r, e := plan(c.scenario)
		if e == nil {
			t.Fatalf("%s: accepted %+v", c.name, r)
		}
		if !strings.Contains(e.Error(), c.want) {
			t.Fatalf("%s: %v, want %q", c.name, e, c.want)
		}
	}
}

func TestIndependentTraces(t *testing.T) {
	r, e := plan(Scenario{[]Trace{{"first", []string{"RTS", "ALL"}}, {"second", []string{"RTS", "STR", "ALL"}}}})
	if e != nil || len(r.Results) != 2 {
		t.Fatal(r, e)
	}
	if r.Results[0].Conforms || !r.Results[1].Conforms {
		t.Fatal("state leaked between traces", r)
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("traces.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 4 {
		t.Fatal(e, len(r.Results))
	}
	for i, w := range []struct {
		ordering string
		conforms bool
		rejected int
	}{{"RFC 66 ordering", false, 1}, {"Document 1 ordering", true, 0}, {"other", false, 1}, {"other", false, 2}} {
		if v := r.Results[i]; v.Ordering != w.ordering || v.Conforms != w.conforms || v.Rejected != w.rejected {
			t.Fatalf("%+v", v)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "First violation step: 2") {
		t.Fatal("HTML summary", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), "{\"traces\":[{\"name\":\"x\",\"commands\":[\"NOP\"]}]}"} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	raw, _ := json.Marshal(Scenario{[]Trace{{"<script>alert(1)</script>", []string{"RTS"}}}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>alert") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected arg accepted")
	}
}
