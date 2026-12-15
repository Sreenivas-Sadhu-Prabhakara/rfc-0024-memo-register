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
		noticeGiven, ready, total int
		release                   bool
		err                       string
	}{
		{7, 2, 2, true, ""},
		{6, 1, 1, false, ""},
		{14, 2, 3, false, ""},
		{0, 1, 1, false, "notice day 9 and release day 4: invalid dates"},
	} {
		got := r.Results[i]
		if got.NoticeGiven != want.noticeGiven || got.HostsReady != want.ready || got.HostsTotal != want.total {
			t.Fatalf("result %d: %+v", i, got)
		}
		if got.Release != want.release || got.Error != want.err {
			t.Fatalf("result %d: %+v", i, got)
		}
	}

	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<code>ucsb-360-75</code>",
		"<strong>Release may proceed</strong>",
		"<strong>Release held</strong>",
		"<strong>Rejected: notice day 9 and release day 4: invalid dates</strong>",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report lacks %q", want)
		}
	}
}

func TestCLIRejectsBadInput(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"null document", "null"},
		{"unknown field", `{"traces":[]}`},
		{"unknown nested field", `{"cases":[{"name":"x","release_day":7,"extra":1}]}`},
		{"unknown host field", `{"cases":[{"name":"x","hosts":[{"host":"a","ready":true,"extra":1}]}]}`},
		{"trailing JSON", `{"cases":[{"name":"x","release_day":7}]}{}`},
		{"no cases", `{"cases":[]}`},
		{"non-integer day", `{"cases":[{"name":"x","release_day":"soon"}]}`},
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
		ReleaseDay: 7,
		Hosts:      []Host{{`<img src=x onerror=1>`, true}},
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
