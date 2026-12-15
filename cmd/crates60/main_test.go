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
		capacity, offered, applied int
		final                      Pool
		rejected                   bool
	}{
		{2, 2, 2, Pool{1, 0, 1}, false},
		{2, 4, 4, Pool{2, 0, 0}, false},
		{3, 3, 3, Pool{0, 2, 1}, false},
		{1, 3, 1, Pool{0, 1, 0}, true},
	} {
		got := r.Results[i]
		if got.Capacity != want.capacity || got.Offered != want.offered || got.Applied != want.applied {
			t.Fatalf("result %d: %+v", i, got)
		}
		if got.Final != want.final || !got.Conserved {
			t.Fatalf("result %d final = %+v; want %+v", i, got.Final, want.final)
		}
		if want.rejected != (got.Error != "") {
			t.Fatalf("result %d error field = %q; rejected %t", i, got.Error, want.rejected)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<code>transit</code>") || !strings.Contains(out.String(), "<strong>Refused:</strong>") {
		t.Fatal("HTML report missing pool or refusal rendering")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","initial":{"local":1},"extra":1}]}`},
		{"unknown pool field", `{"cases":[{"name":"x","initial":{"warehouse":1}}]}`},
		{"non-integer count", `{"cases":[{"name":"x","initial":{"local":1.5}}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","initial":{"local":1}}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"blank case name", `{"cases":[{"name":"","initial":{"local":1}}]}`},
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
		Name:      "<script>alert(1)</script>",
		Initial:   Pool{Local: 1},
		Transfers: []Transfer{{"local", `<img src=x onerror=1>`}},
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
