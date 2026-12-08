package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func scenario(cap, initial uint32, slots ...Slot) Scenario {
	return Scenario{[]Trace{{"case", cap, initial, slots}}}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestServiceBeforeArrivalsAndNoBanking(t *testing.T) {
	r := inspect(t, scenario(1, 0, Slot{1, 100}, Slot{0, 0}, Slot{0, 1}))
	if r.Steps[0].Drained != 0 || r.Steps[0].After != 1 || r.Steps[1].After != 1 || r.WaitSamples != 1 || r.WaitSum != 2 {
		t.Fatal(r)
	}
	r = inspect(t, scenario(2, 2, Slot{2, 1}))
	if r.Steps[0].Headroom != 1 || r.Admitted != 1 || r.Discarded != 1 || r.Remaining != 2 || r.WaitSamples != 0 {
		t.Fatal(r)
	}
}
func TestFIFOWaitAndUnknownInitialAge(t *testing.T) {
	r := inspect(t, scenario(3, 1, Slot{2, 0}, Slot{0, 2}, Slot{0, 1}))
	if r.Drained != 3 || r.WaitSamples != 2 || r.WaitSum != 3 || r.MeanWait == nil || *r.MeanWait != 1.5 || r.MaxWait == nil || *r.MaxWait != 2 {
		t.Fatal(r)
	}
	r = inspect(t, scenario(2, 1, Slot{0, 1}))
	if r.MeanWait != nil || r.MaxWait != nil || r.MeanText() != "unavailable" {
		t.Fatal("invented initial age", r)
	}
	r = inspect(t, scenario(1, 0, Slot{2, 0}))
	if r.WaitSamples != 0 || r.MeanWait != nil || r.Remaining != 1 || r.Discarded != 1 {
		t.Fatal("included discarded/pending in latency", r)
	}
}
func TestExhaustiveTwoSlotAccounting(t *testing.T) {
	for capacity := uint32(1); capacity <= 4; capacity++ {
		for initial := uint32(0); initial <= capacity; initial++ {
			for n := 0; n < 256; n++ {
				slots := []Slot{{uint32(n % 4), uint32(n / 4 % 4)}, {uint32(n / 16 % 4), uint32(n / 64 % 4)}}
				r := inspect(t, scenario(capacity, initial, slots...))
				if uint64(initial)+r.Offered != r.Drained+uint64(r.Remaining)+r.Discarded || r.Offered != r.Admitted+r.Discarded || r.Peak > capacity {
					t.Fatal("conservation", r)
				}
				q := initial
				for _, s := range r.Steps {
					used := s.Service
					if used > q {
						used = q
					}
					free := capacity - (q - used)
					admitted := s.Arrivals
					if admitted > free {
						admitted = free
					}
					q = q - used + admitted
					if s.Before > capacity || s.Headroom != free || s.Admitted != admitted || s.Drained != used || s.After != q || s.Discarded != s.Arrivals-admitted {
						t.Fatal("slot accounting", s)
					}
				}
				oldDrained := r.Drained
				if oldDrained > uint64(initial) {
					oldDrained = uint64(initial)
				}
				if r.WaitSamples != r.Drained-oldDrained || r.WaitSum < r.WaitSamples {
					t.Fatal("FIFO latency sample accounting", r)
				}
				if r.WaitSamples == 0 && (r.MeanWait != nil || r.MaxWait != nil) {
					t.Fatal("invented wait")
				}
			}
		}
	}
}
func TestLimitsAndIndependence(t *testing.T) {
	slots := make([]Slot, 200)
	for i := range slots {
		slots[i] = Slot{100000, 100000}
	}
	r := inspect(t, scenario(1000, 1000, slots...))
	if r.Offered != 20000000 || r.Admitted != 200000 || r.Discarded != 19800000 || r.Drained != 200000 || r.Remaining != 1000 {
		t.Fatal(r)
	}
	s := scenario(1, 0, Slot{1, 0})
	s.Traces = append(s.Traces, Trace{"second", 1, 0, []Slot{{0, 1}}})
	report, e := plan(s)
	if e != nil || report.Results[1].Drained != 0 || report.Results[1].Remaining != 0 {
		t.Fatal(report, e)
	}
	for i, change := range []func(*Scenario){
		func(s *Scenario) { s.Traces = nil }, func(s *Scenario) { s.Traces = make([]Trace, 21) },
		func(s *Scenario) { s.Traces[0].Name = " " }, func(s *Scenario) { s.Traces[0].Name = " x" },
		func(s *Scenario) { s.Traces = append(s.Traces, s.Traces[0]) },
		func(s *Scenario) { s.Traces[0].Capacity = 0 }, func(s *Scenario) { s.Traces[0].Capacity = 1001 }, func(s *Scenario) { s.Traces[0].Initial = 2 },
		func(s *Scenario) { s.Traces[0].Slots = nil }, func(s *Scenario) { s.Traces[0].Slots = make([]Slot, 201) },
		func(s *Scenario) { s.Traces[0].Slots[0].Arrivals = 100001 }, func(s *Scenario) { s.Traces[0].Slots[0].Service = 100001 },
	} {
		s := scenario(1, 0, Slot{})
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid config", i)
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
	for i, w := range []struct {
		offered, drained, discarded, samples, sum uint64
		max                                       uint64
	}{{6, 6, 0, 6, 6, 1}, {6, 3, 3, 3, 4, 2}, {3, 3, 2, 1, 2, 2}} {
		v := r.Results[i]
		if v.Offered != w.offered || v.Drained != w.drained || v.Discarded != w.discarded || v.WaitSamples != w.samples || v.WaitSum != w.sum || v.MaxWait == nil || *v.MaxWait != w.max || v.MeanWait == nil || math.Abs(*v.MeanWait-float64(w.sum)/float64(w.samples)) > 1e-12 {
			t.Fatal(v)
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "Mean ticks: 1.333") {
		t.Fatal("HTML wait formatting", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":1}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"capacity\": 3", "\"capacity\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := scenario(1, 0, Slot{})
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
		t.Fatal(fmt.Sprint("unexpected arg accepted"))
	}
}
