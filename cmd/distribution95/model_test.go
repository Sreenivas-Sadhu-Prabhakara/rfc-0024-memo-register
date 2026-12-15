package main

import (
	"fmt"
	"strings"
	"testing"
)

func site(name, liaison, receiver string, distance int) Site {
	return Site{Name: name, Liaison: liaison, Receiver: receiver, Distance: distance}
}
func at(name, where string) Person { return Person{Name: name, AtSite: true, Site: where} }
func away(name string) Person      { return Person{Name: name} }
func resolve(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Rule 1: appointed wins, otherwise the current note receiver, otherwise nobody.
func TestRuleOneContactResolution(t *testing.T) {
	for _, c := range []struct {
		name            string
		liaison         string
		receiver        string
		contact, source string
		mailClass       string
	}{
		{"appointed liaison is kept", "Robert Kahn", "", "Robert Kahn", "appointed", "first class"},
		{"appointed liaison wins over a receiver", "Robert Kahn", "Dan Murphy", "Robert Kahn", "appointed", "first class"},
		{"no liaison inherits the receiver", "", "Dan Murphy", "Dan Murphy", "inherited", "first class"},
		{"neither is missing entirely", "", "", "", "missing", "none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := resolve(t, Scenario{Sites: []Site{site("BBN", c.liaison, c.receiver, 0)}, Threshold: 1000})
			got := r.Sites[0]
			if got.Contact != c.contact || got.Source != c.source || got.MailClass != c.mailClass {
				t.Fatalf("got %+v, want contact %q source %q class %q", got, c.contact, c.source, c.mailClass)
			}
			missing := len(r.Missing) == 1 && r.Missing[0] == "BBN"
			if missing != (c.source == "missing") {
				t.Fatalf("sites_without_any_contact = %v for source %q", r.Missing, c.source)
			}
			if c.source == "missing" && len(r.Recipients) != 0 {
				t.Fatalf("a site with no contact must contribute no recipient, got %+v", r.Recipients)
			}
		})
	}
}

// Rule 2: contacts plus people not at a site; everyone else at a site is dropped.
func TestRuleTwoRecipientsAndDrops(t *testing.T) {
	r := resolve(t, Scenario{
		Sites: []Site{
			site("BBN", "Robert Kahn", "", 2700),
			site("SUHP", "", "Edward A. Feigenbaum", 10),
			site("RADC", "", "", 2560),
		},
		MailingList: []Person{
			away("Alfred Cocanower"),
			at("Robert Kahn", "BBN"),
			at("Dan Murphy", "BBN"),
			at("Edward A. Feigenbaum", "SUHP"),
			at("Thomas Lawrence", "RADC"),
		},
		Threshold: 1000,
	})
	wantRecipients := []Recipient{
		{Name: "Robert Kahn", Reason: "technical liaison contact", Sites: []string{"BBN"}},
		{Name: "Edward A. Feigenbaum", Reason: "technical liaison contact", Sites: []string{"SUHP"}},
		{Name: "Alfred Cocanower", Reason: "not at a site"},
	}
	if len(r.Recipients) != len(wantRecipients) {
		t.Fatalf("recipients = %+v", r.Recipients)
	}
	for i, want := range wantRecipients {
		got := r.Recipients[i]
		if got.Name != want.Name || got.Reason != want.Reason || got.SiteList() != want.SiteList() {
			t.Fatalf("recipient %d = %+v, want %+v", i, got, want)
		}
	}
	wantDropped := []Dropped{
		{Name: "Dan Murphy", Site: "BBN", Contact: "Robert Kahn"},
		{Name: "Thomas Lawrence", Site: "RADC"},
	}
	if len(r.Dropped) != len(wantDropped) {
		t.Fatalf("dropped = %+v", r.Dropped)
	}
	for i, want := range wantDropped {
		if r.Dropped[i] != want {
			t.Fatalf("dropped %d = %+v, want %+v", i, r.Dropped[i], want)
		}
	}
	for _, rec := range r.Recipients {
		if rec.Name == "Dan Murphy" || rec.Name == "Thomas Lawrence" {
			t.Fatalf("%q is dropped and must not be a recipient", rec.Name)
		}
	}
	if r.Dropped[1].ContactText() != "that site has no contact at all" {
		t.Fatalf("ContactText = %q", r.Dropped[1].ContactText())
	}
}

func TestDualRoleAndUngroupedSite(t *testing.T) {
	r := resolve(t, Scenario{
		Sites: []Site{
			site("SRI-ARC", "John T. Melvin", "", 0),
			site("SRAI", "John T. Melvin", "", 0),
			site("ILL", "James Madden", "", 1830),
		},
		Groups:    []Group{{Number: "Enterprise 1074", Sites: []string{"ILL"}}},
		Threshold: 1000,
	})
	if len(r.DualRole) != 1 || r.DualRole[0].Name != "John T. Melvin" || r.DualRole[0].SiteList() != "SRI-ARC, SRAI" {
		t.Fatalf("liaison_for_multiple_sites = %+v", r.DualRole)
	}
	if len(r.Recipients) != 2 {
		t.Fatalf("a person covering two sites gets one copy, got %+v", r.Recipients)
	}
	if strings.Join(r.NoGroup, ",") != "SRI-ARC,SRAI" {
		t.Fatalf("sites_in_no_dialling_group = %v", r.NoGroup)
	}
	if r.Sites[0].GroupText() != "in no dialling group" || r.Sites[2].GroupText() != "Enterprise 1074" {
		t.Fatalf("group text = %q / %q", r.Sites[0].GroupText(), r.Sites[2].GroupText())
	}
	if len(r.Groups) != 1 || r.Groups[0] != (GroupCount{Number: "Enterprise 1074", Sites: 1}) {
		t.Fatalf("dialling_group_site_counts = %+v", r.Groups)
	}
}

// Rule 4: at exactly the threshold the mailing falls to airmail.
func TestRuleFourMailClassThresholdBoundary(t *testing.T) {
	for _, c := range []struct {
		distance  int
		mailClass string
		airmail   int
		first     int
	}{
		{999, "first class", 0, 1},
		{1000, "airmail", 1, 0},
		{1001, "airmail", 1, 0},
	} {
		t.Run(fmt.Sprint(c.distance), func(t *testing.T) {
			r := resolve(t, Scenario{Sites: []Site{site("UTAH", "Barry D. Wessler", "", c.distance)}, Threshold: 1000})
			if r.Sites[0].MailClass != c.mailClass || r.Airmail != c.airmail || r.FirstClass != c.first {
				t.Fatalf("distance %d: class %q airmail %d first %d", c.distance, r.Sites[0].MailClass, r.Airmail, r.FirstClass)
			}
		})
	}
}

func many(n int, people bool) Scenario {
	s := Scenario{}
	for i := 0; i < n; i++ {
		s.Sites = append(s.Sites, site(fmt.Sprintf("S%d", i), fmt.Sprintf("Liaison %d", i), "", 0))
		if people {
			s.Sites[i].Receiver = fmt.Sprintf("Receiver %d", i)
		}
	}
	return s
}

func TestRejections(t *testing.T) {
	ok := Scenario{Sites: []Site{site("BBN", "Robert Kahn", "", 0)}}
	crowd := many(100, true)
	for i := 0; i < 101; i++ {
		crowd.MailingList = append(crowd.MailingList, away(fmt.Sprintf("Guest %d", i)))
	}
	for _, c := range []struct {
		name string
		s    Scenario
	}{
		{"no sites", Scenario{MailingList: []Person{away("Alfred Cocanower")}}},
		{"more than 100 sites", many(101, false)},
		{"blank site name", Scenario{Sites: []Site{site("   ", "Robert Kahn", "", 0)}}},
		{"blank liaison name", Scenario{Sites: []Site{site("BBN", "  ", "", 0)}}},
		{"blank receiver name", Scenario{Sites: []Site{site("BBN", "", "  ", 0)}}},
		{"blank mailing-list name", Scenario{Sites: ok.Sites, MailingList: []Person{away(" ")}}},
		{"mailing-list entry at an unknown site", Scenario{Sites: ok.Sites, MailingList: []Person{at("Dan Murphy", "MAC")}}},
		{"mailing-list entry at a site with no site named", Scenario{Sites: ok.Sites, MailingList: []Person{at("Dan Murphy", "")}}},
		{"mailing-list entry not at a site naming a site", Scenario{Sites: ok.Sites, MailingList: []Person{{Name: "Dan Murphy", Site: "BBN"}}}},
		{"dialling group with no sites", Scenario{Sites: ok.Sites, Groups: []Group{{Number: "Enterprise 0740"}}}},
		{"dialling group with a blank number", Scenario{Sites: ok.Sites, Groups: []Group{{Number: " ", Sites: []string{"BBN"}}}}},
		{"dialling group naming an unknown site", Scenario{Sites: ok.Sites, Groups: []Group{{Number: "Enterprise 0740", Sites: []string{"MAC"}}}}},
		{"site listed in two dialling groups", Scenario{Sites: ok.Sites, Groups: []Group{
			{Number: "Enterprise 0740", Sites: []string{"BBN"}},
			{Number: "Zenith 9-0740", Sites: []string{"BBN"}},
		}}},
		{"site listed twice in one dialling group", Scenario{Sites: ok.Sites, Groups: []Group{{Number: "Enterprise 0740", Sites: []string{"BBN", "BBN"}}}}},
		{"duplicate site name", Scenario{Sites: []Site{site("BBN", "Robert Kahn", "", 0), site("BBN", "Dan Murphy", "", 0)}}},
		{"negative distance", Scenario{Sites: []Site{site("BBN", "Robert Kahn", "", -1)}}},
		{"negative threshold", Scenario{Sites: ok.Sites, Threshold: -1}},
		{"more than 300 people in total", crowd},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.s)
			if err == nil {
				t.Fatalf("expected an error, got %+v", r)
			}
			if r.Sites != nil || r.Recipients != nil {
				t.Fatalf("a rejected scenario must return a zero report, got %+v", r)
			}
		})
	}
}

func TestAcceptsLargestConfiguredInput(t *testing.T) {
	s := many(100, true)
	for i := 0; i < 100; i++ {
		s.MailingList = append(s.MailingList, away(fmt.Sprintf("Guest %d", i)))
	}
	r := resolve(t, s)
	if len(r.Sites) != 100 || len(r.Recipients) != 200 || len(r.Missing) != 0 {
		t.Fatalf("sites %d recipients %d missing %d", len(r.Sites), len(r.Recipients), len(r.Missing))
	}
}

func TestHTMLEscapesNames(t *testing.T) {
	var out strings.Builder
	r := resolve(t, Scenario{
		Sites:       []Site{site("<script>BBN", "Robert & Kahn", "", 0)},
		MailingList: []Person{away("O'Sullivan <b>")},
	})
	if err := page.Execute(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Contains(html, "<script>BBN") || strings.Contains(html, "Robert & Kahn") || strings.Contains(html, "<b>") {
		t.Fatal("unescaped name reached the report")
	}
	if !strings.Contains(html, "&lt;script&gt;BBN") || !strings.Contains(html, "obsoleted by RFC 155") {
		t.Fatalf("report body unexpected: %q", html)
	}
}
