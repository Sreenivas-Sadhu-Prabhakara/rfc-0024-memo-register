package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func scenario(cap int, events ...Event) Scenario { return Scenario{[]Trace{{"case", cap, events}}} }
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func req(id string) Event { return Event{"request", id, "peer-" + id} }
func act(a string) Event  { return Event{Action: a} }
func TestDisclosureRetainsCapacityAndSnapshot(t *testing.T) {
	r := inspect(t, scenario(1, act("listen"), req("a"), act("status"), req("b"), act("status"), act("reject"), req("c"), act("accept")))
	if r.Steps[1].Queue[0].Reported {
		t.Fatal("future disclosure mutated old snapshot")
	}
	if !r.Steps[2].Queue[0].Reported || len(r.Steps[2].Queue) != 1 || r.Steps[2].Selected != "a" {
		t.Fatal("disclosure removed request")
	}
	if r.Steps[3].Notice != "simulated ERR: request queue full" || r.Steps[4].Selected != "" || r.Steps[4].Outcome != "no unreported request" {
		t.Fatal(r.Steps)
	}
	if r.Accepted != "c" || r.ConnectedPeer != "peer-c" || strings.Join(r.ExplicitRejected, ",") != "a" || strings.Join(r.Overflow, ",") != "b" {
		t.Fatal(r)
	}
}
func TestFIFOAcceptanceAndAutoRejection(t *testing.T) {
	r := inspect(t, scenario(3, act("listen"), req("a"), req("b"), req("c"), act("status"), act("status"), act("accept"), req("d"), act("listen")))
	if r.Accepted != "a" || r.ConnectedPeer != "peer-a" || r.FinalState != "connected" || strings.Join(r.AutoRejected, ",") != "b,c,d" || len(r.Pending) != 0 {
		t.Fatal(r)
	}
	if r.Steps[6].Selected != "a" || strings.Join(r.Steps[6].Rejected, ",") != "b,c" {
		t.Fatal("accept followed disclosure cursor instead of FIFO")
	}
	if r.Steps[8].Outcome != "rejected: already connected" {
		t.Fatal(r.Steps[8])
	}
}
func TestExhaustiveFiveEventSequences(t *testing.T) {
	actions := []string{"listen", "request", "status", "accept", "reject"}
	for capacity := 1; capacity <= 3; capacity++ {
		for n := 0; n < 3125; n++ {
			events := make([]Event, 5)
			code := n
			requested := map[string]bool{}
			for i := range events {
				events[i] = act(actions[code%5])
				code /= 5
				if events[i].Action == "request" {
					events[i] = req(fmt.Sprintf("r%d", i))
					requested[events[i].ID] = true
				}
			}
			r := inspect(t, scenario(capacity, events...))
			seen := map[string]bool{}
			add := func(id string) {
				if !requested[id] || seen[id] {
					t.Fatal("unknown/double disposition", capacity, n, id)
				}
				seen[id] = true
			}
			if r.Accepted != "" {
				add(r.Accepted)
			}
			for _, ids := range [][]string{r.AutoRejected, r.ExplicitRejected, r.Overflow} {
				for _, id := range ids {
					add(id)
				}
			}
			for _, p := range r.Pending {
				add(p.ID)
			}
			if len(seen) != len(requested) {
				t.Fatal("request lost", capacity, n, r)
			}
			for _, s := range r.Steps {
				if len(s.Queue) > capacity {
					t.Fatal("capacity exceeded")
				}
				if s.State != "open" && len(s.Queue) > 0 {
					t.Fatal("queue on non-open socket")
				}
				for j := 1; j < len(s.Queue); j++ {
					if s.Queue[j-1].ID >= s.Queue[j].ID {
						t.Fatal("FIFO order changed")
					}
				}
				if s.Action == "status" && s.Selected != "" {
					found := false
					for _, p := range s.Queue {
						if p.ID == s.Selected && p.Reported {
							found = true
						}
					}
					if !found {
						t.Fatal("disclosed request not retained")
					}
				}
			}
		}
	}
}
func TestBoundsAndTraceIndependence(t *testing.T) {
	events := []Event{act("listen")}
	for i := 0; i < 65; i++ {
		events = append(events, req(fmt.Sprint(i)))
	}
	r := inspect(t, scenario(64, events...))
	if len(r.Pending) != 64 || len(r.Overflow) != 1 || r.Overflow[0] != "64" {
		t.Fatal("max capacity", r)
	}
	s := Scenario{[]Trace{{"first", 1, []Event{act("listen"), req("a"), act("accept")}}, {"second", 1, []Event{req("a")}}}}
	report, e := plan(s)
	if e != nil || report.Results[1].FinalState != "inactive" || strings.Join(report.Results[1].AutoRejected, ",") != "a" {
		t.Fatal(report, e)
	}
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Traces = nil }, func(s *Scenario) { s.Traces = make([]Trace, 21) },
		func(s *Scenario) { s.Traces[0].Name = " " }, func(s *Scenario) { s.Traces[0].Name = " x" },
		func(s *Scenario) { s.Traces = append(s.Traces, s.Traces[0]) },
		func(s *Scenario) { s.Traces[0].Capacity = 0 }, func(s *Scenario) { s.Traces[0].Capacity = 65 },
		func(s *Scenario) { s.Traces[0].Events = nil }, func(s *Scenario) { s.Traces[0].Events = make([]Event, 201) },
		func(s *Scenario) { s.Traces[0].Events = []Event{act("guess")} },
		func(s *Scenario) { s.Traces[0].Events = []Event{req("a"), req("a")} },
		func(s *Scenario) { s.Traces[0].Events = []Event{{Action: "request", ID: "a"}} },
		func(s *Scenario) { s.Traces[0].Events = []Event{{Action: "status", Peer: "x"}} },
	} {
		s := scenario(1, act("listen"))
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
	a := r.Results[0]
	if len(a.Steps) != 10 || a.Accepted != "r2" || strings.Join(a.AutoRejected, ",") != "r4" || strings.Join(a.ExplicitRejected, ",") != "r1" || strings.Join(a.Overflow, ",") != "r3" {
		t.Fatal(a)
	}
	if b := r.Results[1]; b.Accepted != "a" || strings.Join(b.AutoRejected, ",") != "b,c" {
		t.Fatal(b)
	}
	if c := r.Results[2]; c.FinalState != "open" || strings.Join(c.AutoRejected, ",") != "cold" {
		t.Fatal(c)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"capacity\": 2", "\"capacity\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := scenario(1, act("listen"), req("<script>alert(1)</script>"))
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
		t.Fatal("unexpected arg")
	}
}
