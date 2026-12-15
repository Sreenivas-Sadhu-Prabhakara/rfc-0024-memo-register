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

func TestCLIOnCommittedScenario(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Total != 4 || report.CompleteCount != 1 {
		t.Fatalf("totals: %+v", report)
	}
	for i, want := range []string{
		"none",
		"operations",
		"control, operations",
		"environment, control",
	} {
		if got := report.Results[i].MissingText(); got != want {
			t.Fatalf("case %d missing = %q, want %q", i, got, want)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<!doctype html>", "1 of 4 descriptors", "control, operations", "incomplete"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	good := `{"descriptors":[{"name":"c","environment":"e","data":"d","control":"c","operations":"o"}]}`
	for _, c := range []struct{ name, input string }{
		{"malformed JSON", "{"},
		{"bare array", `[{"name":"c"}]`},
		{"null", "null"},
		{"unknown field", `{"descriptors":[{"name":"c","identification":"x"}]}`},
		{"unknown top-level field", `{"traces":[]}`},
		{"trailing JSON", good + "{}"},
		{"wrong type", `{"descriptors":[{"name":1}]}`},
		{"no descriptors", `{"descriptors":[]}`},
		{"over 64 KiB", strings.Repeat(" ", 65537)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := run(nil, strings.NewReader(c.input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	if err := run([]string{"unexpected"}, strings.NewReader(good), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, strings.NewReader(good), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
}

func TestHTMLEscapesDescriptorName(t *testing.T) {
	raw, err := json.Marshal(one(Descriptor{Name: "<script>alert(1)</script>", Environment: "e"}))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("descriptor name was not escaped")
	}
}
