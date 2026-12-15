package main

import (
	"strings"
	"testing"
)

// Every test supplies its own as_of date. Nothing here reads the system clock.
const asOf = "1971-02-19"

func ready(name string) Site {
	return Site{Name: name, IMP: "connected", NCP: "working", Transcribed: true}
}
func debug(name string) Site  { return Site{Name: name, IMP: "connected", NCP: "in progress"} }
func absent(name string) Site { return Site{Name: name, IMP: "none", NCP: "none"} }

// base wraps sites and milestones in a scenario with a fixed as-of date.
func base(sites []Site, ms []Milestone) Scenario {
	return Scenario{AsOf: asOf, Sites: sites, Milestones: ms}
}

func mustPlan(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r
}

func TestReadinessLevels(t *testing.T) {
	cases := []struct {
		imp, ncp, level, contradiction string
	}{
		{"connected", "working", "ready", ""},
		{"connected", "in progress", "ncp in debug", ""},
		{"connected", "none", "imp connected, no ncp", ""},
		{"in progress", "none", "imp not connected", ""},
		{"none", "in progress", "imp not connected", ""},
		// The findings, not errors: an NCP cannot work over an IMP that is not
		// connected, so the pair of claims is contradictory.
		{"in progress", "working", "contradictory", `NCP reported working while the IMP is "in progress"`},
		{"none", "working", "contradictory", `NCP reported working while the IMP is "none"`},
	}
	for _, c := range cases {
		t.Run(c.imp+"/"+c.ncp, func(t *testing.T) {
			r := mustPlan(t, base(
				[]Site{{Name: "S", IMP: c.imp, NCP: c.ncp}},
				[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"S"}}},
			))
			got := r.Sites[0]
			if got.Level != c.level {
				t.Errorf("readiness = %q, want %q", got.Level, c.level)
			}
			if got.Contradiction != c.contradiction {
				t.Errorf("contradiction = %q, want %q", got.Contradiction, c.contradiction)
			}
			wantCount := 0
			if c.contradiction != "" {
				wantCount = 1
			}
			if r.Contradictions != wantCount {
				t.Errorf("contradictions = %d, want %d", r.Contradictions, wantCount)
			}
		})
	}
}

func TestContradictionDoesNotSatisfyAMilestone(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{{Name: "Claimant", IMP: "in progress", NCP: "working"}},
		[]Milestone{{Name: "Logger trial", Requires: "ncp working", Sites: []string{"Claimant"}}},
	))
	m := r.Milestones[0]
	if m.Met {
		t.Fatal("a contradictory claim must not satisfy a milestone")
	}
	if len(m.Blockers) != 1 || m.Blockers[0].Site != "Claimant" {
		t.Fatalf("blockers = %+v", m.Blockers)
	}
	const want = `NCP reported working while the IMP is "in progress", so the claim is not accepted`
	if m.Blockers[0].Reason != want {
		t.Errorf("reason = %q, want %q", m.Blockers[0].Reason, want)
	}
}

func TestMilestoneMetWhenEverySiteQualifies(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{ready("UCSB"), ready("RAND"), debug("UCLA")},
		[]Milestone{{Name: "RJE on the 360/75", Requires: "ncp working", Sites: []string{"UCSB", "RAND"}}},
	))
	m := r.Milestones[0]
	if !m.Met || len(m.Blockers) != 0 {
		t.Fatalf("met = %v, blockers = %+v", m.Met, m.Blockers)
	}
	if m.EarliestNote != "met as of 1971-02-19" {
		t.Errorf("note = %q", m.EarliestNote)
	}
	if m.Earliest != "" {
		t.Errorf("earliest = %q, want empty for a met milestone", m.Earliest)
	}
	if r.Unmet != 0 || r.Ready != 2 {
		t.Errorf("unmet = %d, ready = %d, want 0 and 2", r.Unmet, r.Ready)
	}
}

func TestUnmetMilestoneNamesExactlyTheBlockingSites(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{
			ready("Lincoln 360/67"),
			{Name: "UCLA", IMP: "connected", NCP: "in progress", Estimate: "1971-03-01"},
			{Name: "Harvard", IMP: "connected", NCP: "none", Estimate: "1971-04-19"},
			ready("Bystander"),
		},
		[]Milestone{{Name: "Logger trial", Requires: "ncp working", Sites: []string{"Lincoln 360/67", "UCLA", "Harvard"}}},
	))
	m := r.Milestones[0]
	if m.Met {
		t.Fatal("milestone must be unmet")
	}
	want := []Blocker{
		{Site: "UCLA", Reason: "NCP in progress", Estimate: "1971-03-01"},
		{Site: "Harvard", Reason: "NCP none", Estimate: "1971-04-19"},
	}
	if len(m.Blockers) != len(want) {
		t.Fatalf("blockers = %+v, want %+v", m.Blockers, want)
	}
	for i, w := range want {
		if m.Blockers[i] != w {
			t.Errorf("blocker %d = %+v, want %+v", i, m.Blockers[i], w)
		}
	}
	// The qualifying site and the site the milestone never named stay out.
	if r.Unmet != 1 {
		t.Errorf("unmet = %d, want 1", r.Unmet)
	}
}

func TestBlockerReasonCarriesTheSiteNote(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{{Name: "TX-2", IMP: "in progress", NCP: "none", Blocking: "errors with message IDs"}},
		[]Milestone{{Name: "All IMPs up", Requires: "imp connected", Sites: []string{"TX-2"}}},
	))
	const want = "IMP in progress (errors with message IDs)"
	if got := r.Milestones[0].Blockers[0].Reason; got != want {
		t.Errorf("reason = %q, want %q", got, want)
	}
}

func TestEarliestPossibleIsTheLatestBlockerEstimate(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{
			{Name: "Soon", IMP: "connected", NCP: "in progress", Estimate: "1971-03-01"},
			{Name: "Later", IMP: "connected", NCP: "in progress", Estimate: "1971-04-19"},
			{Name: "Middle", IMP: "connected", NCP: "in progress", Estimate: "1971-03-15"},
		},
		[]Milestone{{Name: "M", Requires: "ncp working", Sites: []string{"Soon", "Later", "Middle"}}},
	))
	m := r.Milestones[0]
	if m.Earliest != "1971-04-19" {
		t.Errorf("earliest = %q, want 1971-04-19 (the latest blocker estimate)", m.Earliest)
	}
	if m.EarliestNote != "the latest estimate among the blockers" {
		t.Errorf("note = %q", m.EarliestNote)
	}
}

func TestOneBlockerWithoutAnEstimateRemovesTheEarliestDate(t *testing.T) {
	// A single unknown makes the whole milestone unschedulable: the known
	// estimates cannot bound a date the unknown blocker might exceed.
	r := mustPlan(t, base(
		[]Site{
			{Name: "Dated", IMP: "connected", NCP: "in progress", Estimate: "1971-04-19"},
			{Name: "Undated", IMP: "none", NCP: "none"},
		},
		[]Milestone{{Name: "M", Requires: "ncp working", Sites: []string{"Dated", "Undated"}}},
	))
	m := r.Milestones[0]
	if m.Earliest != "" {
		t.Errorf("earliest = %q, want empty when a blocker has no estimate", m.Earliest)
	}
	if m.EarliestNote != "no earliest date: at least one blocker gave no estimate" {
		t.Errorf("note = %q", m.EarliestNote)
	}
	// The dated blocker's own estimate is still reported on its row.
	if m.Blockers[0].Estimate != "1971-04-19" || m.Blockers[1].Estimate != "" {
		t.Errorf("blocker estimates = %q, %q", m.Blockers[0].Estimate, m.Blockers[1].Estimate)
	}
}

func TestSitesWithoutAnEstimateAreListedInInputOrder(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{
			ready("Already up"),
			{Name: "Dated", IMP: "connected", NCP: "none", Estimate: "1971-03-01"},
			absent("Nothing planned"),
		},
		[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"Already up"}}},
	))
	want := []string{"Already up", "Nothing planned"}
	if len(r.NoEstimate) != 2 || r.NoEstimate[0] != want[0] || r.NoEstimate[1] != want[1] {
		t.Errorf("sites without an estimate = %v, want %v", r.NoEstimate, want)
	}
	if r.Sites[1].Days == nil || *r.Sites[1].Days != 10 {
		t.Errorf("days from as-of = %v, want 10", r.Sites[1].Days)
	}
	if r.Sites[0].Days != nil {
		t.Errorf("a site with no estimate must have no day count, got %v", *r.Sites[0].Days)
	}
}

func TestOverdueIsMeasuredFromTheAsOfDateOnly(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{
			{Name: "Slipped", IMP: "connected", NCP: "in progress", Estimate: "1971-01-15"},
			{Name: "Delivered late but up", IMP: "connected", NCP: "working", Estimate: "1971-01-15"},
		},
		[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"Slipped"}}},
	))
	if !r.Sites[0].Overdue {
		t.Error("an estimate before the as-of date on an unready site is overdue")
	}
	if *r.Sites[0].Days != -35 {
		t.Errorf("days = %d, want -35", *r.Sites[0].Days)
	}
	if r.Sites[1].Overdue {
		t.Error("a ready site is not overdue, whatever its old estimate said")
	}
}

func TestLeapDay(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{{Name: "S", IMP: "connected", NCP: "none", Estimate: "1972-02-29"}},
		[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"S"}}},
	))
	// 1972 is a leap year: 1971-02-19 to 1972-02-29 is 365 + 10 days.
	if got := *r.Sites[0].Days; got != 375 {
		t.Errorf("days to the 1972 leap day = %d, want 375", got)
	}
	if r.Sites[0].Estimate != "1972-02-29" {
		t.Errorf("estimate = %q", r.Sites[0].Estimate)
	}
	// 1971 is not a leap year, so the same day-of-month does not exist.
	if _, err := plan(base(
		[]Site{{Name: "S", IMP: "connected", NCP: "none", Estimate: "1971-02-29"}},
		[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"S"}}},
	)); err == nil {
		t.Error("1971-02-29 must be rejected")
	}
}

func TestExchangeClaims(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{
			{Name: "SRI-ARC", IMP: "connected", NCP: "working", Exchanged: []string{"Utah"}},
			{Name: "Utah", IMP: "connected", NCP: "in progress", Exchanged: []string{"SRI-ARC"}},
			{Name: "Claimant", IMP: "connected", NCP: "working", Exchanged: []string{"UCSB"}},
			{Name: "UCSB", IMP: "connected", NCP: "working"},
		},
		[]Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"UCSB"}}},
	))
	if len(r.OneSided) != 1 {
		t.Fatalf("one-sided claims = %+v, want exactly one", r.OneSided)
	}
	// Both names are reported, claimant first.
	if r.OneSided[0] != (Pair{A: "Claimant", B: "UCSB"}) {
		t.Errorf("one-sided claim = %+v, want Claimant -> UCSB", r.OneSided[0])
	}
	if len(r.Mutual) != 1 {
		t.Fatalf("mutual claims = %+v, want exactly one", r.Mutual)
	}
	// A mutual pair is reported once, not once per direction.
	if r.Mutual[0] != (Pair{A: "SRI-ARC", B: "Utah"}) {
		t.Errorf("mutual claim = %+v", r.Mutual[0])
	}
}

func TestRejections(t *testing.T) {
	ok := []Site{ready("S")}
	okMiles := []Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"S"}}}
	cases := []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{"no as-of date", Scenario{Sites: ok, Milestones: okMiles}, "as_of"},
		{"blank as-of date", Scenario{AsOf: "   ", Sites: ok, Milestones: okMiles}, "as_of"},
		{"unparsable as-of date", Scenario{AsOf: "19 February 1971", Sites: ok, Milestones: okMiles}, "not a YYYY-MM-DD date"},
		{"non-canonical as-of date", Scenario{AsOf: "1971-2-19", Sites: ok, Milestones: okMiles}, "not a YYYY-MM-DD date"},
		{"no sites", base(nil, okMiles), "at least one site"},
		{"too many sites", base(manySites(51), []Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"site 1"}}}), "at most 50 sites"},
		{"blank site name", base([]Site{{Name: " ", IMP: "connected", NCP: "working"}}, okMiles), "blank name"},
		{"duplicate site name", base([]Site{ready("S"), ready("S")}, okMiles), "listed twice"},
		{"unknown IMP state", base([]Site{{Name: "S", IMP: "up", NCP: "working"}}, okMiles), "IMP state"},
		{"unknown NCP state", base([]Site{{Name: "S", IMP: "connected", NCP: "debugged"}}, okMiles), "NCP state"},
		{"empty IMP state", base([]Site{{Name: "S", NCP: "none"}}, okMiles), "IMP state"},
		{"unparsable estimate", base([]Site{{Name: "S", IMP: "connected", NCP: "none", Estimate: "March 1971"}}, okMiles), "not a YYYY-MM-DD date"},
		{"impossible estimate", base([]Site{{Name: "S", IMP: "connected", NCP: "none", Estimate: "1971-13-01"}}, okMiles), "not a YYYY-MM-DD date"},
		{"no milestones", base(ok, nil), "at least one milestone"},
		{"too many milestones", base(ok, manyMilestones(21)), "at most 20 milestones"},
		{"blank milestone name", base(ok, []Milestone{{Name: "", Requires: "imp connected", Sites: []string{"S"}}}), "blank name"},
		{"milestone with no sites", base(ok, []Milestone{{Name: "M", Requires: "imp connected"}}), "requires no sites"},
		{"unknown capability", base(ok, []Milestone{{Name: "M", Requires: "logger working", Sites: []string{"S"}}}), "not imp connected or ncp working"},
		{"milestone names an unknown site", base(ok, []Milestone{{Name: "M", Requires: "imp connected", Sites: []string{"Elsewhere"}}}), `unknown site "Elsewhere"`},
		{"exchange with an unknown site", base([]Site{{Name: "S", IMP: "connected", NCP: "working", Exchanged: []string{"Elsewhere"}}}, okMiles), `unknown site "Elsewhere"`},
		{"exchange with itself", base([]Site{{Name: "S", IMP: "connected", NCP: "working", Exchanged: []string{"S"}}}, okMiles), "with itself"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.scenario)
			if err == nil {
				t.Fatalf("plan accepted %s: %+v", c.name, r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestBoundsAreInclusive(t *testing.T) {
	if _, err := plan(base(manySites(50), manyMilestones(20))); err != nil {
		t.Errorf("50 sites and 20 milestones must be accepted: %v", err)
	}
}

func manySites(n int) []Site {
	sites := make([]Site, n)
	for i := range sites {
		sites[i] = ready(name(i))
	}
	return sites
}

func manyMilestones(n int) []Milestone {
	ms := make([]Milestone, n)
	for i := range ms {
		ms[i] = Milestone{Name: name(i), Requires: "ncp working", Sites: []string{name(0)}}
	}
	return ms
}

func name(i int) string { return "site " + string(rune('a'+i%26)) + strings.Repeat("'", i/26) }

func TestHTMLEscapesSiteNames(t *testing.T) {
	r := mustPlan(t, base(
		[]Site{{Name: "<script>alert(1)</script>", IMP: "connected", NCP: "working"}},
		[]Milestone{{Name: "M", Requires: "ncp working", Sites: []string{"<script>alert(1)</script>"}}},
	))
	var sb strings.Builder
	if err := page.Execute(&sb, r); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if strings.Contains(sb.String(), "<script>alert(1)</script>") {
		t.Error("site names must be escaped in the HTML report")
	}
	if !strings.Contains(sb.String(), "&lt;script&gt;") {
		t.Error("escaped site name missing from the HTML report")
	}
}
