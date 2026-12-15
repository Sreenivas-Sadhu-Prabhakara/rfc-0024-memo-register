package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func one(t *testing.T, c Case) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{c}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func TestDecisions(t *testing.T) {
	for _, c := range []struct {
		name string
		in   Case
		want string
	}{
		{"at the cutoff review stays open", Case{Name: "a", Now: 10, Deadline: 10, Accepted: true, Approved: true}, "review"},
		{"criticism stops the process", Case{Name: "a", Now: 11, Deadline: 10, Criticism: true, Accepted: true, Approved: true}, "stopped"},
		{"no substantial acceptance", Case{Name: "a", Now: 11, Deadline: 10, Accepted: false, Approved: true}, "undecided"},
		{"ARPA office has not approved", Case{Name: "a", Now: 11, Deadline: 10, Accepted: true, Approved: false}, "awaiting-authority"},
		{"approved, so it is sent out", Case{Name: "a", Now: 11, Deadline: 10, Accepted: true, Approved: true}, "publish"},
		{"criticism outranks a missing approval", Case{Name: "a", Now: 11, Deadline: 10, Criticism: true}, "stopped"},
		{"inside the window ignores the other facts", Case{Name: "a", Now: 0, Deadline: 10, Criticism: true}, "review"},
	} {
		if got := one(t, c.in); got.Outcome != c.want || got.Error != "" {
			t.Fatalf("%s: got %q err %q, want %q", c.name, got.Outcome, got.Error, c.want)
		}
	}
}

func TestNegativeTimeIsRejectedPerCase(t *testing.T) {
	for _, c := range []Case{
		{Name: "a", Now: -1, Deadline: 10},
		{Name: "a", Now: 10, Deadline: -1},
	} {
		got := one(t, c)
		if got.Outcome != "" || !strings.Contains(got.Error, "must not be negative") {
			t.Fatalf("accepted negative time: %+v", got)
		}
		if _, err := decide(c.Now, c.Deadline, false, false, false); err == nil {
			t.Fatal("decide accepted negative time")
		}
	}
}

func TestScenarioValidation(t *testing.T) {
	long := strings.Repeat("x", 101)
	for _, c := range []struct {
		name  string
		cases []Case
	}{
		{"empty case list", nil},
		{"too many cases", make([]Case, 51)},
		{"blank name", []Case{{Name: ""}}},
		{"whitespace-only name", []Case{{Name: " "}}},
		{"untrimmed name", []Case{{Name: " a"}}},
		{"oversized name", []Case{{Name: long}}},
		{"duplicate names", []Case{{Name: "a"}, {Name: "a"}}},
	} {
		if r, err := plan(Scenario{Cases: c.cases}); err == nil {
			t.Fatalf("accepted %s: %+v", c.name, r)
		}
	}
	if r, err := plan(Scenario{Cases: make([]Case, 50)}); err == nil {
		t.Fatalf("unnamed cases accepted: %+v", r)
	}
	ok := make([]Case, 50)
	for i := range ok {
		ok[i] = Case{Name: string(rune('a'+i%26)) + strings.Repeat("z", i/26+1), Now: 11, Deadline: 10, Accepted: true, Approved: true}
	}
	r, err := plan(Scenario{Cases: ok})
	if err != nil || len(r.Results) != 50 || r.Results[49].Outcome != "publish" {
		t.Fatal("rejected the maximum case count", err)
	}
}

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
	var r Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	want := []struct{ outcome, failure string }{
		{"publish", ""},
		{"review", ""},
		{"awaiting-authority", ""},
		{"", "invalid time: now and deadline must not be negative"},
	}
	if len(r.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(r.Results), len(want))
	}
	for i, w := range want {
		if r.Results[i].Outcome != w.outcome || r.Results[i].Error != w.failure {
			t.Fatalf("case %d: %+v", i, r.Results[i])
		}
	}
	// The case hardcoded in the pre-upgrade main() must still answer "publish".
	if r.Results[0].Now != 11 || r.Results[0].Deadline != 10 || !r.Results[0].Accepted || !r.Results[0].Approved || r.Results[0].Criticism {
		t.Fatalf("sample lost the formerly hardcoded case: %+v", r.Results[0])
	}

	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<code>publish</code>", "<code>awaiting-authority</code>", "<strong>rejected:</strong>"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML report missing %q", want)
		}
	}

	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"cases":[{"name":"a","now":1.5,"deadline":2}]}`, strings.Repeat(" ", 65537)} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted invalid input %.40q", bad)
		}
	}

	raw, _ := json.Marshal(Scenario{Cases: []Case{{Name: "<script>alert(1)</script>", Now: 11, Deadline: 10}}})
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil ||
		strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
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
