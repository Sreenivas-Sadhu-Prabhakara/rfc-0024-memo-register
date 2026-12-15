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
		offered, reordered, dispatched int
		first, err                     string
	}{
		{5, 3, 5, "h1", ""},
		{4, 4, 4, "imp-nop", ""},
		{8, 8, 8, "ctl-close", ""},
		{3, 0, 0, "", "unknown class"},
	} {
		got := r.Results[i]
		if got.Offered != want.offered || got.Reordered != want.reordered || len(got.Dispatched) != want.dispatched || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
		if want.first != "" && got.Dispatched[0].ID != want.first {
			t.Fatalf("result %d first dispatch %q, want %q", i, got.Dispatched[0].ID, want.first)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<code>HIQ</code>") || !strings.Contains(out.String(), "<strong>Rejected:</strong> unknown class") {
		t.Fatal("HTML report missing queue or rejection rendering")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","messages":[{"id":"a","class":"host","extra":1}]}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","messages":[]}]}{}`},
		{"no cases", `{"cases":[]}`},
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
		Messages: []Message{{`<img src=x onerror=1>`, "host"}},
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
