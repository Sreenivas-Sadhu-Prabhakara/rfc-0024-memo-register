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
	for i, want := range []struct {
		steps, accepted, refused int
		final                    State
		err                      string
	}{
		{3, 3, 0, State{Paused: true, Attempts: 2}, ""},
		{5, 4, 1, State{Pending: true, Attempts: 2}, ""},
		{5, 4, 1, State{Attempts: 3}, ""},
		{0, 0, 0, State{}, `step 3 names "resume"`},
	} {
		got := r.Results[i]
		if len(got.Steps) != want.steps || got.Accepted != want.accepted || got.Refused != want.refused || got.Final != want.final {
			t.Fatalf("result %d: %+v", i, got)
		}
		if want.err == "" && got.Error != "" {
			t.Fatalf("result %d unexpected error %q", i, got.Error)
		}
		if want.err != "" && !strings.Contains(got.Error, want.err) {
			t.Fatalf("result %d error %q lacks %q", i, got.Error, want.err)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<code>cease</code>", "ACK (CEASE)", "<strong>Rejected:</strong>", "retry budget exhausted"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","events":["send"],"extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","events":["send"]}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"wrong event type", `{"cases":[{"name":"x","events":[1]}]}`},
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
		Name:   "<script>alert(1)</script>",
		Events: []string{"<img src=x onerror=1>"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || strings.Contains(out.String(), "<img") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(raw), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
}
