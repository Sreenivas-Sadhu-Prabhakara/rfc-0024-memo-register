package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCLIOnCommittedSample(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 4 {
		t.Fatalf("want 4 results, got %d", len(r.Results))
	}
	for i, want := range []Result{
		{Builder: "team-a", Reviewer: "team-b", Passed: true, Independent: true, Accepted: true},
		{Builder: "UCLA - CCN", Reviewer: "UCLA - CCN", Passed: true},
		{Builder: "SDC", Reviewer: "MITRE", Independent: true},
		{Builder: "Raytheon", Passed: true, Error: "missing identity"},
	} {
		got := r.Results[i]
		if got.Builder != want.Builder || got.Reviewer != want.Reviewer || got.Passed != want.Passed ||
			got.Independent != want.Independent || got.Accepted != want.Accepted || got.Error != want.Error {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Counted as independent test evidence") ||
		!strings.Contains(out.String(), "<strong>Rejected:</strong> missing identity") {
		t.Fatal("HTML report missing verdict or rejection rendering")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"entries":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","builder":"a","reviewer":"b","extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","builder":"a","reviewer":"b"}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"wrong type for passed", `{"cases":[{"name":"x","builder":"a","reviewer":"b","passed":"yes"}]}`},
		{"oversized input", strings.Repeat(" ", 65537)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := run(nil, strings.NewReader(tc.input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	if err := run([]string{"unexpected"}, strings.NewReader("{}"), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
}

func TestCLIEscapesAndReportsOutputErrors(t *testing.T) {
	raw, err := json.Marshal(Scenario{Cases: []Case{{
		Name:     "<script>alert(1)</script>",
		Evidence: Evidence{`<img src=x onerror=1>`, "b", true},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || strings.Contains(out.String(), "<img") ||
		!strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(raw), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
}
