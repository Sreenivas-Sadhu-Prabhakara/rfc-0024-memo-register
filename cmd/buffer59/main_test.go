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

func TestCLIOnCommittedSample(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		fixed, shared, advantage int
		rejected                 bool
	}{
		// The first case is the snapshot the pre-upgrade command hardcoded.
		{40, 80, 40, false},
		{4, 4, 0, false},
		{0, 30, 30, false},
		{0, 0, 0, true},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if got.FixedAdmitted != w.fixed || got.SharedAdmitted != w.shared || got.Advantage != w.advantage || (got.Error != "") != w.rejected {
			t.Fatalf("sample case %d = %+v; want %+v", i, got, w)
		}
	}
	if report.Results[0].Capacity != 100 || report.Results[0].Reserved != 50 || report.Results[0].Used != 10 || report.Results[0].Demand != 80 {
		t.Fatalf("the committed sample no longer carries the formerly hardcoded input: %+v", report.Results[0])
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<!doctype html>", "RFC 59", "cease on link", "<strong>Rejected:</strong>", "rfc-0024-memo-register"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}

	escaped, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Capacity: 1, Reserved: 1, Demand: 1}}})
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
		"unknown field":   `{"cases":[{"name":"a","capacity":1,"pool":2}]}`,
		"unknown top key": `{"connections":[]}`,
		"empty case list": `{"cases":[]}`,
		"wrong type":      `{"cases":[{"name":"a","capacity":"lots"}]}`,
		"oversized input": strings.Repeat(" ", 65537),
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
