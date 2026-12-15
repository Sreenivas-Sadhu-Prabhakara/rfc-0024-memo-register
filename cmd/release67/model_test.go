package main

import (
	"fmt"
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

func roster(flags ...bool) []Host {
	hosts := make([]Host, len(flags))
	for i, f := range flags {
		hosts[i] = Host{fmt.Sprintf("host-%d", i+1), f}
	}
	return hosts
}

// TestFormerlyHardcodedCase pins the single input the pre-upgrade main() held
// in source: notice day 0, release day 7, two ready Hosts, answer true. It must
// give the same answer through the new scenario input as it did directly.
func TestFormerlyHardcodedCase(t *testing.T) {
	v, err := ready(0, 7, []bool{true, true})
	if err != nil || !v {
		t.Fatalf("direct call gave %v, %v; want true, nil", v, err)
	}
	r := one(t, Case{
		Name:       "One week notice, both Hosts have changed their programs",
		NoticeDay:  0,
		ReleaseDay: 7,
		Hosts:      []Host{{"ucla-sigma-7", true}, {"sri-940", true}},
	})
	if r.Error != "" || !r.Release {
		t.Fatalf("through the scenario input: %+v", r)
	}
	if r.NoticeGiven != 7 || !r.NoticeEnough || r.HostsReady != 2 || r.HostsTotal != 2 {
		t.Fatalf("derived counts: %+v", r)
	}
}

// TestGate keeps every case the pre-upgrade tests covered and asserts the
// derived report fields alongside the gate's answer.
func TestGate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		notice       int
		release      int
		flags        []bool
		want         bool
		noticeGiven  int
		noticeEnough bool
		hostsReady   int
	}{
		{"six days of notice is not enough", 0, 6, []bool{true}, false, 6, false, 1},
		{"exactly seven days of notice is enough", 0, 7, []bool{true}, true, 7, true, 1},
		{"eight days but one Host is unready", 0, 8, []bool{true, false}, false, 8, true, 1},
		{"eight days but nobody is on the roster", 0, 8, nil, false, 8, true, 0},
		{"notice and release on the same day", 4, 4, []bool{true}, false, 0, false, 1},
		{"a long notice with every Host ready", 10, 40, []bool{true, true, true}, true, 30, true, 3},
		{"every Host unready", 0, 30, []bool{false, false}, false, 30, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := ready(tc.notice, tc.release, tc.flags)
			if err != nil || v != tc.want {
				t.Fatalf("ready gave %v, %v; want %v, nil", v, err, tc.want)
			}
			r := one(t, Case{Name: "case", NoticeDay: tc.notice, ReleaseDay: tc.release, Hosts: roster(tc.flags...)})
			if r.Error != "" {
				t.Fatalf("unexpected rejection: %s", r.Error)
			}
			if r.Release != tc.want || r.NoticeGiven != tc.noticeGiven || r.NoticeEnough != tc.noticeEnough {
				t.Fatalf("%+v", r)
			}
			if r.HostsReady != tc.hostsReady || r.HostsTotal != len(tc.flags) {
				t.Fatalf("host counts: %+v", r)
			}
			if r.Reason == "" {
				t.Fatal("no reason recorded")
			}
			if tc.want && strings.Contains(r.Reason, "held") {
				t.Fatalf("reason contradicts the gate: %q", r.Reason)
			}
		})
	}
}

// TestReasonNamesWhatHeldTheRelease checks the explanation lists each failing
// condition, so a held release says why rather than only that it was held.
func TestReasonNamesWhatHeldTheRelease(t *testing.T) {
	r := one(t, Case{Name: "case", NoticeDay: 0, ReleaseDay: 2, Hosts: []Host{{"a", true}, {"b", false}}})
	if r.Release {
		t.Fatal("expected the release to be held")
	}
	for _, want := range []string{"2 day(s)", "outstanding at b", "release is held"} {
		if !strings.Contains(r.Reason, want) {
			t.Fatalf("reason %q lacks %q", r.Reason, want)
		}
	}
	r = one(t, Case{Name: "case", NoticeDay: 0, ReleaseDay: 9})
	if r.Release || !strings.Contains(r.Reason, "no Host is listed") {
		t.Fatalf("%+v", r)
	}
}

// TestRejectedCases covers the per-case validation. Each is recorded in the
// case's error field rather than failing the run.
func TestRejectedCases(t *testing.T) {
	hundredAndOne := roster(make([]bool, 101)...)
	for _, tc := range []struct {
		name string
		c    Case
		want string
	}{
		{"release before notice", Case{Name: "c", NoticeDay: 5, ReleaseDay: 4}, "notice day 5 and release day 4: invalid dates"},
		{"negative notice day", Case{Name: "c", NoticeDay: -1, ReleaseDay: 20}, "notice day -1 and release day 20: invalid dates"},
		{"blank Host name", Case{Name: "c", ReleaseDay: 7, Hosts: []Host{{"", true}}}, "Host 1 has a blank, untrimmed or over-long name"},
		{"untrimmed Host name", Case{Name: "c", ReleaseDay: 7, Hosts: []Host{{"a", true}, {" b", true}}}, "Host 2 has a blank, untrimmed or over-long name"},
		{"over-long Host name", Case{Name: "c", ReleaseDay: 7, Hosts: []Host{{strings.Repeat("h", 101), true}}}, "Host 1 has a blank, untrimmed or over-long name"},
		{"duplicate Host name", Case{Name: "c", ReleaseDay: 7, Hosts: []Host{{"a", true}, {"a", false}}}, `Host 2 repeats the name "a"`},
		{"too many Hosts", Case{Name: "c", ReleaseDay: 7, Hosts: hundredAndOne}, "maximum 100 Hosts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, tc.c)
			if r.Error != tc.want {
				t.Fatalf("error %q, want %q", r.Error, tc.want)
			}
			if r.Release || r.NoticeGiven != 0 || r.NoticeEnough {
				t.Fatalf("rejected case reported a gate answer: %+v", r)
			}
		})
	}
	// Negative days reach the preserved gate as an error, never a panic.
	if _, err := ready(5, 4, nil); err == nil {
		t.Fatal("backward dates accepted")
	}
	if _, err := ready(-1, 20, []bool{true}); err == nil {
		t.Fatal("negative notice day accepted")
	}
	// The 100-Host boundary is accepted.
	r := one(t, Case{Name: "c", ReleaseDay: 7, Hosts: roster(make([]bool, 100)...)})
	if r.Error != "" || r.Release {
		t.Fatalf("%+v", r)
	}
}

func TestCasesAreIndependentAndEnvelopeIsValidated(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", NoticeDay: 0, ReleaseDay: 7, Hosts: []Host{{"a", true}}},
		{Name: "second", NoticeDay: 9, ReleaseDay: 4, Hosts: []Host{{"a", true}}},
		{Name: "third", NoticeDay: 0, ReleaseDay: 7, Hosts: []Host{{"a", true}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if !r.Results[0].Release || r.Results[1].Error == "" || !r.Results[2].Release {
		t.Fatalf("a rejected case affected its neighbours: %+v", r.Results)
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank case name", []Case{{Name: ""}}},
		{"untrimmed case name", []Case{{Name: " x"}}},
		{"over-long case name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate case names", []Case{{Name: "x"}, {Name: "x"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
}
