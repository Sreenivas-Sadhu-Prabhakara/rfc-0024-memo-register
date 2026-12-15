package main

import (
	"bytes"
	"encoding/hex"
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
		bytes, chunk, frames int
		firstText, err       string
	}{
		{8, 0, 2, "abc", ""},
		{8, 1, 2, "abc", ""},
		{11, 0, 0, "", "frame exceeds 1024 bytes"},
		{4, 0, 0, "", "truncated payload: unexpected EOF"},
	} {
		got := r.Results[i]
		if got.Bytes != want.bytes || got.Chunk != want.chunk || len(got.Frames) != want.frames || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
		if want.firstText != "" && got.Frames[0].Text != want.firstText {
			t.Fatalf("result %d first frame %q, want %q", i, got.Frames[0].Text, want.firstText)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<code>abc</code>") || !strings.Contains(out.String(), "<strong>Rejected:</strong> frame exceeds 1024 bytes") {
		t.Fatal("HTML report missing payload or rejection rendering")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"streams":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","stream":"","extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","stream":""}]}{}`},
		{"no cases", `{"cases":[]}`},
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
	payload := []byte(`<img src=x onerror=1>`)
	stream := hex.EncodeToString(append([]byte{byte(len(payload) >> 8), byte(len(payload))}, payload...))
	raw, err := json.Marshal(Scenario{Cases: []Case{{
		Name:   "<script>alert(1)</script>",
		Stream: stream,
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
