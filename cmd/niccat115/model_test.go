package main

import (
	"bytes"
	"strings"
	"testing"
)

func num(n int) *int { return &n }

func item(id string, nic *int, kind, title, issued string) Item {
	return Item{ID: id, NIC: nic, Kind: kind, Title: title, Issued: issued}
}

func ok(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDuplicateNICNumberNamesBothItems(t *testing.T) {
	r := ok(t, Scenario{Items: []Item{
		item("a", num(5822), "rfc", "Policies on Handling Documents", "1971-04-16"),
		item("b", num(5822), "letter", "Transmittal letter", "1971-04-16"),
		item("c", num(5826), "rfc", "Official Protocol comments", "1971-04-07"),
	}})
	if len(r.DuplicateNIC) != 1 {
		t.Fatalf("want one duplicate group, got %d: %v", len(r.DuplicateNIC), r.DuplicateNIC)
	}
	d := r.DuplicateNIC[0]
	if d.NIC != 5822 {
		t.Fatalf("want NIC 5822, got %d", d.NIC)
	}
	if strings.Join(d.IDs, ",") != "a,b" {
		t.Fatalf("want ids a,b got %v", d.IDs)
	}
	if strings.Join(d.Titles, "|") != "Policies on Handling Documents|Transmittal letter" {
		t.Fatalf("both titles must be reported, got %v", d.Titles)
	}
	if r.Defects != 1 {
		t.Fatalf("want 1 defect, got %d", r.Defects)
	}
}

func TestLimitationNoticeQuotedAndPolicyOutcomeRecorded(t *testing.T) {
	const notice = "This material has not been reviewed for public release and is intended only for use with the ARPA network. It should not be quoted or cited in any publication not related to the ARPA network."
	one := item("rfc110", num(5809), "rfc", "IBM 2741 Terminal Conventions", "1971-03-25")
	one.Notice = notice
	one.RFC = num(110)
	r := ok(t, Scenario{Items: []Item{one, item("rfc111", num(5815), "rfc", "Pressure from the Chairman", "1971-03-31")}})
	if len(r.Limitations) != 1 {
		t.Fatalf("want one notice, got %d", len(r.Limitations))
	}
	got := r.Limitations[0]
	if got.Notice != notice {
		t.Fatalf("notice must be quoted verbatim, got %q", got.Notice)
	}
	if got.Outcome != "presumed not to apply to NIC handling" {
		t.Fatalf("want the RFC 115 policy outcome, got %q", got.Outcome)
	}
	if got.NICText != "5809" || got.ID != "rfc110" {
		t.Fatalf("notice must be attributed to its item, got %+v", got)
	}
	// A notice is never a defect: the policy resolves it.
	if r.Defects != 0 {
		t.Fatalf("a limitation notice must not count as a defect, got %d", r.Defects)
	}
	if !strings.Contains(r.PolicyNote, "presumed not to apply") {
		t.Fatalf("policy note missing: %q", r.PolicyNote)
	}
	if r.Register[0].Outcome != "presumed not to apply to NIC handling" {
		t.Fatalf("register row must carry the outcome, got %+v", r.Register[0])
	}
	blank := item("blank", num(5820), "memo", "No notice", "1971-04-05")
	blank.Notice = "   "
	r = ok(t, Scenario{Items: []Item{blank}})
	if len(r.Limitations) != 0 || r.Register[0].Outcome != "" {
		t.Fatal("whitespace-only notice must not be treated as a notice")
	}
}

func TestOutOfIssueOrderCountedButNotADefect(t *testing.T) {
	r := ok(t, Scenario{Items: []Item{
		item("later-number-earlier-date", num(5826), "rfc", "Official Protocol comments", "1971-04-07"),
		item("earlier-number-later-date", num(5825), "rfc", "Structure of the May NWG Mtg.", "1971-04-12"),
	}})
	if r.OutOfOrderCount != 1 || len(r.OutOfOrder) != 1 {
		t.Fatalf("want one out-of-order pair, got %d", r.OutOfOrderCount)
	}
	p := r.OutOfOrder[0]
	if p.LowerNIC != 5825 || p.LowerIssued != "1971-04-12" || p.HigherNIC != 5826 || p.HigherIssued != "1971-04-07" {
		t.Fatalf("pair reported wrongly: %+v", p)
	}
	if r.Defects != 0 {
		t.Fatalf("out-of-order issue must be excluded from the defect count, got %d", r.Defects)
	}
	if !strings.Contains(r.OutOfOrderNote, "not a defect") {
		t.Fatalf("the report must say this is expected: %q", r.OutOfOrderNote)
	}
	// Ascending dates by ascending number: nothing to report.
	r = ok(t, Scenario{Items: []Item{
		item("x", num(5815), "rfc", "First", "1971-03-31"),
		item("y", num(5816), "rfc", "Second", "1971-04-01"),
	}})
	if r.OutOfOrderCount != 0 {
		t.Fatalf("in-order register reported %d out-of-order pairs", r.OutOfOrderCount)
	}
}

func TestGapsAreUnassignedNotMissing(t *testing.T) {
	r := ok(t, Scenario{Items: []Item{
		item("low", num(5820), "rfc", "Low", "1971-04-05"),
		item("mid", num(5822), "rfc", "Mid", "1971-04-16"),
		item("high", num(5826), "rfc", "High", "1971-04-17"),
	}})
	if r.LowNIC == nil || *r.LowNIC != 5820 || r.HighNIC == nil || *r.HighNIC != 5826 {
		t.Fatalf("NIC range wrong: %+v %+v", r.LowNIC, r.HighNIC)
	}
	if len(r.Gaps) != 2 {
		t.Fatalf("want two gap runs, got %+v", r.Gaps)
	}
	if r.Gaps[0] != (Gap{From: 5821, To: 5821, Count: 1}) || r.Gaps[1] != (Gap{From: 5823, To: 5825, Count: 3}) {
		t.Fatalf("gap runs wrong: %+v", r.Gaps)
	}
	if r.GapCount != 4 {
		t.Fatalf("want 4 unassigned numbers, got %d", r.GapCount)
	}
	if r.Defects != 0 {
		t.Fatalf("gaps must not be defects, got %d", r.Defects)
	}
	if !strings.Contains(r.GapNote, "Unassigned or unknown, not missing documents") {
		t.Fatalf("gap note must not call gaps missing documents: %q", r.GapNote)
	}
}

func TestCountsByKindAndRegisterOrder(t *testing.T) {
	r := ok(t, Scenario{Items: []Item{
		item("c", num(5826), "letter", "A letter", "1971-04-07"),
		item("a", num(5480), "report", "A report", "1970-12-21"),
		item("d", nil, "memo", "Unnumbered memo", "1971-04-15"),
		item("b", num(5639), "article", "An article", "1971-02-01"),
		item("e", num(5815), "rfc", "An RFC", "1971-03-31"),
		item("f", num(5816), "rfc", "Another RFC", "1971-04-01"),
	}})
	want := []KindCount{{"article", 1}, {"letter", 1}, {"memo", 1}, {"report", 1}, {"rfc", 2}}
	if len(r.ByKind) != len(want) {
		t.Fatalf("kind counts: %+v", r.ByKind)
	}
	for i, w := range want {
		if r.ByKind[i] != w {
			t.Fatalf("kind count %d: want %+v got %+v", i, w, r.ByKind[i])
		}
	}
	gotOrder := []string{}
	for _, row := range r.Register {
		gotOrder = append(gotOrder, row.ID)
	}
	if strings.Join(gotOrder, "") != "abefcd" {
		t.Fatalf("register must file by NIC number with unassigned last, got %v", gotOrder)
	}
	if len(r.Unnumbered) != 1 || r.Unnumbered[0].ID != "d" || r.Unnumbered[0].NICText != "unassigned" {
		t.Fatalf("unnumbered item reported wrongly: %+v", r.Unnumbered)
	}
	if r.Defects != 1 {
		t.Fatalf("one item with no NIC number is one defect, got %d", r.Defects)
	}
	if r.Items != 6 || r.AsOf != "" {
		t.Fatalf("header wrong: %d %q", r.Items, r.AsOf)
	}
}

func TestTwoItemsClaimingOneRFCNumber(t *testing.T) {
	a := item("issued", num(5822), "rfc", "Policies on Handling Documents", "1971-04-16")
	a.RFC = num(115)
	b := item("draft", num(5831), "report", "Revised draft of the same note", "1971-04-14")
	b.RFC = num(115)
	c := item("other", num(5825), "rfc", "Structure of the May NWG Mtg.", "1971-04-12")
	c.RFC = num(116)
	r := ok(t, Scenario{AsOf: "1971-04-16", Items: []Item{a, b, c}})
	if len(r.RFCClashes) != 1 || r.RFCClashes[0].RFC != 115 {
		t.Fatalf("want one clash on RFC 115, got %+v", r.RFCClashes)
	}
	if strings.Join(r.RFCClashes[0].IDs, ",") != "issued,draft" {
		t.Fatalf("clash must name both items, got %v", r.RFCClashes[0].IDs)
	}
	if r.Defects != 1 {
		t.Fatalf("want 1 defect, got %d", r.Defects)
	}
	if r.AsOf != "1971-04-16" {
		t.Fatalf("as-of must come from the input, got %q", r.AsOf)
	}
}

func TestRejections(t *testing.T) {
	many := make([]Item, 501)
	for i := range many {
		many[i] = item(string(rune('a'+i%26))+strings.Repeat("x", i), num(i+1), "memo", "Bulk", "1971-04-16")
	}
	bad := item("notice-kind", num(1), "manual", "Unknown kind", "1971-04-16")
	zeroRFC := item("zero-rfc", num(1), "rfc", "Zero RFC", "1971-04-16")
	zeroRFC.RFC = num(0)
	negRFC := item("neg-rfc", num(1), "rfc", "Negative RFC", "1971-04-16")
	negRFC.RFC = num(-115)
	for _, tc := range []struct {
		name string
		s    Scenario
		want string
	}{
		{"no items", Scenario{Items: []Item{}}, "at least one catalogued item"},
		{"too many items", Scenario{Items: many}, "at most 500"},
		{"blank identifier", Scenario{Items: []Item{item("  ", num(1), "memo", "Titled", "1971-04-16")}}, "non-blank identifier"},
		{"duplicate identifier", Scenario{Items: []Item{
			item("same", num(1), "memo", "One", "1971-04-16"),
			item("same", num(2), "memo", "Two", "1971-04-16"),
		}}, "duplicate item identifier"},
		{"blank title", Scenario{Items: []Item{item("t", num(1), "memo", "   ", "1971-04-16")}}, "blank title"},
		{"unknown kind", Scenario{Items: []Item{bad}}, "not one of rfc, report, memo, article, letter"},
		{"zero NIC number", Scenario{Items: []Item{item("z", num(0), "memo", "Zero", "1971-04-16")}}, "must be positive"},
		{"negative NIC number", Scenario{Items: []Item{item("n", num(-5822), "memo", "Negative", "1971-04-16")}}, "must be positive"},
		{"zero RFC number", Scenario{Items: []Item{zeroRFC}}, "RFC number must be positive"},
		{"negative RFC number", Scenario{Items: []Item{negRFC}}, "RFC number must be positive"},
		{"unparseable date", Scenario{Items: []Item{item("d", num(1), "memo", "Bad date", "16 April 1971")}}, "not a YYYY-MM-DD date"},
		{"empty date", Scenario{Items: []Item{item("e", num(1), "memo", "No date", "")}}, "not a YYYY-MM-DD date"},
		{"impossible date", Scenario{Items: []Item{item("i", num(1), "memo", "Impossible", "1971-02-30")}}, "not a YYYY-MM-DD date"},
		{"unparseable as_of", Scenario{AsOf: "April 1971", Items: []Item{item("a", num(1), "memo", "Fine", "1971-04-16")}}, "as_of \"April 1971\" is not a YYYY-MM-DD date"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := plan(tc.s)
			if err == nil {
				t.Fatalf("want an error, got report %+v", r)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %q", tc.want, err)
			}
			if len(r.Register) != 0 {
				t.Fatalf("a rejected scenario must return an empty report, got %+v", r)
			}
		})
	}
}

func TestMaximumItemsAccepted(t *testing.T) {
	items := make([]Item, 500)
	for i := range items {
		items[i] = item(strings.Repeat("i", i+1), num(i+1), "memo", "Bulk", "1971-04-16")
	}
	r := ok(t, Scenario{Items: items})
	if r.Items != 500 || len(r.Gaps) != 0 || r.Defects != 0 || r.OutOfOrderCount != 0 {
		t.Fatalf("500 contiguous items should be clean: %d %d %d", r.Items, len(r.Gaps), r.Defects)
	}
}

func TestHTMLEscapesNoticeAndTitle(t *testing.T) {
	one := item("x", num(5820), "rfc", "Network Activity Report: UCSB <- -> RAND", "1971-04-05")
	one.Notice = `<script>alert("limited")</script>`
	var buf bytes.Buffer
	if err := page.Execute(&buf, ok(t, Scenario{Items: []Item{one}})); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "<script>") {
		t.Fatal("notice was not escaped")
	}
	if !strings.Contains(out, "UCSB &lt;- -&gt; RAND") {
		t.Fatal("title was not escaped")
	}
	if !strings.Contains(out, "presumed not to apply to NIC handling") {
		t.Fatal("HTML report omits the policy outcome")
	}
}

func TestRunRejectsUnknownFieldAndRendersJSON(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, strings.NewReader(`{"items":[{"id":"a","nic":1,"kind":"memo","title":"T","issued":"1971-04-16","category":"x"}]}`), &out); err == nil {
		t.Fatal("unknown field must be rejected")
	}
	out.Reset()
	if err := run(nil, strings.NewReader(`{"items":[{"id":"a","nic":5822,"kind":"rfc","rfc":115,"title":"T","issued":"1971-04-16"}]}`), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"nic_text": "5822"`) {
		t.Fatalf("JSON output wrong: %s", out.String())
	}
}
