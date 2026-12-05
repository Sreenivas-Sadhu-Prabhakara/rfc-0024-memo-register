package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func scenario(events ...Event) Scenario { return Scenario{[]Trace{{"case", events}}} }
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestTransitionTable(t *testing.T) {
	for _, v := range []struct{ state, action, after, outcome string }{
		{"open", "send", "open", "sent"}, {"open", "block", "blocked", "applied"}, {"open", "resume", "open", "no-op"}, {"open", "close", "closed", "applied"},
		{"blocked", "send", "blocked", "rejected"}, {"blocked", "block", "blocked", "no-op"}, {"blocked", "resume", "open", "applied"}, {"blocked", "close", "closed", "applied"},
		{"closed", "send", "closed", "rejected"}, {"closed", "block", "closed", "rejected"}, {"closed", "resume", "closed", "rejected"}, {"closed", "close", "closed", "no-op"},
	} {
		var events []Event
		if v.state == "blocked" {
			events = append(events, Event{Action: "block"})
		}
		if v.state == "closed" {
			events = append(events, Event{Action: "close"})
		}
		e := Event{Action: v.action}
		if e.Action == "send" {
			e.Bytes = 17
		}
		r := inspect(t, scenario(append(events, e)...))
		s := r.Steps[len(r.Steps)-1]
		if s.Before != v.state || s.After != v.after || s.Outcome != v.outcome || r.FinalState != v.after {
			t.Fatal(v, s)
		}
	}
}
func TestExhaustiveSixEventTraces(t *testing.T) {
	actions := []string{"send", "block", "resume", "close"}
	for n := 0; n < 4096; n++ {
		events := make([]Event, 6)
		code := n
		for i := range events {
			events[i].Action = actions[code%4]
			code /= 4
			if events[i].Action == "send" {
				events[i].Bytes = 7
			}
		}
		r := inspect(t, scenario(events...))
		closed := false
		var requested, accepted, rejected uint64
		rejections := 0
		for i, s := range r.Steps {
			if s.Action == "close" {
				closed = true
			}
			if closed && s.After != "closed" {
				t.Fatal("resurrected closed connection", n, i)
			}
			if s.Action == "send" {
				requested += 7
				if s.Before == "open" {
					if s.Outcome != "sent" {
						t.Fatal("open send rejected")
					}
					accepted += 7
				} else {
					if s.Outcome != "rejected" {
						t.Fatal("non-open send accepted")
					}
					rejected += 7
				}
			}
			if s.Outcome == "rejected" {
				rejections++
			}
		}
		if requested != r.SentBytes+r.RejectedBytes || r.SentBytes != accepted || r.RejectedBytes != rejected || r.Rejections != rejections {
			t.Fatal("accounting", n, r)
		}
	}
}
func TestTemporaryBlockAndNoBuffering(t *testing.T) {
	r := inspect(t, scenario(Event{"send", 100}, Event{Action: "block"}, Event{"send", 50}, Event{Action: "resume"}, Event{"send", 25}, Event{Action: "close"}))
	if r.SentBytes != 125 || r.RejectedBytes != 50 || r.Rejections != 1 || r.FinalState != "closed" {
		t.Fatal(r)
	}
	if r.Steps[3].Outcome != "applied" || r.Steps[3].Before != "blocked" || r.Steps[3].After != "open" {
		t.Fatal(r.Steps[3])
	}
}
func TestBoundsAndIndependentTraces(t *testing.T) {
	events := make([]Event, 200)
	for i := range events {
		events[i] = Event{"send", 1048576}
	}
	if r := inspect(t, scenario(events...)); r.SentBytes != 209715200 {
		t.Fatal(r.SentBytes)
	}
	s := Scenario{[]Trace{{"first", []Event{{Action: "close"}}}, {"second", []Event{{"send", 1}}}}}
	r, e := plan(s)
	if e != nil || r.Results[1].SentBytes != 1 || r.Results[1].FinalState != "open" {
		t.Fatal(r, e)
	}
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Traces = nil }, func(s *Scenario) { s.Traces = make([]Trace, 21) },
		func(s *Scenario) { s.Traces[0].Name = " " }, func(s *Scenario) { s.Traces[0].Name = " x" },
		func(s *Scenario) { s.Traces[0].Name = strings.Repeat("x", 101) },
		func(s *Scenario) { s.Traces = append(s.Traces, s.Traces[0]) },
		func(s *Scenario) { s.Traces[0].Events = nil }, func(s *Scenario) { s.Traces[0].Events = make([]Event, 201) },
		func(s *Scenario) { s.Traces[0].Events[0] = Event{"send", 0} },
		func(s *Scenario) { s.Traces[0].Events[0] = Event{"send", 1048577} },
		func(s *Scenario) { s.Traces[0].Events[0] = Event{"close", 1} },
		func(s *Scenario) { s.Traces[0].Events[0] = Event{Action: "guess"} },
	} {
		s := scenario(Event{"send", 1})
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid input", i)
		}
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
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 3 {
		t.Fatal(e)
	}
	want := []struct {
		state          string
		sent, rejected uint64
		violations     int
	}{{"open", 125, 50, 1}, {"closed", 10, 20, 3}, {"closed", 0, 8, 1}}
	for i, w := range want {
		v := r.Results[i]
		if v.FinalState != w.state || v.SentBytes != w.sent || v.RejectedBytes != w.rejected || v.Rejections != w.violations {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"bytes\": 100", "\"bytes\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
	s := scenario(Event{"send", 1})
	s.Traces[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("output error lost")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected argument")
	}
}
