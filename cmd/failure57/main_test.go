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

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLIRunsTheCommittedScenario(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		kind  string
		retry bool
		delay int // -1 when no delay is expected
		note  string
	}{
		{"resource-overflow", true, 1, ""}, // the case main() used to hardcode
		{"protocol-error", false, -1, ""},
		{"refused", false, -1, ""},
		{"resource-overflow", true, -1, "retry budget exhausted"},
	} {
		got := r.Results[i]
		if got.Kind != want.kind || got.Retry != want.retry || got.Note != want.note {
			t.Errorf("case %d: got %s/%v note %q, want %s/%v note %q", i, got.Kind, got.Retry, got.Note, want.kind, want.retry, want.note)
		}
		if want.delay < 0 && got.Delay != nil || want.delay >= 0 && (got.Delay == nil || *got.Delay != want.delay) {
			t.Errorf("case %d: delay = %v, want %d", i, got.Delay, want.delay)
		}
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h1>RFC 57", "resource-overflow", "retry budget exhausted", "no retry"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("HTML report is missing %q", want)
		}
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"cases":[{"name":"a","attempt":-1}]}`, strings.Repeat(" ", 65537)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Errorf("accepted invalid input %.40q", bad)
		}
	}
	if err = run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Error("accepted an unexpected argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err = run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Errorf("lost the output error for %v", args)
		}
	}
}

func TestCLIEscapesHTML(t *testing.T) {
	raw, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Valid: true, Capacity: true, Accepted: true}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Error("case name was not escaped")
	}
}
