package main

import (
	"strings"
	"testing"
)

// Every test supplies its own as-of date. Nothing here reads the system clock.
const (
	asOf   = "1971-04-15"
	target = "1971-09-01"
)

// all seven keys, as a scenario must list them.
var allKeys = []string{"ncp", "user_telnet", "server_telnet", "connecting_doc", "accounts_doc", "services_doc", "regular_operation"}

// full returns a site with every deliverable filed on the given date.
func full(name, date string) Site {
	filed := make(map[string]string, len(allKeys))
	for _, k := range allKeys {
		filed[k] = date
	}
	return Site{Name: name, Liaison: name + " liaison", Filed: filed}
}

func site(name string, filed map[string]string) Site {
	return Site{Name: name, Liaison: name + " liaison", Filed: filed}
}

func base(sites ...Site) Scenario {
	return Scenario{AsOf: asOf, Target: target, Deliverables: allKeys, Sites: sites}
}

func mustPlan(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return r
}

func keysOf(f []Filing) []string {
	out := make([]string, 0, len(f))
	for _, x := range f {
		out = append(out, x.Key)
	}
	return out
}

func TestEveryDeliverableFiledIsComplete(t *testing.T) {
	r := mustPlan(t, base(full("UCLA", "1971-06-01")))
	row := r.Sites[0]
	if !row.Complete {
		t.Errorf("complete = false, want true (missing %v)", row.Missing)
	}
	if row.NothingFiled {
		t.Error("nothing_filed = true for a site with all seven filed")
	}
	if len(row.Filed) != 7 || len(row.Missing) != 0 {
		t.Errorf("filed %d, missing %d, want 7 and 0", len(row.Filed), len(row.Missing))
	}
	if row.Latest != "1971-06-01" {
		t.Errorf("latest = %q, want 1971-06-01", row.Latest)
	}
	if r.Complete != 1 {
		t.Errorf("complete_sites = %d, want 1", r.Complete)
	}
	if len(r.Chase) != 0 {
		t.Errorf("chase list = %+v, want empty", r.Chase)
	}
}

func TestMissingDeliverablesAreNamedExactly(t *testing.T) {
	r := mustPlan(t, base(site("SRI", map[string]string{
		"ncp": "1971-05-03", "user_telnet": "1971-05-10", "server_telnet": "1971-06-01",
		"connecting_doc": "1971-06-14", "accounts_doc": "1971-06-14",
	})))
	row := r.Sites[0]
	if row.Complete {
		t.Error("complete = true with two deliverables unfiled")
	}
	got := strings.Join(row.Missing, ",")
	if got != "services_doc,regular_operation" {
		t.Errorf("missing = %q, want services_doc,regular_operation (printed order)", got)
	}
	if len(row.Filed) != 5 {
		t.Errorf("filed = %d, want 5", len(row.Filed))
	}
}

func TestNothingFiledAtAll(t *testing.T) {
	r := mustPlan(t, base(Site{Name: "MIT", Liaison: "MIT liaison"}))
	row := r.Sites[0]
	if !row.NothingFiled || row.Complete || len(row.Missing) != 7 || row.Latest != "" {
		t.Fatalf("row = %+v, want nothing filed, all seven missing, no latest date", row)
	}
	if r.Unfiled != 1 {
		t.Errorf("sites_with_nothing_filed = %d, want 1", r.Unfiled)
	}
	if len(r.Chase) != 1 || r.Chase[0].Reasons[0] != "has filed no schedule at all" {
		t.Errorf("chase = %+v, want one entry saying nothing was filed", r.Chase)
	}
}

// A date one day before the as-of date is a missed commitment; one day after is
// not; a date equal to the as-of date is due that day and is NOT missed.
func TestMissedCommitmentBoundary(t *testing.T) {
	cases := []struct {
		date   string
		missed bool
	}{
		{"1971-04-14", true},
		{"1971-04-15", false},
		{"1971-04-16", false},
	}
	for _, c := range cases {
		t.Run(c.date, func(t *testing.T) {
			r := mustPlan(t, base(full("S", c.date)))
			row := r.Sites[0]
			if c.missed {
				if len(row.Missed) != 7 || r.Missed != 7 {
					t.Fatalf("missed = %v (report total %d), want all seven missed", keysOf(row.Missed), r.Missed)
				}
				if len(r.Chase) != 1 {
					t.Fatalf("chase = %+v, want the site chased for a past commitment", r.Chase)
				}
			} else {
				if len(row.Missed) != 0 || r.Missed != 0 {
					t.Fatalf("missed = %v, want none for %s against as-of %s", keysOf(row.Missed), c.date, asOf)
				}
				if len(r.Chase) != 0 {
					t.Fatalf("chase = %+v, want empty", r.Chase)
				}
			}
		})
	}
}

func TestBeyondTargetDate(t *testing.T) {
	r := mustPlan(t, base(site("RAND", map[string]string{
		"ncp": "1971-05-03", "regular_operation": "1971-11-01",
	})))
	got := keysOf(r.Sites[0].BeyondTarget)
	if len(got) != 1 || got[0] != "regular_operation" {
		t.Errorf("beyond_target = %v, want [regular_operation] against target %s", got, target)
	}
}

func TestQuestionableOrdering(t *testing.T) {
	cases := []struct {
		name        string
		filed       map[string]string
		wantFlagged []string
	}{
		{"user-Telnet before the NCP", map[string]string{"ncp": "1971-06-01", "user_telnet": "1971-05-03"}, []string{"user_telnet"}},
		{"the reverse is fine", map[string]string{"ncp": "1971-05-03", "user_telnet": "1971-06-01"}, nil},
		{"same day is fine", map[string]string{"ncp": "1971-05-03", "user_telnet": "1971-05-03"}, nil},
		{"server-Telnet before the NCP", map[string]string{"ncp": "1971-06-01", "server_telnet": "1971-05-03"}, []string{"server_telnet"}},
		{"both Telnets before the NCP", map[string]string{"ncp": "1971-06-01", "user_telnet": "1971-05-03", "server_telnet": "1971-05-04"}, []string{"user_telnet", "server_telnet"}},
		{"no NCP date to compare against", map[string]string{"user_telnet": "1971-05-03"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := mustPlan(t, base(site("S", c.filed)))
			row := r.Sites[0]
			if len(row.Ordering) != len(c.wantFlagged) {
				t.Fatalf("questionable ordering = %v, want %d entries for %v", row.Ordering, len(c.wantFlagged), c.wantFlagged)
			}
			for i, key := range c.wantFlagged {
				if !strings.Contains(row.Ordering[i], key) {
					t.Errorf("ordering[%d] = %q, want it to name %s", i, row.Ordering[i], key)
				}
			}
			want := 0
			if len(c.wantFlagged) > 0 {
				want = 1
			}
			if r.Questionable != want {
				t.Errorf("sites_with_questionable_ordering = %d, want %d", r.Questionable, want)
			}
		})
	}
}

// Questionable ordering on its own does not chase a site: RFC 111 states no
// ordering requirement, so the inference alone is not a demand for a schedule.
func TestOrderingAloneDoesNotChase(t *testing.T) {
	s := full("UCSB", "1971-06-01")
	s.Filed["user_telnet"] = "1971-05-03"
	r := mustPlan(t, base(s))
	if len(r.Sites[0].Ordering) != 1 {
		t.Fatalf("ordering = %v, want one entry", r.Sites[0].Ordering)
	}
	if len(r.Chase) != 0 {
		t.Errorf("chase = %+v, want empty for a complete site with only questionable ordering", r.Chase)
	}
}

func TestPerDeliverableEarliestAndLatest(t *testing.T) {
	r := mustPlan(t, base(
		site("A", map[string]string{"ncp": "1971-05-03"}),
		site("B", map[string]string{"ncp": "1971-04-19"}),
		site("C", map[string]string{"ncp": "1971-06-30", "user_telnet": "1971-07-01"}),
		Site{Name: "D", Liaison: "D liaison"},
	))
	byKeyReport := map[string]DeliverableReport{}
	for _, d := range r.Deliverables {
		byKeyReport[d.Key] = d
	}
	if len(r.Deliverables) != 7 {
		t.Fatalf("deliverables = %d, want 7", len(r.Deliverables))
	}
	ncp := byKeyReport["ncp"]
	if ncp.FiledCount != 3 || ncp.SiteCount != 4 {
		t.Errorf("ncp filed %d of %d, want 3 of 4", ncp.FiledCount, ncp.SiteCount)
	}
	if ncp.Earliest != "1971-04-19" || ncp.Latest != "1971-06-30" {
		t.Errorf("ncp earliest/latest = %q/%q, want 1971-04-19/1971-06-30", ncp.Earliest, ncp.Latest)
	}
	if strings.Join(ncp.Pending, ",") != "D" {
		t.Errorf("ncp pending = %v, want [D]", ncp.Pending)
	}
	ut := byKeyReport["user_telnet"]
	if ut.FiledCount != 1 || ut.Earliest != "1971-07-01" || ut.Latest != "1971-07-01" {
		t.Errorf("user_telnet = %+v, want one filing dated 1971-07-01 both ways", ut)
	}
	none := byKeyReport["services_doc"]
	if none.FiledCount != 0 || none.Earliest != "" || none.Latest != "" {
		t.Errorf("services_doc = %+v, want no filings and no dates", none)
	}
	if strings.Join(none.Pending, ",") != "A,B,C,D" {
		t.Errorf("services_doc pending = %v, want all four sites in input order", none.Pending)
	}
}

// The duplicate (e) is reproduced, not renumbered, and keys stay unique.
func TestSourceQuirkAndUniqueKeys(t *testing.T) {
	r := mustPlan(t, base(full("S", "1971-06-01")))
	if !strings.Contains(r.SourceQuirk, `"(e)"`) {
		t.Errorf("source_quirk = %q, want it to report the duplicate (e)", r.SourceQuirk)
	}
	labels, keys := map[string]int{}, map[string]bool{}
	for _, d := range r.Deliverables {
		labels[d.Label]++
		if keys[d.Key] {
			t.Fatalf("deliverable key %q is not unique", d.Key)
		}
		keys[d.Key] = true
	}
	if labels["(e)"] != 1 {
		t.Errorf("published letters = %v; the fifth item keeps the bare (e)", labels)
	}
	if r.Deliverables[6].Key != "regular_operation" || !strings.Contains(r.Deliverables[6].Label, "(e)") {
		t.Errorf("seventh item = %+v, want regular_operation still labelled with the published (e)", r.Deliverables[6])
	}
}

func TestChaseListIsExactlyTheSitesWithFindings(t *testing.T) {
	clean := full("Clean", "1971-06-01")
	missedOnly := full("Missed", "1971-06-01")
	missedOnly.Filed["ncp"] = "1971-01-04"
	r := mustPlan(t, base(
		clean,
		missedOnly,
		site("Partial", map[string]string{"ncp": "1971-05-03"}),
		Site{Name: "Silent", Liaison: "Silent liaison"},
	))
	var got []string
	for _, c := range r.Chase {
		got = append(got, c.Site)
		if c.Liaison != c.Site+" liaison" {
			t.Errorf("chase entry %q carries liaison %q", c.Site, c.Liaison)
		}
		if len(c.Reasons) == 0 {
			t.Errorf("chase entry %q has no reason", c.Site)
		}
	}
	if strings.Join(got, ",") != "Missed,Partial,Silent" {
		t.Errorf("chase list = %v, want Missed,Partial,Silent in input order", got)
	}
}

func TestLeapDayParses(t *testing.T) {
	r := mustPlan(t, Scenario{AsOf: "1972-02-29", Target: "1972-03-01", Deliverables: allKeys,
		Sites: []Site{site("S", map[string]string{"ncp": "1972-02-29", "user_telnet": "1972-02-28"})}})
	if r.AsOf != "1972-02-29" {
		t.Errorf("as_of = %q, want the leap day", r.AsOf)
	}
	row := r.Sites[0]
	if len(row.Missed) != 1 || row.Missed[0].Date != "1972-02-28" {
		t.Errorf("missed = %v, want the 28th missed against a leap-day as-of", keysOf(row.Missed))
	}
	if row.Latest != "1972-02-29" {
		t.Errorf("latest = %q, want 1972-02-29", row.Latest)
	}
}

func TestRejections(t *testing.T) {
	short := allKeys[:6]
	cases := []struct {
		name     string
		scenario Scenario
		want     string
	}{
		{"no sites", Scenario{AsOf: asOf, Deliverables: allKeys}, "at least one site"},
		{"more than fifty sites", func() Scenario {
			s := Scenario{AsOf: asOf, Deliverables: allKeys}
			for i := 0; i < 51; i++ {
				s.Sites = append(s.Sites, Site{Name: string(rune('A'+i%26)) + strings.Repeat("x", i), Liaison: "L"})
			}
			return s
		}(), "at most 50 sites"},
		{"blank site name", base(Site{Name: "  ", Liaison: "L"}), "blank name"},
		{"blank liaison", base(Site{Name: "S", Liaison: " "}), "blank liaison"},
		{"missing liaison", base(Site{Name: "S"}), "blank liaison"},
		{"unparseable as-of", Scenario{AsOf: "31 March 1971", Deliverables: allKeys, Sites: []Site{full("S", "1971-06-01")}}, "not a YYYY-MM-DD date"},
		{"unpadded as-of", Scenario{AsOf: "1971-4-15", Deliverables: allKeys, Sites: []Site{full("S", "1971-06-01")}}, "not a YYYY-MM-DD date"},
		{"unparseable target", Scenario{AsOf: asOf, Target: "soon", Deliverables: allKeys, Sites: []Site{full("S", "1971-06-01")}}, "not a YYYY-MM-DD date"},
		{"unparseable filed date", base(site("S", map[string]string{"ncp": "1971-06-31"})), "not a YYYY-MM-DD date"},
		{"non-leap 29 February", base(site("S", map[string]string{"ncp": "1971-02-29"})), "not a YYYY-MM-DD date"},
		{"filed date for an unknown deliverable", base(site("S", map[string]string{"telnet": "1971-06-01"})), "not one of the seven"},
		{"duplicate site", base(full("S", "1971-06-01"), full("S", "1971-07-01")), "listed twice"},
		{"no deliverables", Scenario{AsOf: asOf, Sites: []Site{full("S", "1971-06-01")}}, "got none"},
		{"fewer than seven deliverables", Scenario{AsOf: asOf, Deliverables: short, Sites: []Site{full("S", "1971-06-01")}}, "names 7 deliverables, got 6"},
		{"a deliverable that is not one of the seven", Scenario{AsOf: asOf, Deliverables: append(append([]string{}, short...), "demonstration"), Sites: []Site{full("S", "1971-06-01")}}, "not one of the seven"},
		{"the same deliverable twice", Scenario{AsOf: asOf, Deliverables: append(append([]string{}, short...), "ncp"), Sites: []Site{full("S", "1971-06-01")}}, "listed twice"},
		{"missing as-of date", Scenario{Deliverables: allKeys, Sites: []Site{full("S", "1971-06-01")}}, `needs an "as_of" date`},
		{"blank as-of date", Scenario{AsOf: "   ", Deliverables: allKeys, Sites: []Site{full("S", "1971-06-01")}}, `needs an "as_of" date`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.scenario)
			if err == nil {
				t.Fatalf("plan accepted %s and returned %+v", c.name, r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to contain %q", err, c.want)
			}
			if len(r.Sites) != 0 || len(r.Deliverables) != 0 {
				t.Errorf("rejected input returned a populated report: %+v", r)
			}
		})
	}
}

// Fifty sites are accepted; the cap is on the fifty-first.
func TestFiftySitesAccepted(t *testing.T) {
	s := Scenario{AsOf: asOf, Deliverables: allKeys}
	for i := 0; i < 50; i++ {
		s.Sites = append(s.Sites, full(strings.Repeat("x", i+1), "1971-06-01"))
	}
	r := mustPlan(t, s)
	if len(r.Sites) != 50 || r.Complete != 50 {
		t.Errorf("sites = %d, complete = %d, want 50 and 50", len(r.Sites), r.Complete)
	}
}

func TestHTMLEscapesSiteNames(t *testing.T) {
	r := mustPlan(t, base(site(`<script>alert("x")</script>`, map[string]string{"ncp": "1971-05-03"})))
	var out strings.Builder
	if err := page.Execute(&out, r); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if strings.Contains(out.String(), "<script>") {
		t.Error("site name was not escaped in the HTML report")
	}
}
