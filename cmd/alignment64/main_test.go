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
		leader, word, pad, textStart, words uint32
		err                                 string
	}{
		{32, 36, 4, 36, 1, ""},
		{32, 32, 0, 32, 1, ""},
		{32, 24, 16, 48, 2, ""},
		{32, 0, 0, 0, 0, "host word length must be 1..1024 bits, got 0"},
	} {
		got := r.Results[i]
		if got.LeaderBits != want.leader || got.WordBits != want.word || got.PaddingBits != want.pad ||
			got.TextStartBit != want.textStart || got.LeaderWords != want.words || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Rejected: host word length must be 1..1024 bits, got 0") {
		t.Fatal("HTML report missing the rejected case")
	}
	if !strings.Contains(out.String(), "<td>16</td>") {
		t.Fatal("HTML report missing the 24 bit word padding")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","word_bits":32,"extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","word_bits":32}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"negative leader", `{"cases":[{"name":"x","leader_bits":-1,"word_bits":32}]}`},
		{"fractional word", `{"cases":[{"name":"x","word_bits":32.5}]}`},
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
		Name: "<script>alert(1)</script>", LeaderBits: 32, WordBits: 36,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(raw), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
}
