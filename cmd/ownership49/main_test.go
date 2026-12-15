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

func TestCommittedScenario(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		requests, allowed, denied, rejected int
	}{{4, 4, 0, 0}, {4, 0, 4, 0}, {2, 0, 2, 0}, {3, 0, 0, 3}}
	if len(report.Cases) != len(want) {
		t.Fatalf("got %d cases", len(report.Cases))
	}
	for i, w := range want {
		got := report.Cases[i]
		if len(got.Results) != w.requests || got.Allowed != w.allowed || got.Denied != w.denied || got.Rejected != w.rejected {
			t.Fatalf("case %d (%s): %+v", i, got.Name, got)
		}
	}
	if got := report.Cases[3].Results[2].Error; got != "unsupported operation" {
		t.Fatalf("rejection message: %q", got)
	}
}

func TestHTMLReport(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	body := out.String()
	for _, want := range []string{"<!doctype html>", "RFC 49 &middot; Socket ownership check", "Allowed: 4", "Rejected: 3", "unsupported operation", "rfc-0024-memo-register"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q", want)
		}
	}
	raw, err := json.Marshal(Scenario{[]Case{{"<script>alert(1)</script>", []Request{{"<b>", "alice", "send"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") || !strings.Contains(out.String(), "&lt;b&gt;") {
		t.Fatal("HTML escaping")
	}
}

func TestCLIRejections(t *testing.T) {
	data := sample(t)
	for name, input := range map[string]string{
		"null document":  "null",
		"trailing JSON":  string(data) + "{}",
		"unknown field":  `{"cases":[{"name":"c","requests":[],"extra":1}]}`,
		"unknown top":    `{"unknown":1}`,
		"wrong type":     `{"cases":{"name":"c"}}`,
		"empty input":    "",
		"oversized":      strings.Repeat(" ", 65537),
		"no cases":       `{"cases":[]}`,
		"bare old shape": `{"actor":"bob","owner":"alice","operation":"send"}`,
	} {
		if err := run(nil, strings.NewReader(input), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error", args)
		}
	}
}
