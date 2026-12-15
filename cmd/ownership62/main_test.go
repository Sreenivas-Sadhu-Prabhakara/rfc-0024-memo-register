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
		owner    string
		gen      uint64
		accepted int
		refused  int
		rejected bool
	}{
		{"worker-b", 1, 1, 0, false},
		{"fortran-process", 2, 2, 3, false},
		{"scanner-process", ^uint64(0), 0, 1, false},
		{"", 0, 0, 0, true},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if got.FinalOwner != w.owner || got.FinalGeneration != w.gen || got.Accepted != w.accepted || got.Refused != w.refused || (got.Error != "") != w.rejected {
			t.Fatalf("sample case %d = %+v; want %+v", i, got, w)
		}
	}
	// The case this lab used to hardcode in main() is the first one.
	if report.Results[0].InitialOwner != "worker-a" || report.Results[0].Steps[0].Next != "worker-b" {
		t.Fatalf("the sample lost the original fixed example: %+v", report.Results[0])
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<!doctype html>", "RFC 62", "rendezvous61", "worker-b", "<strong>Rejected:</strong>", "rfc-0024-memo-register"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
	escaped, err := json.Marshal(Scenario{Cases: []Case{{
		Name:     "<script>alert(1)</script>",
		Owner:    "a",
		Handoffs: []Handoff{{Actor: "a", Next: "b"}},
	}}})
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
		"unknown field":   `{"cases":[{"name":"a","owner":"a","holder":"b"}]}`,
		"unknown top key": `{"ports":[]}`,
		"empty case list": `{"cases":[]}`,
		"oversized input": strings.Repeat(" ", 65537),
		"wrong type":      `{"cases":[{"name":"a","owner":"a","generation":"soon"}]}`,
		"negative gen":    `{"cases":[{"name":"a","owner":"a","generation":-1}]}`,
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
