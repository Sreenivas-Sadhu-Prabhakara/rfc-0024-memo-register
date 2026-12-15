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
		octet, decisions, relayed int
		hex, bits                 string
		unexaminedSet             bool
		err                       string
	}{
		{96, 1, 1, "x'60'", "01100000", false, ""},
		{96, 3, 1, "x'60'", "01100000", false, ""},
		{31, 3, 3, "x'1F'", "00011111", true, ""},
		{96, 0, 0, "", "", false, "output class 4 is not one of the three RFC 74 classes 1..3"},
	} {
		got := r.Results[i]
		if got.Byte != want.octet || len(got.Decisions) != want.decisions || got.Relayed != want.relayed {
			t.Fatalf("result %d: %+v", i, got)
		}
		if got.Hex != want.hex || got.Bits != want.bits || got.UnexaminedSet != want.unexaminedSet || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
	}
	// The formerly hardcoded case is the first one in the committed sample.
	if d := r.Results[0].Decisions[0]; d.Class != 1 || !d.Relayed || d.Suppressed {
		t.Fatalf("committed sample lost the original answer: %+v", d)
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<code>x&#39;60&#39;</code>",
		"no, suppressed locally",
		"<strong>Rejected:</strong> output class 4",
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
		{"unknown nested field", `{"cases":[{"name":"x","byte":0,"classes":[1],"extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","byte":0,"classes":[1]}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"non-numeric byte", `{"cases":[{"name":"x","byte":"0x60","classes":[1]}]}`},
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
	raw, err := json.Marshal(Scenario{Cases: []Case{
		{Name: "<script>alert(1)</script>", Byte: 0x60, Classes: []int{1}},
		{Name: "<img src=x onerror=1>", Byte: 0x60, Classes: []int{4}},
	}})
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
