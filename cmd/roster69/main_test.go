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
		size    int
		updated []string
		err     string
	}{
		{2, []string{"team-c", "team-b"}, ""},
		{5, []string{"ops-east", "ops-west", "records-archive", "audit", "billing"}, ""},
		{3, nil, "replacement already exists"},
		{3, nil, "duplicate old entry"},
	} {
		got := r.Results[i]
		if got.Size != want.size || got.Error != want.err || len(got.Updated) != len(want.updated) {
			t.Fatalf("result %d: %+v", i, got)
		}
		for j, entry := range want.updated {
			if got.Updated[j] != entry {
				t.Fatalf("result %d position %d is %q, want %q", i, j+1, got.Updated[j], entry)
			}
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<ins>team-c</ins>") || !strings.Contains(out.String(), "<strong>Refused:</strong> duplicate old entry") {
		t.Fatal("HTML report missing the replacement or the refusal")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","roster":["a"],"delete":"a","add":"b","extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","roster":["a"],"delete":"a","add":"b"}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"wrong roster type", `{"cases":[{"name":"x","roster":"a"}]}`},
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
		Roster: []string{`<img src=x onerror=1>`},
		Delete: `<img src=x onerror=1>`,
		Add:    `<b>bold</b>`,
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
