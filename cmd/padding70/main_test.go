package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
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
		word, lowBit uint64
		index        int
		cleared      uint64
		dataBits     int
		err          string
	}{
		{40, 8, 3, 32, 60, ""},
		{1 << 63, 1 << 63, 63, 0, 0, ""},
		{math.MaxUint64, 1, 0, math.MaxUint64 - 1, 63, ""},
		{0, 0, 0, 0, 0, "zero word: RFC 70 isolates the low-order bit of a non-zero word only"},
	} {
		got := r.Results[i]
		if got.Word != want.word || got.LowBit != want.lowBit || got.BitIndex != want.index ||
			got.Cleared != want.cleared || got.DataBits != want.dataBits || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Rejected: zero word: RFC 70 isolates the low-order bit of a non-zero word only") {
		t.Fatal("HTML report missing the rejected case")
	}
	if !strings.Contains(out.String(), "<td>8</td><td>3</td><td>32</td>") {
		t.Fatal("HTML report missing the isolated bit of the word 40")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","word":40,"extra":1}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","word":40}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"negative word", `{"cases":[{"name":"x","word":-1}]}`},
		{"fractional word", `{"cases":[{"name":"x","word":40.5}]}`},
		{"word past uint64", `{"cases":[{"name":"x","word":18446744073709551616}]}`},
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
	raw, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Word: 40}}})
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
