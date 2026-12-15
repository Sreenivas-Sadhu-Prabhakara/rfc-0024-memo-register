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
		octets        int
		receive, send uint32
		pair, err     string
	}{
		{4, 2, 3, "2 and 3", ""},
		{4, 4294967294, 4294967295, "4294967294 and 4294967295", ""},
		{4, 0, 0, "", "require even receive socket"},
		{5, 0, 0, "", "require four bytes"},
	} {
		got := r.Results[i]
		if got.Octets != want.octets || got.Receive != want.receive || got.Send != want.send || got.Pair != want.pair || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"obsoleted by RFC 123",
		"<code>00 00 00 02</code>",
		"Reserved pair 2 and 3",
		"<strong>Rejected:</strong> require even receive socket",
		"<strong>Rejected:</strong> require four bytes",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report is missing %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","reply":"00000002","extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","reply":"00000002"}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"wrong reply type", `{"cases":[{"name":"x","reply":2}]}`},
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
		Name:  "<script>alert(1)</script>",
		Reply: `<img src=x onerror=1>`,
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
