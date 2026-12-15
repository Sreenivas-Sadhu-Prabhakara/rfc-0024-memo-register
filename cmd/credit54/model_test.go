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

func one(name string, ops ...Op) Scenario { return Scenario{[]Case{{name, ops}}} }

func TestCounterOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		ops                     []Op
		after                   []uint64
		refusals                []string
		allocated, sent, credit uint64
		refused                 int
	}{
		{
			name:      "the formerly hardcoded case",
			ops:       []Op{{"grant", 128}, {"send", 96}},
			after:     []uint64{128, 32},
			refusals:  []string{"", ""},
			allocated: 128, sent: 96, credit: 32,
		},
		{
			name:     "a send before any allocation is refused",
			ops:      []Op{{"send", 1}},
			after:    []uint64{0},
			refusals: []string{"insufficient credit"},
			refused:  1,
		},
		{
			name:      "over-credit send leaves the counter unchanged, exact depletion empties it",
			ops:       []Op{{"grant", 128}, {"send", 129}, {"send", 128}},
			after:     []uint64{128, 128, 0},
			refusals:  []string{"", "insufficient credit", ""},
			allocated: 128, sent: 128, credit: 0, refused: 1,
		},
		{
			name:      "an allocation past the ceiling leaves the counter unchanged",
			ops:       []Op{{"grant", math.MaxUint64}, {"grant", 1}, {"send", math.MaxUint64}},
			after:     []uint64{math.MaxUint64, math.MaxUint64, 0},
			refusals:  []string{"", "overflow", ""},
			allocated: math.MaxUint64, sent: math.MaxUint64, credit: 0, refused: 1,
		},
		{
			name:      "a zero-bit grant and send are both accepted",
			ops:       []Op{{"grant", 0}, {"send", 0}},
			after:     []uint64{0, 0},
			refusals:  []string{"", ""},
			allocated: 0, sent: 0, credit: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := plan(one(tc.name, tc.ops...))
			if err != nil {
				t.Fatal(err)
			}
			got := report.Results[0]
			if got.Allocated != tc.allocated || got.Sent != tc.sent || got.Credit != tc.credit || got.Refused != tc.refused {
				t.Fatalf("totals: %+v", got)
			}
			if got.Allocated != got.Sent+got.Credit {
				t.Fatalf("allocated != sent + remaining: %+v", got)
			}
			if len(got.Steps) != len(tc.ops) {
				t.Fatalf("steps: %+v", got.Steps)
			}
			before := uint64(0)
			for i, s := range got.Steps {
				if s.Index != i+1 || s.Kind != tc.ops[i].Kind || s.Bits != tc.ops[i].Bits ||
					s.Before != before || s.After != tc.after[i] || s.Refused != tc.refusals[i] {
					t.Fatalf("step %d: %+v", i+1, s)
				}
				before = s.After
			}
		})
	}
}

func TestCasesAreIndependent(t *testing.T) {
	report, err := plan(Scenario{[]Case{
		{"first", []Op{{"grant", 64}}},
		{"second", []Op{{"send", 1}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Results[0].Credit != 64 || report.Results[1].Credit != 0 || report.Results[1].Refused != 1 {
		t.Fatal(report)
	}
}

func TestRejectedInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Scenario
	}{
		{"no cases", Scenario{}},
		{"empty case list", Scenario{[]Case{}}},
		{"too many cases", Scenario{make([]Case, 21)}},
		{"blank case name", one("", Op{"grant", 1})},
		{"whitespace case name", one(" ", Op{"grant", 1})},
		{"untrimmed case name", one(" x", Op{"grant", 1})},
		{"over-long case name", one(strings.Repeat("x", 101), Op{"grant", 1})},
		{"duplicate case names", Scenario{[]Case{{"x", []Op{{"grant", 1}}}, {"x", []Op{{"grant", 1}}}}}},
		{"no operations", one("x")},
		{"too many operations", Scenario{[]Case{{"x", make([]Op, 201)}}}},
		{"unknown operation kind", one("x", Op{"allocate", 1})},
		{"empty operation kind", one("x", Op{"", 1})},
	} {
		if _, err := plan(tc.in); err == nil {
			t.Fatalf("accepted invalid input: %s", tc.name)
		}
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err = json.Unmarshal(out.Bytes(), &report); err != nil || len(report.Results) != 3 {
		t.Fatal(err, out.String())
	}
	for i, want := range []struct {
		allocated, sent, credit uint64
		refused, steps          int
	}{
		{128, 96, 32, 0, 2},
		{128, 128, 0, 2, 4},
		{math.MaxUint64, math.MaxUint64, 0, 1, 3},
	} {
		got := report.Results[i]
		if got.Allocated != want.allocated || got.Sent != want.sent || got.Credit != want.credit ||
			got.Refused != want.refused || len(got.Steps) != want.steps {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<title>RFC 54 &middot; Receiver-advertised bit credit</title>",
		"Receiver allocates 128 bits, sender spends 96",
		"refused: insufficient credit",
		"refused: overflow",
		"Credit remaining: 32 bits",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}

	for _, bad := range []string{
		"null",
		string(data) + "{}",
		`{"unknown":1}`,
		`{"cases":[{"name":"x","ops":[{"kind":"send","bits":-1}]}]}`,
		`{"cases":[{"name":"x","ops":[{"kind":"burn","bits":1}]}]}`,
		strings.Repeat(" ", 65537),
	} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid input: %.40s", bad)
		}
	}

	raw, _ := json.Marshal(one("<script>alert(1)</script>", Op{"grant", 1}))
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
		t.Fatal("unexpected argument accepted")
	}
}
