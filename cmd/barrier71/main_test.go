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
		steps    int
		rejected int
		realloc  bool
		final    *Recovery
	}{
		{4, 0, true, &Recovery{}},
		{3, 0, true, &Recovery{}},
		{5, 1, true, &Recovery{}},
		{0, 0, false, nil},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if len(got.Steps) != w.steps || got.Rejected != w.rejected || got.Reallocated != w.realloc {
			t.Fatalf("sample case %d = %+v; want %d steps, %d refused, realloc %v", i, got, w.steps, w.rejected, w.realloc)
		}
		if (got.Final == nil) != (w.final == nil) || (w.final != nil && *got.Final != *w.final) {
			t.Fatalf("sample case %d final = %v", i, got.Final)
		}
		if (got.Error != "") != (w.final == nil) {
			t.Fatalf("sample case %d error = %q", i, got.Error)
		}
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<!doctype html>", "RFC 71", "barrier incomplete", "<strong>Rejected:</strong>", "rfc-0024-memo-register"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
	escaped, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Events: []string{"<img>"}}}})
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
		"unknown field":   `{"cases":[{"name":"a","events":["error"],"link":7}]}`,
		"unknown top key": `{"links":[]}`,
		"empty case list": `{"cases":[]}`,
		"oversized input": strings.Repeat(" ", 65537),
		"wrong type":      `{"cases":[{"name":"a","events":"error"}]}`,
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
