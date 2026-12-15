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
		label, socket, err string
		entries            int
	}{
		{label: "bank-api", socket: "sandbox-endpoint", entries: 1},
		{label: "GROSSMAN/ALPHA", socket: "socket-45", entries: 3},
		{label: "lp", err: "no socket number was returned: unresolved name", entries: 2},
		{label: "TECO", err: "no socket number was returned: unresolved name", entries: 2},
	} {
		got := r.Results[i]
		if got.Label != want.label || got.Socket != want.socket || got.Error != want.err || len(got.Directory) != want.entries {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<code>sandbox-endpoint</code>") ||
		!strings.Contains(out.String(), "<strong>Rejected:</strong> no socket number was returned: unresolved name") {
		t.Fatal("HTML report missing the resolved socket or the rejection rendering")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","label":"LP","extra":1}]}`},
		{"wrong directory type", `{"cases":[{"name":"x","label":"LP","directory":["LP"]}]}`},
		{"wrong socket type", `{"cases":[{"name":"x","label":"LP","directory":{"LP":21}}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","label":"LP"}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"blank case name", `{"cases":[{"name":"","label":"LP"}]}`},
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
		Name:      "<script>alert(1)</script>",
		Label:     `<img src=x onerror=1>`,
		Directory: map[string]string{`<img src=x onerror=1>`: `<svg onload=1>`},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || strings.Contains(out.String(), "<img") ||
		strings.Contains(out.String(), "<svg") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(raw), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
}
