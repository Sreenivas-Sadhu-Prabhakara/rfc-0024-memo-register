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
	return Scenario{
		Commands:   []Command{{"Delete Statement", []string{"Delete", "Statement"}, 4, 2}},
		Speeds:     []Speed{{"thirty", 30}},
		Approaches: []Approach{{"Front End", 700, perCommand}},
	}
}

func planned(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A one-word command is accepted: recognition still saves every character of
// that word after its first, because RFC 96 says command words are only
// *usually* two. A one-character word saves nothing.
func TestCharacterEconomy(t *testing.T) {
	for _, tc := range []struct {
		label                                  string
		command                                Command
		words, full, recognised, echoed, saved int
		percent                                string
	}{
		{"two words", Command{"Delete Statement", []string{"Delete", "Statement"}, 4, 2}, 15, 21, 8, 13, 13, "61.90"},
		{"one word", Command{"Backspace", []string{"Backspace"}, 0, 1}, 9, 10, 2, 8, 8, "80.00"},
		{"zero operands", Command{"Jump Link", []string{"Jump", "Link"}, 0, 0}, 8, 8, 2, 6, 6, "75.00"},
		{"single-character words", Command{"B J", []string{"B", "J"}, 3, 1}, 2, 6, 6, 0, 0, "0.00"},
	} {
		s := base()
		s.Commands = []Command{tc.command}
		row := planned(t, s).Commands[0]
		if row.WordChars != tc.words || row.Full != tc.full || row.Recognised != tc.recognised ||
			row.Echoed != tc.echoed || row.Saved != tc.saved || row.SavedPctText() != tc.percent {
			t.Fatal(tc.label, row)
		}
		// Hand check: the saving is exactly the system's spell-out.
		if row.Saved != row.Echoed || row.Full-row.Recognised != row.WordChars-row.WordCount {
			t.Fatal("saving is not the echoed spell-out", tc.label, row)
		}
	}
	r := planned(t, base())
	if r.TotalFull != 21 || r.TotalRecognised != 8 || r.TotalSaved != 13 || r.TotalSavedPctText() != "61.90" {
		t.Fatal(r)
	}
}

func TestZeroSavingHasZeroTime(t *testing.T) {
	s := base()
	s.Commands = []Command{{"B J", []string{"B", "J"}, 3, 1}}
	s.Approaches = []Approach{{"Monitor Telnet", 90, perCharacter}}
	cell := planned(t, s).Speeds[0].Approaches[0]
	if cell.SavedMs != "0.000" || cell.Commands[0].SavedMs != "0.000" || cell.full != cell.rec {
		t.Fatal("invented a saving where typing modes coincide", cell)
	}
}

// 10 char/sec must be exactly three times 30 char/sec for the same characters,
// including character counts that are not divisible by three.
func TestTenIsExactlyThreeTimesThirty(t *testing.T) {
	s := base()
	s.Speeds = []Speed{{"ten", 10}, {"thirty", 30}}
	s.Approaches = []Approach{{"Bare line", 0, perCommand}}
	r := planned(t, s)
	slow, fast := r.Speeds[0].Approaches[0], r.Speeds[1].Approaches[0]
	if r.Unit != 30 {
		t.Fatal("timing denominator", r.Unit)
	}
	if slow.full != 3*fast.full || slow.rec != 3*fast.rec {
		t.Fatal("not an exact factor of three", slow.full, fast.full, slow.rec, fast.rec)
	}
	if slow.FullMs != "2100.000" || fast.FullMs != "700.000" || slow.RecognisedMs != "800.000" || fast.RecognisedMs != "266.666" {
		t.Fatal(slow, fast)
	}
}

// Deliberate case: at 10 char/sec the terminal hides Monitor Telnet's 90 ms per
// character, so it wins; at 30 char/sec it no longer does, and the front end's
// single parsed message per command wins instead.
func TestFastestApproachChangesWithSpeed(t *testing.T) {
	s := base()
	s.Commands = []Command{
		{"Delete Statement", []string{"Delete", "Statement"}, 4, 2},
		{"Jump Link", []string{"Jump", "Link"}, 0, 0},
	}
	s.Speeds = []Speed{{"ten", 10}, {"thirty", 30}}
	s.Approaches = []Approach{{"NLS(T) Front End", 400, perCommand}, {"Monitor Telnet", 90, perCharacter}}
	r := planned(t, s)
	for i, want := range []struct {
		fastest           string
		frontEnd, monitor string
	}{
		{"Monitor Telnet", "1200.000", "1000.000"},
		{"NLS(T) Front End", "800.000", "900.000"},
	} {
		block := r.Speeds[i]
		if len(block.Fastest) != 1 || block.Fastest[0] != want.fastest ||
			block.Approaches[0].RecognisedMs != want.frontEnd || block.Approaches[1].RecognisedMs != want.monitor {
			t.Fatal(block.Label, block.Fastest, block.Approaches[0].RecognisedMs, block.Approaches[1].RecognisedMs)
		}
	}
}

func TestTiedFastestApproachesAreBothReported(t *testing.T) {
	s := base()
	s.Speeds = []Speed{{"ten", 10}}
	s.Approaches = []Approach{{"Monitor Telnet", 90, perCharacter}, {"Front End", 100, perCommand}}
	block := planned(t, s).Speeds[0]
	if len(block.Fastest) != 2 {
		t.Fatal("hid a tie", block.Fastest, block.Approaches[0].RecognisedMs, block.Approaches[1].RecognisedMs)
	}
}

func TestRejections(t *testing.T) {
	long := strings.Repeat("x", 65)
	for label, change := range map[string]func(*Scenario){
		"no commands":         func(s *Scenario) { s.Commands = nil },
		"too many commands":   func(s *Scenario) { s.Commands = make([]Command, 101) },
		"blank command name":  func(s *Scenario) { s.Commands[0].Name = "" },
		"whitespace name":     func(s *Scenario) { s.Commands[0].Name = "   " },
		"untrimmed name":      func(s *Scenario) { s.Commands[0].Name = " Delete Statement" },
		"duplicate name":      func(s *Scenario) { s.Commands = append(s.Commands, s.Commands[0]) },
		"no command words":    func(s *Scenario) { s.Commands[0].Words = nil },
		"empty command word":  func(s *Scenario) { s.Commands[0].Words = []string{"Delete", ""} },
		"blank command word":  func(s *Scenario) { s.Commands[0].Words = []string{"Delete", " "} },
		"too many words":      func(s *Scenario) { s.Commands[0].Words = make([]string, 11) },
		"oversized word":      func(s *Scenario) { s.Commands[0].Words = []string{long} },
		"negative operands":   func(s *Scenario) { s.Commands[0].Operands = -1 },
		"negative delimiters": func(s *Scenario) { s.Commands[0].Delimiters = -1 },
		"oversized operands":  func(s *Scenario) { s.Commands[0].Operands = 1001 },
		"no speeds":           func(s *Scenario) { s.Speeds = nil },
		"zero speed":          func(s *Scenario) { s.Speeds[0].Rate = 0 },
		"negative speed":      func(s *Scenario) { s.Speeds[0].Rate = -30 },
		"oversized speed":     func(s *Scenario) { s.Speeds[0].Rate = 1001 },
		"too many speeds":     func(s *Scenario) { s.Speeds = make([]Speed, 21) },
		"blank speed label":   func(s *Scenario) { s.Speeds[0].Label = "" },
		"duplicate speed":     func(s *Scenario) { s.Speeds = append(s.Speeds, s.Speeds[0]) },
		"no common base":      func(s *Scenario) { s.Speeds = []Speed{{"a", 997}, {"b", 991}, {"c", 983}, {"d", 977}} },
		"no approaches":       func(s *Scenario) { s.Approaches = nil },
		"negative overhead":   func(s *Scenario) { s.Approaches[0].Overhead = -1 },
		"oversized overhead":  func(s *Scenario) { s.Approaches[0].Overhead = 60001 },
		"too many approaches": func(s *Scenario) { s.Approaches = make([]Approach, 21) },
		"blank approach name": func(s *Scenario) { s.Approaches[0].Name = "" },
		"duplicate approach":  func(s *Scenario) { s.Approaches = append(s.Approaches, s.Approaches[0]) },
		"unknown granularity": func(s *Scenario) { s.Approaches[0].Per = "line" },
		"missing granularity": func(s *Scenario) { s.Approaches[0].Per = "" },
	} {
		s := base()
		change(&s)
		if _, err := plan(s); err == nil {
			t.Fatal("accepted invalid scenario:", label)
		}
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("commands.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Commands) != 5 || r.TotalFull != 99 || r.TotalRecognised != 45 || r.TotalSaved != 54 ||
		r.TotalSavedPct != 5454 || r.Unit != 120 {
		t.Fatal(r.TotalFull, r.TotalRecognised, r.TotalSaved, r.TotalSavedPct, r.Unit)
	}
	for i, want := range []struct {
		rate                  int
		fastest, monitorSaved string
	}{
		{10, "Monitor Telnet", "5400.000"},
		{30, "NLS(T) Front End", "4860.000"},
		{120, "NLS(T) Front End", "4860.000"},
	} {
		block := r.Speeds[i]
		if block.Rate != want.rate || len(block.Fastest) != 1 || block.Fastest[0] != want.fastest ||
			block.Approaches[2].SavedMs != want.monitorSaved {
			t.Fatal(block.Label, block.Fastest, block.Approaches[2].SavedMs)
		}
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil ||
		!strings.Contains(out.String(), "Monitor Telnet") || !strings.Contains(out.String(), "61.90") {
		t.Fatal("HTML report", err)
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537),
		strings.Replace(string(data), `"chars_per_second": 30`, `"chars_per_second": -30`, 1)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid input")
		}
	}
	s := base()
	s.Commands[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil ||
		strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err = run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err = run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("accepted unexpected argument")
	}
}
