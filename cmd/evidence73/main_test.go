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

func sample(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCLIJSON(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		necessary bool
		samples   int
		verdict   string
		delayed   bool
		rejected  bool
	}{
		{false, 0, decisionGather, true, false},
		{true, 0, decisionNecessity, false, false},
		{false, 12, decisionEvidence, false, false},
		{false, -1, "", false, true},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if got.Necessary != w.necessary || got.Samples != w.samples || got.Decision != w.verdict || got.Delayed != w.delayed || (got.Error != "") != w.rejected {
			t.Fatalf("sample case %d = %+v; want %+v", i, got, w)
		}
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<!doctype html>", decisionNecessity, decisionGather, decisionEvidence, "<strong>Rejected:</strong>", "rfc-0024-memo-register"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
	escaped, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>"}}})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(escaped), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("case name was not HTML escaped")
	}
}

func TestCLIRejectsBadInvocations(t *testing.T) {
	data := sample(t)
	for name, input := range map[string]string{
		"null document":   "null",
		"trailing JSON":   string(data) + "{}",
		"unknown field":   `{"cases":[{"name":"a","necessary":true,"evidence":1}]}`,
		"unknown top key": `{"changes":[]}`,
		"empty case list": `{"cases":[]}`,
		"oversized input": strings.Repeat(" ", 65537),
		"wrong type":      `{"cases":[{"name":"a","samples":"many"}]}`,
	} {
		if err := run(nil, strings.NewReader(input), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid input: %s", name)
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatalf("lost the output error for args %v", args)
		}
	}
}
