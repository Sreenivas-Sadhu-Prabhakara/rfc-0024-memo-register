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
		matched   bool
		delivered string
		bytes     int
		rejected  bool
	}{
		{true, "ok", 2, false},
		{false, "", 5, false},
		{false, "", 9, false},
		{false, "", 11, true},
	} {
		got := r.Results[i]
		if got.Matched != want.matched || got.Bytes != want.bytes || (got.Error != "") != want.rejected {
			t.Fatalf("result %d: %+v", i, got)
		}
		if want.delivered == "" {
			if got.Delivered != nil {
				t.Fatalf("result %d delivered %q unexpectedly", i, *got.Delivered)
			}
		} else if got.Delivered == nil || *got.Delivered != want.delivered {
			t.Fatalf("result %d delivered %v, want %q", i, got.Delivered, want.delivered)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		"obsoleted by <a href=\"https://www.rfc-editor.org/rfc/rfc62.txt\">RFC 62</a>",
		"Delivered to the receiving process: <code>ok</code>",
		"<strong>Rejected:</strong>",
		"<td>(none)</td>",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report is missing %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","sender":{"send_port":"s","extra":1}}]}`},
		{"trailing JSON", `{"cases":[{"name":"x"}]}{}`},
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
		Sender:   Pair{Send: "<img src=x onerror=1>", Receive: "r"},
		Receiver: Pair{Send: "<img src=x onerror=1>", Receive: "r"},
		Payload:  "<b>payload</b>",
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
