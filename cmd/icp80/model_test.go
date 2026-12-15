package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"strings"
	"testing"
)

const restated = "rfc66-restated"
const variant = "rfc80-variant"

func scenario(v string, us, serv, ss uint64, messages ...string) Scenario {
	return Scenario{[]Trace{{"case", v, us, serv, ss, messages}}}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

func TestConformingTraces(t *testing.T) {
	r := inspect(t, scenario(restated, 256, 0, 1024, sequences[restated]...))
	if r.Verdict != "conforms" || len(r.Violations) != 0 || !r.SSEven || !r.Logger ||
		r.UserPair != "256 and 257" || r.ServerPair != "1024 and 1025" ||
		r.ActualText() != "RTS STR ALL SS CLS STR RTS STR RTS" || len(r.Steps) != 9 {
		t.Fatal(r)
	}
	if r.Steps[1].Message != "STR" || r.Steps[1].Established || r.Steps[1].State() != "not yet established" ||
		r.Steps[1].Note != "completes the connection to socket 1 in the serving host" ||
		!r.Steps[2].Established || r.Steps[2].State() != "established" || r.Steps[2].Note != "" {
		t.Fatal("establishment tracking", r.Steps)
	}
	r = inspect(t, scenario(variant, 300, 5, 2048, sequences[variant]...))
	if r.Verdict != "conforms" || len(r.Violations) != 0 || r.Logger || len(r.Steps) != 7 ||
		r.ExpectedText() != "RTS STR CLS STR RTS STR RTS" {
		t.Fatal(r)
	}
}

func TestLoggerSpecialCaseIsNotAViolation(t *testing.T) {
	r := inspect(t, scenario(variant, 300, 0, 2048, sequences[variant]...))
	if !r.Logger || r.Verdict != "conforms" || len(r.Violations) != 0 {
		t.Fatal("SERV = 0 must be flagged, not rejected", r)
	}
	if inspect(t, scenario(variant, 300, 1, 2048, sequences[variant]...)).Logger {
		t.Fatal("SERV = 1 is not the logger")
	}
}

func TestSocketRules(t *testing.T) {
	r := inspect(t, scenario(variant, 300, 5, 2049, sequences[variant]...))
	if r.Verdict != "rejected" || len(r.Violations) != 1 || r.SSEven ||
		r.Violations[0] != "SS = 2049 is odd; RFC 80 requires exactly an even 32 bit number" {
		t.Fatal("odd SS", r)
	}
	// MaxUint32 is itself odd, so a boundary SS trips both the parity and the successor rule.
	r = inspect(t, scenario(variant, 300, 5, math.MaxUint32, sequences[variant]...))
	if len(r.Violations) != 2 || r.ServerPair != "4294967295 and 4294967296 (outside the 32-bit socket space)" ||
		r.Violations[1] != "SS = 4294967295 leaves no room for SS + 1 inside the 32-bit socket space" {
		t.Fatal("SS + 1 overflow", r)
	}
	r = inspect(t, scenario(variant, math.MaxUint32, 5, 2048, sequences[variant]...))
	if len(r.Violations) != 1 || r.UserPair != "4294967295 and 4294967296 (outside the 32-bit socket space)" ||
		r.Violations[0] != "US = 4294967295 leaves no room for US + 1 inside the 32-bit socket space" {
		t.Fatal("US + 1 overflow", r)
	}
	r = inspect(t, scenario(variant, 4294967294, 5, 4294967294, sequences[variant]...))
	if len(r.Violations) != 1 || !strings.HasPrefix(r.Violations[0], "reserved pairs collide") {
		t.Fatal("even boundary SS must only collide", r)
	}
	for _, c := range []struct {
		us, ss   uint64
		collides bool
	}{{1024, 1024, true}, {1025, 1024, true}, {1026, 1024, false}, {1022, 1024, false}, {1023, 1024, true}} {
		r := inspect(t, scenario(variant, c.us, 5, c.ss, sequences[variant]...))
		collided := strings.Contains(strings.Join(r.Violations, "|"), "reserved pairs collide")
		if collided != c.collides {
			t.Fatal("collision detection", c, r.Violations)
		}
	}
	r = inspect(t, scenario(variant, 1024, 5, 1024, sequences[variant]...))
	if r.Violations[0] != "reserved pairs collide: user pair 1024 and 1025 overlaps server pair 1024 and 1025" {
		t.Fatal(r.Violations)
	}
}

func TestVariantRejectsDeletedSteps(t *testing.T) {
	r := inspect(t, scenario(variant, 300, 5, 2048, sequences[restated]...))
	if r.Verdict != "rejected" || len(r.Violations) != 3 ||
		r.Violations[0] != "ALL at position 3 is restatement step 3, which the RFC 80 variant deletes" ||
		r.Violations[1] != "SS at position 4 is restatement step 4, which the RFC 80 variant deletes" ||
		!strings.HasPrefix(r.Violations[2], "declared variant rfc80-variant expects") {
		t.Fatal(r.Violations)
	}
	if r.Steps[2].Note != "RFC 66 step 3, deleted by the RFC 80 variant" || r.Steps[3].Note != "RFC 66 step 4, deleted by the RFC 80 variant" {
		t.Fatal("deleted-step notes", r.Steps)
	}
	// The same nine messages are correct when the trace declares the restatement.
	if inspect(t, scenario(restated, 300, 5, 2048, sequences[restated]...)).Verdict != "conforms" {
		t.Fatal("restatement rejected its own sequence")
	}
}

func TestPrematureAllocate(t *testing.T) {
	r := inspect(t, scenario(restated, 256, 0, 1024, "RTS", "ALL", "STR", "SS", "CLS", "STR", "RTS", "STR", "RTS"))
	if r.Verdict != "rejected" || len(r.Violations) != 2 ||
		r.Violations[0] != "ALL at position 2 is sent before the connection is established, the technical error RFC 80 reports in RFC 66" ||
		!strings.HasPrefix(r.Violations[1], "declared variant rfc66-restated expects") {
		t.Fatal(r.Violations)
	}
	if r.Steps[1].Note != "sent before the connection is established" || r.Steps[1].Established {
		t.Fatal("premature ALL note", r.Steps[1])
	}
	// An ALL with no STR anywhere is still premature.
	r = inspect(t, scenario(restated, 256, 0, 1024, "ALL"))
	if len(r.Violations) != 2 || !strings.Contains(r.Violations[0], "before the connection is established") {
		t.Fatal(r.Violations)
	}
}

func TestRejectedInput(t *testing.T) {
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Traces = nil },
		func(s *Scenario) { s.Traces = make([]Trace, 21) },
		func(s *Scenario) { s.Traces[0].Name = "" },
		func(s *Scenario) { s.Traces[0].Name = " " },
		func(s *Scenario) { s.Traces[0].Name = " x" },
		func(s *Scenario) { s.Traces[0].Name = strings.Repeat("x", 101) },
		func(s *Scenario) { s.Traces = append(s.Traces, s.Traces[0]) },
		func(s *Scenario) { s.Traces[0].Variant = "" },
		func(s *Scenario) { s.Traces[0].Variant = "rfc66" },
		func(s *Scenario) { s.Traces[0].Messages = nil },
		func(s *Scenario) { s.Traces[0].Messages = make([]string, 41) },
		func(s *Scenario) { s.Traces[0].Messages = []string{"INIT"} },
		func(s *Scenario) { s.Traces[0].Messages = []string{"rts"} },
		func(s *Scenario) { s.Traces[0].US = math.MaxUint32 + 1 },
		func(s *Scenario) { s.Traces[0].Serv = math.MaxUint32 + 1 },
		func(s *Scenario) { s.Traces[0].SS = math.MaxUint32 + 1 },
	} {
		s := scenario(variant, 300, 5, 2048, sequences[variant]...)
		change(&s)
		report, e := plan(s)
		if e == nil {
			t.Fatal("accepted invalid input", i)
		}
		if len(report.Results) != 0 {
			t.Fatal("returned results with an error", i)
		}
	}
	s := scenario(variant, 300, 5, 2048, sequences[variant]...)
	s.Traces[0].Variant = "rfc67"
	if _, e := plan(s); e == nil || !strings.Contains(e.Error(), "accepted: rfc66-restated, rfc80-variant") {
		t.Fatal("variant error must list the accepted names", e)
	}
	s = scenario(variant, 300, 5, 2048, "RTS", "NOP")
	if _, e := plan(s); e == nil || !strings.Contains(e.Error(), `unknown message "NOP" at position 2; accepted: ALL, CLS, RTS, SS, STR`) {
		t.Fatal("message error must list the accepted names", e)
	}
	s = scenario(variant, math.MaxUint32+1, 5, 2048, sequences[variant]...)
	if _, e := plan(s); e == nil || !strings.Contains(e.Error(), "us = 4294967296 does not fit an unsigned 32-bit number") {
		t.Fatal(e)
	}
}

func TestTraceIndependence(t *testing.T) {
	s := scenario(restated, 256, 0, 1024, sequences[restated]...)
	s.Traces = append(s.Traces, Trace{"second", variant, 300, 5, 2049, sequences[variant]})
	r, e := plan(s)
	if e != nil || len(r.Results) != 2 || r.Results[0].Verdict != "conforms" || r.Results[1].Verdict != "rejected" {
		t.Fatal(r, e)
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
		verdict    string
		violations int
		logger     bool
		steps      int
	}{{"conforms", 0, true, 9}, {"conforms", 0, false, 7}, {"rejected", 1, false, 7}, {"rejected", 2, true, 9}} {
		v := r.Results[i]
		if v.Verdict != w.verdict || len(v.Violations) != w.violations || v.Logger != w.logger || len(v.Steps) != w.steps {
			t.Fatal(i, v)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil ||
		!strings.Contains(out.String(), "obsoleted by RFC 123") ||
		!strings.Contains(out.String(), "SS = 2049 is odd") {
		t.Fatal("HTML report content", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"ss\": 1024", "\"ss\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := scenario(variant, 300, 5, 2048, sequences[variant]...)
	s.Traces[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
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
