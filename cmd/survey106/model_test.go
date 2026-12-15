package main

import (
	"fmt"
	"strings"
	"testing"
)

// one invites a single HOST at a site.
func one(site, host string) Invitation {
	return Invitation{Site: site, Hosts: []string{host}}
}

// form is a complete, valid returned questionnaire, which each test then bends.
func form(site, host string) Response {
	return Response{
		Site:         site,
		Host:         host,
		PreparedBy:   "Technical Liaison",
		Mode:         modeLine,
		InputChars:   100,
		OutputChars:  100,
		TerminalType: "Teletype Model 33",
		Keying: Keying{
			CR:   statusImplemented,
			LF:   statusImplemented,
			NL:   statusUnavailable,
			CRLF: statusImplemented,
		},
		WakeUp: []string{"control C"},
	}
}

// planned runs plan and fails the test on an unexpected error.
func planned(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r
}

func TestBothAnswerNeedsAnExplanation(t *testing.T) {
	cases := []struct {
		name        string
		note        string
		wantMissing string
	}{
		{"both with no explanation is incomplete", "", "question 1 explanation for a both answer"},
		{"both with an explanation is complete", "line mode by default, character mode under TECO", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := form("BBN", "PDP-10 (TENEX)")
			r.Mode = modeBoth
			r.BothNote = tc.note
			got := planned(t, Scenario{
				Invited:   []Invitation{one("BBN", "PDP-10 (TENEX)")},
				Responses: []Response{r},
			})
			f := got.Findings[0]
			if tc.wantMissing == "" {
				if !f.Complete || len(f.Missing) != 0 {
					t.Fatalf("complete=%v missing=%v, want a complete form", f.Complete, f.Missing)
				}
				if f.MissingText() != "complete" {
					t.Errorf("MissingText() = %q", f.MissingText())
				}
				return
			}
			if f.Complete {
				t.Fatal("a both answer with no explanation must be incomplete")
			}
			if len(f.Missing) != 1 || f.Missing[0] != tc.wantMissing {
				t.Fatalf("missing = %v, want [%q]", f.Missing, tc.wantMissing)
			}
			if got.Incomplete != 1 {
				t.Errorf("incomplete = %d, want 1", got.Incomplete)
			}
			if got.Modes.Both != 1 {
				t.Errorf("both count = %d, want 1", got.Modes.Both)
			}
		})
	}
}

func TestBufferMedian(t *testing.T) {
	// The median for an even count is the lower of the two middle values.
	cases := []struct {
		name            string
		in, out         []int
		wantIn, wantOut Buffers
	}{
		{
			name:    "even count takes the lower middle value",
			in:      []int{160, 80, 150, 120},
			out:     []int{90, 72, 70, 80},
			wantIn:  Buffers{Min: 80, Max: 160, Median: 120},
			wantOut: Buffers{Min: 70, Max: 90, Median: 72},
		},
		{
			name:    "odd count takes the middle value",
			in:      []int{160, 80, 150, 120, 200},
			out:     []int{90, 72, 70, 80, 255},
			wantIn:  Buffers{Min: 80, Max: 200, Median: 150},
			wantOut: Buffers{Min: 70, Max: 255, Median: 80},
		},
		{
			name:    "a single response is its own minimum, median and maximum",
			in:      []int{132},
			out:     []int{132},
			wantIn:  Buffers{Min: 132, Max: 132, Median: 132},
			wantOut: Buffers{Min: 132, Max: 132, Median: 132},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s Scenario
			for i := range tc.in {
				host := fmt.Sprintf("HOST %d", i)
				s.Invited = append(s.Invited, one("Site "+host, host))
				r := form("Site "+host, host)
				r.InputChars = tc.in[i]
				r.OutputChars = tc.out[i]
				s.Responses = append(s.Responses, r)
			}
			got := planned(t, s)
			if got.Input != tc.wantIn {
				t.Errorf("input = %+v, want %+v", got.Input, tc.wantIn)
			}
			if got.Output != tc.wantOut {
				t.Errorf("output = %+v, want %+v", got.Output, tc.wantOut)
			}
		})
	}
}

func TestSiteWithTwoHostsWhereOnlyOneResponded(t *testing.T) {
	got := planned(t, Scenario{
		Invited: []Invitation{
			{Site: "UCLA", Hosts: []string{"SIGMA 7", "IBM 360/91"}},
			one("MIT", "GE 645 (Multics)"),
			one("SRI", "SDS 940"),
		},
		Responses: []Response{form("UCLA", "SIGMA 7"), form("SRI", "SDS 940")},
	})
	if got.Invited != 4 || got.Responded != 2 {
		t.Fatalf("invited=%d responded=%d, want 4 and 2", got.Invited, got.Responded)
	}
	want := []Host{{Site: "UCLA", Host: "IBM 360/91"}, {Site: "MIT", Host: "GE 645 (Multics)"}}
	if len(got.NotResponded) != len(want) {
		t.Fatalf("not responded = %+v, want %+v", got.NotResponded, want)
	}
	for i, w := range want {
		if got.NotResponded[i] != w {
			t.Errorf("not responded[%d] = %+v, want %+v", i, got.NotResponded[i], w)
		}
	}
}

func TestKeyingCountsSplitByStatus(t *testing.T) {
	a := form("UCLA", "SIGMA 7")
	a.Keying = Keying{CR: statusImplemented, LF: statusImplemented, NL: statusUnavailable, CRLF: statusImplemented}
	b := form("UCSB", "IBM 360/75")
	b.Keying = Keying{CR: statusImplemented, LF: statusUnavailable, NL: statusImplemented, CRLF: statusUnavailable}
	c := form("Utah", "PDP-10")
	c.Keying = Keying{CR: statusMeaningless, LF: statusMeaningless, NL: statusUnavailable, CRLF: statusBlank}

	got := planned(t, Scenario{
		Invited:   []Invitation{one("UCLA", "SIGMA 7"), one("UCSB", "IBM 360/75"), one("Utah", "PDP-10")},
		Responses: []Response{a, b, c},
	})
	want := []Keyed{
		{Key: "CR", Implemented: 2, Meaningless: 1},
		{Key: "LF", Implemented: 1, Unavailable: 1, Meaningless: 1},
		{Key: "NL", Implemented: 1, Unavailable: 2},
		{Key: "CR,LF", Implemented: 1, Unavailable: 1, NotAnswered: 1},
	}
	if len(got.Keying) != len(want) {
		t.Fatalf("keying rows = %d, want %d", len(got.Keying), len(want))
	}
	for i, w := range want {
		if got.Keying[i] != w {
			t.Errorf("keying[%d] = %+v, want %+v", i, got.Keying[i], w)
		}
	}
	// Only the blank CR,LF answer makes a form incomplete.
	if got.Incomplete != 1 || got.Findings[2].Missing[0] != "question 3 CR,LF" {
		t.Errorf("incomplete=%d missing=%v", got.Incomplete, got.Findings[2].Missing)
	}
}

func TestWakeUpCharactersGroupTheSitesThatShareThem(t *testing.T) {
	a := form("Utah", "PDP-10")
	a.WakeUp = []string{"control C", "control Z"}
	b := form("SRI", "SDS 940")
	b.WakeUp = []string{"control C"}
	c := form("UCSB", "IBM 360/75")
	c.WakeUp = []string{"ATTN"}

	got := planned(t, Scenario{
		Invited:   []Invitation{one("Utah", "PDP-10"), one("SRI", "SDS 940"), one("UCSB", "IBM 360/75")},
		Responses: []Response{a, b, c},
	})
	want := []WakeUp{
		{Character: "ATTN", Sites: []string{"UCSB"}},
		{Character: "control C", Sites: []string{"SRI", "Utah"}},
		{Character: "control Z", Sites: []string{"Utah"}},
	}
	if len(got.WakeUps) != len(want) {
		t.Fatalf("wake-up rows = %+v, want %+v", got.WakeUps, want)
	}
	for i, w := range want {
		if got.WakeUps[i].Character != w.Character || got.WakeUps[i].SitesText() != strings.Join(w.Sites, ", ") {
			t.Errorf("wake-up[%d] = %+v, want %+v", i, got.WakeUps[i], w)
		}
	}
}

func TestMissingWakeUpAndTerminalTypeAreFindingsNotErrors(t *testing.T) {
	r := form("BBN", "PDP-10 (TENEX)")
	r.WakeUp = nil
	r.TerminalType = "   "
	got := planned(t, Scenario{
		Invited:   []Invitation{one("BBN", "PDP-10 (TENEX)")},
		Responses: []Response{r},
	})
	f := got.Findings[0]
	if f.Complete || len(f.Missing) != 2 ||
		f.Missing[0] != "question 3 terminal type" || f.Missing[1] != "question 4 wake-up characters" {
		t.Fatalf("missing = %v", f.Missing)
	}
	if len(got.WakeUps) != 0 {
		t.Errorf("wake-ups = %+v, want none", got.WakeUps)
	}
}

// manyResponses builds n invited HOSTs spread over sites of maxHosts each, plus
// a matching response for every one of them.
func manyResponses(n int) Scenario {
	var s Scenario
	for i := 0; i < n; i++ {
		site := fmt.Sprintf("Site %d", i/maxHosts)
		host := fmt.Sprintf("HOST %d", i)
		if i%maxHosts == 0 {
			s.Invited = append(s.Invited, Invitation{Site: site})
		}
		last := &s.Invited[len(s.Invited)-1]
		last.Hosts = append(last.Hosts, host)
		s.Responses = append(s.Responses, form(site, host))
	}
	return s
}

func TestRejections(t *testing.T) {
	valid := func() Scenario {
		return Scenario{
			Invited:   []Invitation{one("UCLA", "SIGMA 7"), one("SRI", "SDS 940")},
			Responses: []Response{form("UCLA", "SIGMA 7"), form("SRI", "SDS 940")},
		}
	}
	bend := func(f func(*Scenario)) Scenario {
		s := valid()
		f(&s)
		return s
	}
	cases := []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{
			name:     "no invited sites",
			scenario: bend(func(s *Scenario) { s.Invited = nil }),
			want:     "no invited sites",
		},
		{
			name:     "no responses at all",
			scenario: bend(func(s *Scenario) { s.Responses = nil }),
			want:     "no responses received",
		},
		{
			name:     "more than 100 responses",
			scenario: manyResponses(maxResponses + 1),
			want:     "at most 100 responses",
		},
		{
			name: "a site that was not invited",
			scenario: bend(func(s *Scenario) {
				s.Responses[1].Site = "RAND"
			}),
			want: `names installation "RAND", which was not invited`,
		},
		{
			name: "a HOST that was not invited at an invited site",
			scenario: bend(func(s *Scenario) {
				s.Responses[1].Host = "IBM 360/91"
			}),
			want: `"SRI" was not invited to answer for HOST "IBM 360/91"`,
		},
		{
			name:     "a blank installation name",
			scenario: bend(func(s *Scenario) { s.Responses[0].Site = "" }),
			want:     "installation name",
		},
		{
			name:     "a blank HOST name",
			scenario: bend(func(s *Scenario) { s.Responses[0].Host = "  " }),
			want:     "HOST name",
		},
		{
			name:     "a blank preparer name",
			scenario: bend(func(s *Scenario) { s.Responses[0].PreparedBy = "" }),
			want:     "preparer name",
		},
		{
			name:     "a question 1 answer outside the three allowed values",
			scenario: bend(func(s *Scenario) { s.Responses[0].Mode = "line at time" }),
			want:     `question 1 answer "line at time" is not`,
		},
		{
			name:     "a zero buffer size",
			scenario: bend(func(s *Scenario) { s.Responses[0].InputChars = 0 }),
			want:     "question 2 input buffer size 0 must be a positive",
		},
		{
			name:     "a negative buffer size",
			scenario: bend(func(s *Scenario) { s.Responses[0].OutputChars = -1 }),
			want:     "question 2 output buffer size -1 must be a positive",
		},
		{
			name:     "a buffer size above the stated bound",
			scenario: bend(func(s *Scenario) { s.Responses[0].InputChars = maxBuffer + 1 }),
			want:     "exceeds the 65535 character bound",
		},
		{
			name:     "a keying status outside the allowed set",
			scenario: bend(func(s *Scenario) { s.Responses[0].Keying.NL = "no meaning" }),
			want:     `question 3 NL status "no meaning" is not`,
		},
		{
			name: "two responses describing the same HOST",
			scenario: bend(func(s *Scenario) {
				s.Responses[1] = form("UCLA", "SIGMA 7")
			}),
			want: `two responses describe HOST "SIGMA 7" at "UCLA"`,
		},
		{
			name:     "a blank wake-up character",
			scenario: bend(func(s *Scenario) { s.Responses[0].WakeUp = []string{"control C", ""} }),
			want:     "wake-up character name",
		},
		{
			name:     "an invited site with no HOSTs",
			scenario: bend(func(s *Scenario) { s.Invited[0].Hosts = nil }),
			want:     `site "UCLA" must list 1..20 HOSTs`,
		},
		{
			name:     "the same site invited twice",
			scenario: bend(func(s *Scenario) { s.Invited = append(s.Invited, one("UCLA", "IBM 360/91")) }),
			want:     `site "UCLA" is invited twice`,
		},
		{
			name:     "the same HOST invited twice at one site",
			scenario: bend(func(s *Scenario) { s.Invited[0].Hosts = []string{"SIGMA 7", "SIGMA 7"} }),
			want:     `site "UCLA" lists HOST "SIGMA 7" twice`,
		},
		{
			name:     "a blank invited site name",
			scenario: bend(func(s *Scenario) { s.Invited[0].Site = "" }),
			want:     "site name",
		},
		{
			name:     "a blank invited HOST name",
			scenario: bend(func(s *Scenario) { s.Invited[0].Hosts = []string{" "} }),
			want:     "HOST name",
		},
		{
			name:     "more than 100 invited sites",
			scenario: bend(func(s *Scenario) { s.Invited = manyResponses(maxSites*maxHosts + maxHosts).Invited }),
			want:     "at most 100 invited sites",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := plan(tc.scenario)
			if err == nil {
				t.Fatalf("want an error containing %q, got none", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestExactlyMaxResponsesIsAccepted(t *testing.T) {
	got := planned(t, manyResponses(maxResponses))
	if got.Responded != maxResponses || len(got.NotResponded) != 0 {
		t.Fatalf("responded=%d not responded=%d", got.Responded, len(got.NotResponded))
	}
}

func TestHTMLEscapesSiteNames(t *testing.T) {
	r := form("<script>alert(1)</script>", "SIGMA 7")
	got := planned(t, Scenario{
		Invited:   []Invitation{one("<script>alert(1)</script>", "SIGMA 7")},
		Responses: []Response{r},
	})
	var b strings.Builder
	if err := page.Execute(&b, got); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if strings.Contains(b.String(), "<script>alert(1)</script>") {
		t.Error("site name was not escaped")
	}
	if !strings.Contains(b.String(), "&lt;script&gt;") {
		t.Error("escaped site name is missing from the page")
	}
}
