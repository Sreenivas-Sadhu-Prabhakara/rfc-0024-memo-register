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

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("scenario.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 3 {
		t.Fatal(e, r)
	}
	// The case that used to be hardcoded in main() must still give its answer.
	want := []string{"api: expected 1, got 2", "cloud: expected 1, got 0", "extra: unexpected"}
	if got := r.Results[0].Findings; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	if !r.Results[1].Reconciled || r.Results[2].Reconciled {
		t.Fatal("sample cases changed shape", r.Results[1], r.Results[2])
	}

	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "api: expected 1, got 2") {
		t.Fatal("HTML report", e)
	}

	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"cases":[]}`, strings.Repeat(" ", 65537)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid input:", v[:min(len(v), 40)])
		}
	}

	raw, _ := json.Marshal(Scenario{[]Case{{"<script>alert(1)</script>", []string{"a"}, nil}}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}

	for _, args := range [][]string{nil, {"-html"}} {
		if e = run(args, bytes.NewReader(data), failWriter{}); e == nil {
			t.Fatal("lost output error")
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("unexpected argument accepted")
	}
}
