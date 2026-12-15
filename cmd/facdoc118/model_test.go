package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// seven is the full required list the sample scenario uses.
var seven = []string{
	"connection socket numbers",
	"message formats",
	"character set information",
	"user information type (a)",
	"user information type (b)",
	userTypeC,
	"instructions for help",
}

func facility(name string, conventions string, elements map[string]Element) Facility {
	return Facility{Name: name, Site: "a site", Elements: elements, Conventions: conventions}
}

func only(t *testing.T, s Scenario) FacilityReport {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(r.Facilities) != 1 {
		t.Fatalf("expected one facility, got %d", len(r.Facilities))
	}
	return r.Facilities[0]
}

func has(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// RFC 118 allows the system-programmer part to be a reference to a protocol
// document common to several facilities. That is compliance, so it counts
// toward completeness, but it must not be reported as present in full.
func TestByReferenceCountsButStaysDistinctFromPresent(t *testing.T) {
	row := only(t, Scenario{
		Required:  []string{"connection socket numbers", "message formats"},
		Documents: []string{"RFC 74, NIC (5417)"},
		Facilities: []Facility{facility("f", conventionsDocumented, map[string]Element{
			"connection socket numbers": {State: stateByReference, Reference: "RFC 74, NIC (5417)"},
			"message formats":           {State: statePresent},
		})},
	})
	if row.CoveredN != 2 || row.Score != 1 {
		t.Fatalf("covered=%d score=%v, want 2 and 1", row.CoveredN, row.Score)
	}
	if len(row.Missing) != 0 {
		t.Fatalf("missing = %v, want none", row.Missing)
	}
	if has(row.Present, "connection socket numbers") {
		t.Error("a referenced element must not be listed as present in full")
	}
	if len(row.ByReference) != 1 || row.ByReference[0].Element != "connection socket numbers" || row.ByReference[0].Document != "RFC 74, NIC (5417)" {
		t.Fatalf("by_reference = %+v", row.ByReference)
	}
	if row.ByReference[0].Dangling {
		t.Error("a supplied document must not be reported as dangling")
	}
	if !has(row.Present, "message formats") {
		t.Error("an element present in full must be listed as present")
	}
}

// A reference to a document nobody supplied is a finding, not an error, and
// the finding has to name the document so it can be chased.
func TestDanglingReferenceNamesTheMissingDocument(t *testing.T) {
	r, err := plan(Scenario{
		Required:  []string{"connection socket numbers"},
		Documents: []string{"RFC 105, NIC (5775)"},
		Facilities: []Facility{facility("logger", conventionsNoneStated, map[string]Element{
			"connection socket numbers": {State: stateByReference, Reference: "Common host-host protocol document"},
		})},
	})
	if err != nil {
		t.Fatalf("a dangling reference must be a finding, not an error: %v", err)
	}
	if len(r.Dangling) != 1 {
		t.Fatalf("report dangling = %+v", r.Dangling)
	}
	d := r.Dangling[0]
	if d.Facility != "logger" || d.Element != "connection socket numbers" || d.Document != "Common host-host protocol document" {
		t.Fatalf("dangling = %+v", d)
	}
	if len(r.Facilities[0].Dangling) != 1 || !r.Facilities[0].ByReference[0].Dangling {
		t.Error("the facility row must carry the dangling flag too")
	}
	// It still counts as covered: the document was cited, only not supplied.
	if r.Facilities[0].CoveredN != 1 {
		t.Errorf("covered = %d, want 1", r.Facilities[0].CoveredN)
	}
}

// The subtle check: "even if there are no special conventions ... this fact
// should be explicitly stated". Silence is a different category from a
// document that answers the question.
func TestSilenceIsNotTheSameAsStatingThereAreNone(t *testing.T) {
	base := map[string]Element{"instructions for help": {State: statePresent}}
	stated := only(t, Scenario{Required: []string{"instructions for help"}, Facilities: []Facility{facility("stated", conventionsNoneStated, base)}})
	silent := only(t, Scenario{Required: []string{"instructions for help"}, Facilities: []Facility{facility("silent", conventionsSilent, base)}})
	if !stated.Stated {
		t.Error("an explicit none must satisfy the requirement")
	}
	if silent.Stated {
		t.Error("silence must not satisfy the requirement")
	}
	if stated.Verdict == silent.Verdict {
		t.Fatal("the two cases must land in different categories")
	}
	if !strings.Contains(silent.Verdict, "explicitly") {
		t.Errorf("silent verdict = %q, want it to say the fact must be stated explicitly", silent.Verdict)
	}
	// Both documents contain every required element, so both score full marks:
	// the conventions statement is reported apart from the element score.
	if stated.Score != 1 || silent.Score != 1 {
		t.Errorf("scores = %v and %v, want 1 and 1", stated.Score, silent.Score)
	}
	r, err := plan(Scenario{Required: []string{"instructions for help"}, Facilities: []Facility{
		facility("stated", conventionsNoneStated, base),
		facility("silent", conventionsSilent, base),
		facility("documented", conventionsDocumented, base),
	}})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(r.Silent) != 1 || r.Silent[0] != "silent" {
		t.Fatalf("silent list = %v, want only the silent facility", r.Silent)
	}
}

// Type c) is prepared by the user site, so its absence from a server document
// is a different kind of gap and gets its own category plus the note.
func TestMissingUserTypeCIsItsOwnCategory(t *testing.T) {
	r, err := plan(Scenario{
		Required: []string{userTypeC, "message formats"},
		Facilities: []Facility{facility("ucsb rje", conventionsDocumented, map[string]Element{
			userTypeC:         {State: stateMissing},
			"message formats": {State: stateMissing},
		})},
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	row := r.Facilities[0]
	if len(row.UserSiteGaps) != 1 || row.UserSiteGaps[0] != userTypeC {
		t.Fatalf("user site gaps = %v", row.UserSiteGaps)
	}
	if has(row.Missing, userTypeC) {
		t.Error("a type (c) gap must not be mixed in with the server's missing sections")
	}
	if !has(row.Missing, "message formats") {
		t.Error("an ordinary gap must stay in missing")
	}
	if !strings.Contains(row.UserSiteNote, "user site") {
		t.Errorf("note = %q, want it to name whose responsibility type (c) is", row.UserSiteNote)
	}
	if len(r.AwaitingUserSite) != 1 || r.AwaitingUserSite[0] != "ucsb rje" {
		t.Fatalf("awaiting user site = %v", r.AwaitingUserSite)
	}
	// Only the server-side gap is tallied across facilities.
	if len(r.MostMissing) != 1 || r.MostMissing[0].Element != "message formats" {
		t.Fatalf("most missing = %+v", r.MostMissing)
	}
}

// Score is covered over required, where covered is present plus by_reference.
func TestCompletenessScoreForAKnownMix(t *testing.T) {
	row := only(t, Scenario{
		Required:  seven,
		Documents: []string{"RFC 105, NIC (5775)"},
		Facilities: []Facility{facility("mixed", conventionsSilent, map[string]Element{
			"connection socket numbers": {State: statePresent},
			"message formats":           {State: stateByReference, Reference: "RFC 105, NIC (5775)"},
			"character set information": {State: stateByReference, Reference: "nowhere"},
			"user information type (a)": {State: statePresent},
			"user information type (b)": {State: stateMissing},
			userTypeC:                   {State: stateMissing},
			// "instructions for help" omitted entirely: an absent key is missing.
		})},
	})
	// 2 present + 2 by_reference (one of them dangling) = 4 of 7.
	if row.RequiredN != 7 || row.CoveredN != 4 {
		t.Fatalf("covered %d of %d, want 4 of 7", row.CoveredN, row.RequiredN)
	}
	if row.Score != 4.0/7.0 {
		t.Fatalf("score = %v, want %v", row.Score, 4.0/7.0)
	}
	if row.Percent() != "57%" {
		t.Errorf("percent = %q, want 57%%", row.Percent())
	}
	if len(row.Missing) != 2 || !has(row.Missing, "instructions for help") {
		t.Fatalf("missing = %v, want type (b) and help", row.Missing)
	}
	if len(row.UserSiteGaps) != 1 {
		t.Fatalf("user site gaps = %v", row.UserSiteGaps)
	}
}

// Across facilities, the most often missing element comes first. Ties are
// broken by element name ascending, so the order never depends on map order.
func TestMostOftenMissingAndTieBreak(t *testing.T) {
	gap := map[string]Element{}
	r, err := plan(Scenario{
		Required: []string{"character set information", "instructions for help", "message formats"},
		Facilities: []Facility{
			facility("a", conventionsSilent, map[string]Element{"message formats": {State: statePresent}, "character set information": {State: statePresent}}),
			facility("b", conventionsSilent, map[string]Element{"message formats": {State: statePresent}}),
			facility("c", conventionsSilent, gap),
		},
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	// help missing in a, b, c = 3; character set in b, c = 2; formats in c = 1.
	want := []MissingCount{{"instructions for help", 3}, {"character set information", 2}, {"message formats", 1}}
	if len(r.MostMissing) != len(want) {
		t.Fatalf("most missing = %+v", r.MostMissing)
	}
	for i, w := range want {
		if r.MostMissing[i] != w {
			t.Errorf("rank %d = %+v, want %+v", i, r.MostMissing[i], w)
		}
	}
	// A tie: both elements are missing from the same two facilities. The
	// alphabetically earlier element is listed first.
	r, err = plan(Scenario{
		Required: []string{"instructions for help", "character set information"},
		Facilities: []Facility{
			facility("a", conventionsSilent, gap),
			facility("b", conventionsSilent, gap),
		},
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(r.MostMissing) != 2 || r.MostMissing[0] != (MissingCount{"character set information", 2}) || r.MostMissing[1] != (MissingCount{"instructions for help", 2}) {
		t.Fatalf("tie not broken by element name: %+v", r.MostMissing)
	}
}

func TestPlanRejections(t *testing.T) {
	ok := map[string]Element{"message formats": {State: statePresent}}
	fifty := make([]Facility, 0, 51)
	for i := 0; i < 51; i++ {
		fifty = append(fifty, facility(string(rune('a'+i%26))+strings.Repeat("x", i), conventionsSilent, ok))
	}
	docs := make([]string, 51)
	for i := range docs {
		docs[i] = strings.Repeat("d", i+1)
	}
	cases := []struct {
		name string
		s    Scenario
		want string
	}{
		{"no facilities", Scenario{Required: seven, Facilities: []Facility{}}, "between 1 and 50"},
		{"more than fifty facilities", Scenario{Required: seven, Facilities: fifty}, "between 1 and 50"},
		{"blank facility name", Scenario{Required: seven, Facilities: []Facility{{Name: "  ", Site: "s", Elements: ok, Conventions: conventionsSilent}}}, "no name"},
		{"blank site name", Scenario{Required: seven, Facilities: []Facility{{Name: "f", Site: " ", Elements: ok, Conventions: conventionsSilent}}}, "no server site"},
		{"state outside the allowed set", Scenario{Required: seven, Facilities: []Facility{facility("f", conventionsSilent, map[string]Element{"message formats": {State: "partial"}})}}, "expected present, by_reference or missing"},
		{"empty state", Scenario{Required: seven, Facilities: []Facility{facility("f", conventionsSilent, map[string]Element{"message formats": {State: ""}})}}, "expected present, by_reference or missing"},
		{"reference with no document name", Scenario{Required: seven, Facilities: []Facility{facility("f", conventionsSilent, map[string]Element{"message formats": {State: stateByReference, Reference: " "}})}}, "names no document"},
		{"too many documents", Scenario{Required: seven, Documents: docs, Facilities: []Facility{facility("f", conventionsSilent, ok)}}, "at most 50 referenced documents"},
		{"duplicate facility name", Scenario{Required: seven, Facilities: []Facility{facility("f", conventionsSilent, ok), facility("f", conventionsSilent, ok)}}, "appears twice"},
		{"empty required list", Scenario{Required: []string{}, Facilities: []Facility{facility("f", conventionsSilent, ok)}}, "required_elements is empty"},
		{"conventions outside the allowed set", Scenario{Required: seven, Facilities: []Facility{facility("f", "maybe", ok)}}, "expected documented, none_stated or silent"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.s)
			if err == nil {
				t.Fatalf("expected an error, got report %+v", r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to mention %q", err, c.want)
			}
			if len(r.Facilities) != 0 {
				t.Errorf("a rejected scenario must return an empty report, got %+v", r.Facilities)
			}
		})
	}
}

// Findings are not errors: a scenario of nothing but gaps still reports.
func TestGapsAreFindingsNotErrors(t *testing.T) {
	r, err := plan(Scenario{
		Required: seven,
		Facilities: []Facility{facility("empty document", conventionsSilent, map[string]Element{
			"connection socket numbers": {State: stateByReference, Reference: "a document nobody supplied"},
		})},
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	row := r.Facilities[0]
	if row.CoveredN != 1 || len(row.Missing) != 5 || len(row.UserSiteGaps) != 1 || row.Stated {
		t.Fatalf("row = %+v", row)
	}
	if len(r.Dangling) != 1 || len(r.Silent) != 1 || len(r.AwaitingUserSite) != 1 {
		t.Fatalf("report = %+v", r)
	}
}

// The shipped sample must stay valid and keep demonstrating each case.
func TestSampleScenarioShape(t *testing.T) {
	r, err := plan(sample(t))
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(r.Facilities) != 5 {
		t.Fatalf("facilities = %d, want 5", len(r.Facilities))
	}
	if len(r.Dangling) != 1 || len(r.Silent) != 1 || len(r.AwaitingUserSite) != 1 {
		t.Fatalf("sample must show one dangling reference, one silent facility and one type (c) gap: %+v", r)
	}
	// The sample is built so the top two missing elements tie at two, and the
	// tie is broken by element name.
	if r.MostMissing[0] != (MissingCount{"character set information", 2}) || r.MostMissing[1] != (MissingCount{"instructions for help", 2}) {
		t.Fatalf("most missing = %+v", r.MostMissing)
	}
	if r.Facilities[1].Score != 1 {
		t.Errorf("the by-reference facility must be fully compliant, got %v", r.Facilities[1].Score)
	}
}

// sample loads the shipped scenario the same way main.go does, so a stray
// field in the file fails the test instead of being silently ignored.
func sample(t *testing.T) Scenario {
	t.Helper()
	f, err := os.Open("scenario.json")
	if err != nil {
		t.Fatalf("open scenario.json: %v", err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	var s Scenario
	if err := d.Decode(&s); err != nil {
		t.Fatalf("decode scenario.json: %v", err)
	}
	return s
}
