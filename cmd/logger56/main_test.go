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

func sample(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCLIJSON(t *testing.T) {
	data := sample(t)
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 4 {
		t.Fatalf("got %d results, want 4", len(r.Results))
	}
	// The sample's first case is the pairing main used to hardcode.
	first := r.Results[0]
	if first.SendSocket != 2 || first.ReceiveSocket != 4 || first.Error != "" {
		t.Fatalf("sample lost the formerly hardcoded pairing: %+v", first)
	}
	for i, want := range hardcoded {
		if first.Steps[i].Action != want {
			t.Fatalf("stage %d = %q, want %q", i+1, first.Steps[i].Action, want)
		}
	}
	if r.Results[1].Steps[3].Action != "forward 101 -> remote:256" {
		t.Fatalf("second case wrong: %+v", r.Results[1])
	}
	for _, i := range []int{2, 3} {
		if r.Results[i].Error == "" || len(r.Results[i].Steps) != 0 {
			t.Fatalf("sample case %d should be rejected: %+v", i+1, r.Results[i])
		}
	}
}

func TestCLIHTML(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(sample(t)), &out); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		"<title>RFC 56 &middot; Logger link lifecycle</title>",
		"callback 5 -&gt; local:2",
		"<strong>Rejected:</strong>",
		"https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("report is missing %q", want)
		}
	}
}

func TestCLIEscapesCaseNames(t *testing.T) {
	raw, err := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", SendSocket: 2, ReceiveSocket: 4}}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("case name was not HTML escaped")
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	data := string(sample(t))
	for _, c := range []struct{ name, input string }{
		{"null document", "null"},
		{"trailing JSON", data + "{}"},
		{"unknown field", `{"cases":[{"name":"a","send_socket":2,"receive_socket":4}],"extra":1}`},
		{"unknown case field", `{"cases":[{"name":"a","socket":2}]}`},
		{"negative socket", `{"cases":[{"name":"a","send_socket":-2,"receive_socket":4}]}`},
		{"no cases", `{"cases":[]}`},
		{"blank name", `{"cases":[{"name":"","send_socket":2,"receive_socket":4}]}`},
		{"oversized input", strings.Repeat(" ", 65537)},
		{"not JSON", "not json"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := run(nil, strings.NewReader(c.input), &bytes.Buffer{}); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}

func TestCLIArgsAndOutputErrors(t *testing.T) {
	data := sample(t)
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted a positional argument")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatalf("lost the output error for %v", args)
		}
	}
}
