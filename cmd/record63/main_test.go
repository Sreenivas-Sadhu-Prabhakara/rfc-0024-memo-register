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

func sample(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCLIJSON(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		typeByte  int
		typeName  string
		localType int
		payload   string
		rejected  bool
	}{
		{1, "ascii8", -1, "A", false},
		{4, "your-local", 9, "AB", false},
		{0, "bits", -1, "HI", false},
		{0, "", -1, "", true},
	}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, w := range want {
		got := report.Results[i]
		if (got.Error != "") != w.rejected {
			t.Fatalf("sample case %d error = %q; rejected %t", i, got.Error, w.rejected)
		}
		if w.rejected {
			continue
		}
		if got.TypeByte == nil || *got.TypeByte != w.typeByte || got.Type != w.typeName || got.PayloadText != w.payload {
			t.Fatalf("sample case %d = %+v; want type byte %d, %q, payload %q", i, got, w.typeByte, w.typeName, w.payload)
		}
		if w.localType < 0 {
			if got.LocalType != nil {
				t.Fatalf("sample case %d invented a second type byte: %+v", i, got)
			}
		} else if got.LocalType == nil || *got.LocalType != w.localType {
			t.Fatalf("sample case %d second type byte = %v; want %d", i, got.LocalType, w.localType)
		}
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{"<!doctype html>", "ascii8", "your-local", "<strong>Rejected:</strong>", "rfc-0024-memo-register"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}
	escaped, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Record: []int{1, 65}}}})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(escaped), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("case name was not HTML escaped")
	}
}

func TestCLIRejectsBadInvocations(t *testing.T) {
	data := sample(t)
	for name, input := range map[string]string{
		"null document":   "null",
		"trailing JSON":   string(data) + "{}",
		"unknown field":   `{"cases":[{"name":"a","bytes":[1]}]}`,
		"unknown top key": `{"records":[]}`,
		"empty case list": `{"cases":[]}`,
		"oversized input": strings.Repeat(" ", 65537),
		"wrong type":      `{"cases":[{"name":"a","record":"A"}]}`,
		"fractional byte": `{"cases":[{"name":"a","record":[1.5]}]}`,
	} {
		if err := run(nil, strings.NewReader(input), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid input: %s", name)
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatalf("lost the output error for args %v", args)
		}
	}
}
