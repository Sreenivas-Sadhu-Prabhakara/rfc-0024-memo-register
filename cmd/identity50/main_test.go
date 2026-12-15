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
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err = json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 4 {
		t.Fatalf("want 4 results, got %d", len(report.Results))
	}
	for i, want := range []struct {
		name     string
		verdicts []Verdict
		err      string
	}{
		{"One user, two worker instances", []Verdict{{"user", true}, {"instance", false}}, ""},
		{"The same worker instance twice", []Verdict{{"user", true}, {"instance", true}}, ""},
		{"Two users that reused one instance tag", []Verdict{{"user", false}, {"instance", false}}, ""},
		{"Rejected: instance scope asked of an untagged endpoint", []Verdict{{"user", true}}, `scope "instance": instance required`},
	} {
		got := report.Results[i]
		if got.Name != want.name || got.Error != want.err || len(got.Verdicts) != len(want.verdicts) {
			t.Fatalf("result %d: %+v", i, got)
		}
		for j, v := range want.verdicts {
			if got.Verdicts[j] != v {
				t.Fatalf("result %d verdict %d: want %+v, got %+v", i, j, v, got.Verdicts[j])
			}
		}
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<!doctype html>", "alice / worker-1", "alice (no instance tag)", "instance required", "rfc-0024-memo-register"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"cases":[]}`, strings.Repeat(" ", 65537)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid input %.40q", bad)
		}
	}
	raw, err := json.Marshal(Scenario{[]Case{{"<script>alert(1)</script>", Endpoint{"alice", "worker-1"}, Endpoint{"alice", "worker-1"}, []string{"user"}}}})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err = run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err = run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
