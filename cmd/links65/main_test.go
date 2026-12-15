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
		links, steps, allocated, released, refused, inUse int
		table, err                                        string
	}{
		{2, 2, 2, 0, 0, 2, "bank-api,cloud-worker", ""},
		{2, 5, 3, 1, 1, 2, "settlement-feed,cloud-worker", ""},
		{4, 8, 6, 2, 0, 4, "ledger,payments,reconciliation,fraud-scoring", ""},
		{2, 0, 0, 0, 0, 0, "", "operation 2 releases link 5, outside a 2-link table"},
	} {
		got := r.Results[i]
		if got.Links != want.links || len(got.Steps) != want.steps || got.Allocated != want.allocated ||
			got.Released != want.released || got.Refused != want.refused || got.InUse != want.inUse || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
		if table := strings.Join(got.FinalTable, ","); table != want.table {
			t.Fatalf("result %d final table %q, want %q", i, table, want.table)
		}
	}
	// The second case is the lab's point: full, then reuse of the released link.
	if full := r.Results[1].Steps[2]; full.Error != "full" || full.Link != nil {
		t.Fatalf("expected a refused allocation on a full table: %+v", full)
	}
	if reuse := r.Results[1].Steps[4]; reuse.Link == nil || *reuse.Link != 0 {
		t.Fatalf("expected the released link 0 to be reused: %+v", reuse)
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<code>allocate</code>",
		"refused: full",
		"<strong>Rejected:</strong> operation 2 releases link 5, outside a 2-link table",
		"Final table: 0: settlement-feed, 1: cloud-worker",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","links":1,"operations":[{"op":"allocate","extra":1}]}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","links":1}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"negative link count is not an integer field error", `{"cases":[{"name":"x","links":"two"}]}`},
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
		Name:       "<script>alert(1)</script>",
		Links:      1,
		Operations: []Operation{{Op: "allocate", Destination: `<img src=x onerror=1>`}},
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
