package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

// clean is a guide that agrees with itself in every way the auditor checks.
func clean() Scenario {
	return Scenario{
		Categories: []Category{{Name: "A. Administrative", Official: "Document No. 1", Notes: []string{"RFC 1"}}},
		Notes:      []Note{{Name: "RFC 1", Status: statusCurrent}},
		Subset:     []string{"RFC 1"},
		ByNumber:   []IndexEntry{{Note: "RFC 1", Categories: []string{"A. Administrative"}}},
	}
}

func audit(t *testing.T, s Scenario) Report {
	t.Helper()
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCleanGuideHasNoFindings(t *testing.T) {
	r := audit(t, clean())
	if r.Findings != 0 {
		t.Fatal("clean guide reported defects", r)
	}
	if len(r.SubsetDefects) != 0 || len(r.SubsetGaps) != 0 || len(r.ListedNotIndexed) != 0 ||
		len(r.IndexedNotListed) != 0 || len(r.CrossListed) != 0 || len(r.NoOfficial) != 0 ||
		len(r.NoCurrentNote) != 0 || len(r.Chains) != 0 {
		t.Fatal(r)
	}
	if r.StatusCounts != (Counts{Current: 1, Total: 1}) || r.SubsetSize != 1 {
		t.Fatal(r.StatusCounts, r.SubsetSize)
	}
}

func TestStatusCounts(t *testing.T) {
	s := clean()
	s.Notes = append(s.Notes,
		Note{Name: "RFC 2", Status: statusObsolete},
		Note{Name: "RFC 3", Status: statusSuperseded, SupersededBy: "RFC 1"},
		Note{Name: "RFC 4", Status: statusSuperseded, SupersededBy: "RFC 1"},
	)
	r := audit(t, s)
	if r.StatusCounts != (Counts{Current: 1, Obsolete: 1, Superseded: 2, Total: 4}) {
		t.Fatal(r.StatusCounts)
	}
}

func TestSubsetIntegrity(t *testing.T) {
	// A superseded note is kept in the minimum subset.
	s := clean()
	s.Notes = append(s.Notes, Note{Name: "RFC 84", Status: statusSuperseded, SupersededBy: "RFC 1"})
	s.Subset = append(s.Subset, "RFC 84")
	s.ByNumber = append(s.ByNumber, IndexEntry{Note: "RFC 84"})
	r := audit(t, s)
	if len(r.SubsetDefects) != 1 || r.SubsetDefects[0] != (SubsetDefect{"RFC 84", statusSuperseded, "RFC 1"}) {
		t.Fatal(r.SubsetDefects)
	}
	if r.SubsetSize != 2 || r.Findings != 1 {
		t.Fatal(r.SubsetSize, r.Findings)
	}

	// An obsolete subset member is a defect too, and a category whose notes
	// are all outside the subset is reported as a gap.
	s = clean()
	s.Notes = append(s.Notes, Note{Name: "RFC 18", Status: statusObsolete})
	s.Categories = append(s.Categories, Category{Name: "E. Measurement", Official: "none at all", Notes: []string{"RFC 18"}})
	s.Subset = []string{"RFC 1", "RFC 18"}
	s.ByNumber = append(s.ByNumber, IndexEntry{Note: "RFC 18", Categories: []string{"E. Measurement"}})
	r = audit(t, s)
	if len(r.SubsetDefects) != 1 || r.SubsetDefects[0] != (SubsetDefect{"RFC 18", statusObsolete, ""}) {
		t.Fatal(r.SubsetDefects)
	}
	if len(r.SubsetGaps) != 0 {
		t.Fatal("subset covers both categories", r.SubsetGaps)
	}
	s.Subset = []string{"RFC 1"}
	r = audit(t, s)
	if len(r.SubsetDefects) != 0 || len(r.SubsetGaps) != 1 || r.SubsetGaps[0] != "E. Measurement" {
		t.Fatal(r.SubsetDefects, r.SubsetGaps)
	}

	// A repeated subset entry is counted once.
	s = clean()
	s.Subset = []string{"RFC 1", "RFC 1"}
	if r := audit(t, s); r.SubsetSize != 1 {
		t.Fatal(r.SubsetSize)
	}
}

func TestIndexDisagreementIsDirectional(t *testing.T) {
	// Listed under a category, absent from the by-number index.
	s := clean()
	s.Categories = append(s.Categories, Category{Name: "F. Network Experience", Official: "none", Notes: []string{"RFC 1"}})
	r := audit(t, s)
	if len(r.ListedNotIndexed) != 1 || r.ListedNotIndexed[0] != (Disagreement{"RFC 1", "F. Network Experience"}) {
		t.Fatal(r.ListedNotIndexed)
	}
	if len(r.IndexedNotListed) != 0 {
		t.Fatal("wrong direction reported", r.IndexedNotListed)
	}

	// Mapped by the by-number index, absent from the by-category listing.
	s = clean()
	s.Categories = append(s.Categories, Category{Name: "F. Network Experience", Official: "none", Notes: []string{"RFC 1"}})
	s.ByNumber[0].Categories = []string{"A. Administrative", "F. Network Experience"}
	s.Categories[1].Notes = nil
	r = audit(t, s)
	if len(r.IndexedNotListed) != 1 || r.IndexedNotListed[0] != (Disagreement{"RFC 1", "F. Network Experience"}) {
		t.Fatal(r.IndexedNotListed)
	}
	if len(r.ListedNotIndexed) != 0 {
		t.Fatal("wrong direction reported", r.ListedNotIndexed)
	}

	// Both directions at once, each reported under its own heading.
	s = clean()
	s.Notes = append(s.Notes, Note{Name: "RFC 32", Status: statusCurrent})
	s.Categories = append(s.Categories, Category{Name: "E. Measurement", Official: "none", Notes: []string{"RFC 1"}})
	s.ByNumber = append(s.ByNumber, IndexEntry{Note: "RFC 32", Categories: []string{"E. Measurement"}})
	r = audit(t, s)
	if len(r.ListedNotIndexed) != 1 || r.ListedNotIndexed[0].Note != "RFC 1" ||
		len(r.IndexedNotListed) != 1 || r.IndexedNotListed[0].Note != "RFC 32" {
		t.Fatal(r.ListedNotIndexed, r.IndexedNotListed)
	}
	if r.Findings != 2 {
		t.Fatal(r.Findings)
	}
}

func TestCrossListedAndCategoryHealth(t *testing.T) {
	s := clean()
	s.Categories = append(s.Categories, Category{Name: "I. Other", Notes: []string{"RFC 1"}})
	s.ByNumber[0].Categories = []string{"A. Administrative", "I. Other"}
	r := audit(t, s)
	if len(r.CrossListed) != 1 || r.CrossListed[0].Note != "RFC 1" ||
		len(r.CrossListed[0].Categories) != 2 ||
		r.CrossListed[0].Categories[0] != "A. Administrative" || r.CrossListed[0].Categories[1] != "I. Other" {
		t.Fatal(r.CrossListed)
	}
	// Cross-listing is reported but is not a defect; the missing official
	// document for I. Other is the only finding here.
	if len(r.NoOfficial) != 1 || r.NoOfficial[0] != "I. Other" || r.Findings != 1 {
		t.Fatal(r.NoOfficial, r.Findings)
	}

	// A category in which every note is obsolete or superseded.
	s = clean()
	s.Notes = append(s.Notes,
		Note{Name: "RFC 28", Status: statusObsolete},
		Note{Name: "RFC 34", Status: statusObsolete},
	)
	s.Categories = append(s.Categories, Category{Name: "E. Measurement", Official: "none", Notes: []string{"RFC 28", "RFC 34"}})
	s.ByNumber = append(s.ByNumber,
		IndexEntry{Note: "RFC 28", Categories: []string{"E. Measurement"}},
		IndexEntry{Note: "RFC 34", Categories: []string{"E. Measurement"}},
	)
	r = audit(t, s)
	if len(r.NoCurrentNote) != 1 || r.NoCurrentNote[0] != "E. Measurement" {
		t.Fatal(r.NoCurrentNote)
	}
	// One current note in the category clears the finding.
	s.Categories[1].Notes = append(s.Categories[1].Notes, "RFC 1")
	s.ByNumber[0].Categories = []string{"A. Administrative", "E. Measurement"}
	if r := audit(t, s); len(r.NoCurrentNote) != 0 {
		t.Fatal(r.NoCurrentNote)
	}
	// An empty category is not reported as having no current note.
	s = clean()
	s.Categories = append(s.Categories, Category{Name: "H. Accounting", Official: "none"})
	if r := audit(t, s); len(r.NoCurrentNote) != 0 {
		t.Fatal(r.NoCurrentNote)
	}
}

func TestSupersessionChains(t *testing.T) {
	for _, c := range []struct {
		name    string
		notes   []Note
		want    Chain
		outcome string
	}{
		{
			name: "chain of three resolves at the current note",
			notes: []Note{
				{Name: "RFC 9", Status: statusSuperseded, SupersededBy: "RFC 11"},
				{Name: "RFC 11", Status: statusSuperseded, SupersededBy: "RFC 33"},
				{Name: "RFC 33", Status: statusCurrent},
			},
			want:    Chain{Note: "RFC 9", Path: []string{"RFC 9", "RFC 11", "RFC 33"}, ResolvesTo: "RFC 33"},
			outcome: "resolves to RFC 33",
		},
		{
			name: "chain ends at a note the guide does not hold",
			notes: []Note{
				{Name: "RFC 36", Status: statusSuperseded, SupersededBy: "RFC 54"},
			},
			want:    Chain{Note: "RFC 36", Path: []string{"RFC 36"}, Missing: "RFC 54"},
			outcome: "broken: RFC 54 is not in the guide",
		},
		{
			name: "two notes supersede each other",
			notes: []Note{
				{Name: "RFC 65", Status: statusSuperseded, SupersededBy: "RFC 67"},
				{Name: "RFC 67", Status: statusSuperseded, SupersededBy: "RFC 65"},
			},
			want:    Chain{Note: "RFC 65", Path: []string{"RFC 65", "RFC 67", "RFC 65"}, Cycle: true},
			outcome: "cycle: the chain returns to a note it already visited",
		},
		{
			name: "a note that supersedes itself",
			notes: []Note{
				{Name: "RFC 44", Status: statusSuperseded, SupersededBy: "RFC 44"},
			},
			want:    Chain{Note: "RFC 44", Path: []string{"RFC 44", "RFC 44"}, Cycle: true},
			outcome: "cycle: the chain returns to a note it already visited",
		},
		{
			name: "chain resolving at an obsolete note still resolves",
			notes: []Note{
				{Name: "RFC 19", Status: statusSuperseded, SupersededBy: "RFC 47"},
				{Name: "RFC 47", Status: statusObsolete},
			},
			want:    Chain{Note: "RFC 19", Path: []string{"RFC 19", "RFC 47"}, ResolvesTo: "RFC 47"},
			outcome: "resolves to RFC 47",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := clean()
			s.Notes = append(s.Notes, c.notes...)
			// plan returns, so reaching this line proves the walk terminated.
			r := audit(t, s)
			if len(r.Chains) == 0 || r.Chains[0].Note != c.want.Note {
				t.Fatal(r.Chains)
			}
			got := r.Chains[0]
			if got.ResolvesTo != c.want.ResolvesTo || got.Missing != c.want.Missing || got.Cycle != c.want.Cycle {
				t.Fatal(got)
			}
			if strings.Join(got.Path, ",") != strings.Join(c.want.Path, ",") {
				t.Fatal(got.Path)
			}
			if got.Outcome() != c.outcome {
				t.Fatal(got.Outcome())
			}
			if got.PathText() != strings.Join(c.want.Path, " → ") {
				t.Fatal(got.PathText())
			}
		})
	}

	// A cycle is a defect; a resolved chain is not.
	s := clean()
	s.Notes = append(s.Notes,
		Note{Name: "RFC 65", Status: statusSuperseded, SupersededBy: "RFC 67"},
		Note{Name: "RFC 67", Status: statusSuperseded, SupersededBy: "RFC 65"},
		Note{Name: "RFC 84", Status: statusSuperseded, SupersededBy: "RFC 1"},
	)
	r := audit(t, s)
	if len(r.Chains) != 3 || r.Findings != 2 {
		t.Fatal(r.Chains, r.Findings)
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"no categories", func(s *Scenario) { s.Categories = nil }},
		{"more than twenty categories", func(s *Scenario) {
			s.Categories = make([]Category, 21)
			for i := range s.Categories {
				s.Categories[i] = Category{Name: fmt.Sprintf("C%d", i), Official: "x"}
			}
		}},
		{"blank category name", func(s *Scenario) { s.Categories[0].Name = "" }},
		{"padded category name", func(s *Scenario) { s.Categories[0].Name = " A. Administrative" }},
		{"duplicate category", func(s *Scenario) { s.Categories = append(s.Categories, s.Categories[0]) }},
		{"blank note name in the register", func(s *Scenario) { s.Notes[0].Name = "" }},
		{"duplicate note in the register", func(s *Scenario) { s.Notes = append(s.Notes, s.Notes[0]) }},
		{"more than five hundred notes", func(s *Scenario) {
			s.Notes = make([]Note, 501)
			for i := range s.Notes {
				s.Notes[i] = Note{Name: fmt.Sprintf("RFC %d", i), Status: statusCurrent}
			}
		}},
		{"blank note name in a category", func(s *Scenario) { s.Categories[0].Notes = []string{""} }},
		{"note listed twice in one category", func(s *Scenario) {
			s.Categories[0].Notes = []string{"RFC 1", "RFC 1"}
		}},
		{"category lists an unregistered note", func(s *Scenario) {
			s.Categories[0].Notes = append(s.Categories[0].Notes, "RFC 99")
		}},
		{"subset names an unregistered note", func(s *Scenario) { s.Subset = []string{"RFC 99"} }},
		{"blank note name in the subset", func(s *Scenario) { s.Subset = []string{""} }},
		{"index names an unregistered note", func(s *Scenario) {
			s.ByNumber = append(s.ByNumber, IndexEntry{Note: "RFC 99", Categories: []string{"A. Administrative"}})
		}},
		{"index names an undefined category", func(s *Scenario) {
			s.ByNumber[0].Categories = []string{"Z. Nowhere"}
		}},
		{"blank category name in the index", func(s *Scenario) { s.ByNumber[0].Categories = []string{""} }},
		{"blank note name in the index", func(s *Scenario) { s.ByNumber[0].Note = "" }},
		{"status outside the three", func(s *Scenario) { s.Notes[0].Status = "withdrawn" }},
		{"empty status", func(s *Scenario) { s.Notes[0].Status = "" }},
		{"superseded without a successor", func(s *Scenario) {
			s.Notes[0].Status = statusSuperseded
		}},
		{"superseded with a blank successor", func(s *Scenario) {
			s.Notes[0].Status = statusSuperseded
			s.Notes[0].SupersededBy = " "
		}},
		{"current note naming a successor", func(s *Scenario) { s.Notes[0].SupersededBy = "RFC 2" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := clean()
			c.change(&s)
			if _, err := plan(s); err == nil {
				t.Fatal("accepted an invalid guide")
			}
		})
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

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
	if r.StatusCounts != (Counts{Current: 14, Obsolete: 4, Superseded: 7, Total: 25}) {
		t.Fatal(r.StatusCounts)
	}
	if r.Findings != 13 || r.SubsetSize != 15 {
		t.Fatal(r.Findings, r.SubsetSize)
	}
	if len(r.SubsetDefects) != 1 || r.SubsetDefects[0].Note != "NWG/RFC 84" ||
		len(r.ListedNotIndexed) != 1 || r.ListedNotIndexed[0] != (Disagreement{"NWG/RFC 89", "F. Network Experience"}) ||
		len(r.IndexedNotListed) != 1 || r.IndexedNotListed[0] != (Disagreement{"NWG/RFC 32", "E. Measurement on Network"}) ||
		len(r.CrossListed) != 10 || len(r.NoOfficial) != 7 ||
		len(r.NoCurrentNote) != 1 || len(r.SubsetGaps) != 1 || len(r.Chains) != 7 {
		t.Fatal(r)
	}

	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<strong>13 defects</strong>", "NWG/RFC 9 \u2192 NWG/RFC 11 \u2192 NWG/RFC 33", "broken: NWG/RFC 54 is not in the guide"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal("missing from the HTML report:", want)
		}
	}

	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537), `{"categories":[]}`} {
		if err = run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid input:", bad[:min(len(bad), 20)])
		}
	}

	s := clean()
	s.Categories[0].Name = "<script>alert(1)</script>"
	s.Categories[0].Official = "" // So the name reaches the report, as a finding.
	s.ByNumber[0].Categories = []string{s.Categories[0].Name}
	raw, _ := json.Marshal(s)
	out.Reset()
	if err = run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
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
