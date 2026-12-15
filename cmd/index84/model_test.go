package main

import (
	"fmt"
	"strings"
	"testing"
)

func entry(rfc, nic int, date, site string) Entry {
	return Entry{RFC: rfc, NIC: nic, Date: date, Title: fmt.Sprintf("Note %d", rfc),
		Authors: []Author{{Name: "A. Author", Site: site}}}
}

// Numbers 1..3, dates ascending, NIC numbers distinct: an audit of this finds nothing.
func clean() Scenario {
	return Scenario{First: 1, Last: 3, Entries: []Entry{
		entry(1, 100, "1969-04-07", "UCLA"),
		entry(2, 101, "1969-04-09", "SRI"),
		entry(3, 102, "1969-05-01", "UCLA"),
	}}
}
func sites(r Report) string {
	parts := []string{}
	for _, c := range r.Sites {
		parts = append(parts, fmt.Sprintf("%s=%d", c.Name, c.Entries))
	}
	return strings.Join(parts, " ")
}
func without(s Scenario, rfc int) Scenario {
	kept := []Entry{}
	for _, e := range s.Entries {
		if e.RFC != rfc {
			kept = append(kept, e)
		}
	}
	s.Entries = kept
	return s
}

func TestAudit(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func() Scenario
		check func(*testing.T, Report)
	}{
		{"clean catalogue reports nothing", clean, func(t *testing.T, r Report) {
			if r.Findings != 0 || len(r.Gaps) != 0 || len(r.Duplicates) != 0 || len(r.OutOfRange) != 0 || len(r.NICClashes) != 0 || len(r.DateOrder) != 0 {
				t.Fatalf("clean catalogue produced findings: %+v", r)
			}
			if r.Declared != 3 || r.Listed != 3 || r.Distinct != 3 || r.Dated != 3 || r.Undated != 0 {
				t.Fatalf("totals %+v", r)
			}
		}},
		{"gap in the middle", func() Scenario { return without(clean(), 2) }, func(t *testing.T, r Report) {
			if r.GapList() != "2" || r.Distinct != 2 || r.Listed != 2 || r.Findings != 1 {
				t.Fatalf("gaps %v distinct %d findings %d", r.Gaps, r.Distinct, r.Findings)
			}
		}},
		{"gap at the first declared number", func() Scenario { return without(clean(), 1) }, func(t *testing.T, r Report) {
			if r.GapList() != "1" || r.Distinct != 2 {
				t.Fatalf("gaps %v distinct %d", r.Gaps, r.Distinct)
			}
		}},
		{"gap at the last declared number", func() Scenario { return without(clean(), 3) }, func(t *testing.T, r Report) {
			if r.GapList() != "3" || r.Distinct != 2 {
				t.Fatalf("gaps %v distinct %d", r.Gaps, r.Distinct)
			}
		}},
		{"declared numbers equal present plus missing", func() Scenario {
			s := clean()
			s.Last = 9
			return s
		}, func(t *testing.T, r Report) {
			if r.Declared != 9 || r.GapList() != "4, 5, 6, 7, 8, 9" || r.Distinct+len(r.Gaps) != r.Declared {
				t.Fatalf("range accounting %+v", r)
			}
		}},
		{"number listed twice with different NIC numbers", func() Scenario {
			s := clean()
			s.Entries = append(s.Entries, entry(2, 200, "", "BBN"))
			return s
		}, func(t *testing.T, r Report) {
			if len(r.Duplicates) != 1 || r.Duplicates[0].RFC != 2 || r.Duplicates[0].Listed != 2 || r.Duplicates[0].NICList() != "101, 200" {
				t.Fatalf("duplicates %+v", r.Duplicates)
			}
			if len(r.Gaps) != 0 || r.Distinct != 3 || r.Listed != 4 || r.Undated != 1 || r.Dated != 3 {
				t.Fatalf("a repeat must not read as a gap: %+v", r)
			}
			if len(r.NICClashes) != 0 {
				t.Fatalf("two NIC numbers for one RFC is not a NIC clash: %+v", r.NICClashes)
			}
		}},
		{"same number and same NIC listed twice", func() Scenario {
			s := clean()
			s.Entries = append(s.Entries, entry(2, 101, "", "SRI"))
			return s
		}, func(t *testing.T, r Report) {
			if len(r.Duplicates) != 1 || r.Duplicates[0].NICList() != "101, 101" || len(r.NICClashes) != 0 {
				t.Fatalf("one RFC repeated under one NIC: %+v %+v", r.Duplicates, r.NICClashes)
			}
		}},
		{"one NIC number claimed by two RFCs", func() Scenario {
			s := clean()
			s.Entries[2].NIC = 101
			return s
		}, func(t *testing.T, r Report) {
			if len(r.NICClashes) != 1 || r.NICClashes[0].NIC != 101 || r.NICClashes[0].RFCList() != "2, 3" {
				t.Fatalf("nic clashes %+v", r.NICClashes)
			}
			if len(r.Duplicates) != 0 || r.Findings != 1 {
				t.Fatalf("a NIC clash is not an RFC repeat: %+v", r)
			}
		}},
		{"number outside the declared range", func() Scenario {
			s := clean()
			s.Entries = append(s.Entries, entry(9, 109, "1969-06-01", "ILL"))
			return s
		}, func(t *testing.T, r Report) {
			if r.OutOfRangeList() != "9" || len(r.Gaps) != 0 || r.Distinct != 3 || r.Findings != 1 {
				t.Fatalf("out of range %+v", r)
			}
		}},
		{"entry counts per site and per author", func() Scenario {
			s := clean()
			s.Entries[2].Authors = []Author{{"A. Author", "UCLA"}, {"J. Postel", "UCLA"}, {"D. Walden", "BBN"}}
			return s
		}, func(t *testing.T, r Report) {
			if sites(r) != "UCLA=2 BBN=1 SRI=1" {
				t.Fatalf("site counts %q (two authors at one site must count the entry once)", sites(r))
			}
			if r.Busiest[0].Name != "UCLA" || r.Busiest[0].Entries != 2 || len(r.Busiest) != 3 {
				t.Fatalf("busiest %+v", r.Busiest)
			}
			if len(r.Authors) != 4 || r.Authors[0].Name != "A. Author (UCLA)" || r.Authors[0].Entries != 2 {
				t.Fatalf("author counts %+v", r.Authors)
			}
		}},
		{"dates out of order flag both sides of the inversion", func() Scenario {
			s := clean()
			s.Entries[1].Date = "1969-03-01"
			return s
		}, func(t *testing.T, r Report) {
			if len(r.DateOrder) != 2 || r.DateOrder[0].RFC != 1 || r.DateOrder[1].RFC != 2 {
				t.Fatalf("date order %+v", r.DateOrder)
			}
			if r.DateOrder[0].Note != "later than the entry after it" || r.DateOrder[1].Note != "earlier than the entry before it" {
				t.Fatalf("date order notes %+v", r.DateOrder)
			}
			if r.DateOrder[1].Previous != "RFC 1 (1969-04-07)" || r.DateOrder[1].Next != "RFC 3 (1969-05-01)" {
				t.Fatalf("date order neighbours %+v", r.DateOrder[1])
			}
		}},
		{"undated entries are counted but anchor nothing", func() Scenario {
			s := clean()
			s.Entries[1].Date = ""
			return s
		}, func(t *testing.T, r Report) {
			if r.Undated != 1 || r.Dated != 2 || len(r.DateOrder) != 0 || r.Findings != 0 {
				t.Fatalf("undated handling %+v", r)
			}
		}},
		{"a month-only date is read as the first of that month", func() Scenario {
			s := clean()
			s.Entries[1].Date = "1969-04"
			return s
		}, func(t *testing.T, r Report) {
			if len(r.DateOrder) != 2 || r.DateOrder[1].Date != "1969-04" {
				t.Fatalf("month-only date %+v", r.DateOrder)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := plan(c.build())
			if err != nil {
				t.Fatal(err)
			}
			c.check(t, r)
		})
	}
}

func TestRejections(t *testing.T) {
	big := clean()
	big.Last = 501
	for i := 4; i <= 501; i++ {
		big.Entries = append(big.Entries, entry(i, 1000+i, "1970-01-01", "UCLA"))
	}
	for _, c := range []struct {
		name   string
		change func(*Scenario)
		want   string
	}{
		{"empty entry list", func(s *Scenario) { s.Entries = nil }, "no catalogue entries"},
		{"more than 500 entries", func(s *Scenario) { *s = big }, "at most 500"},
		{"range starts after it ends", func(s *Scenario) { s.First, s.Last = 9, 3 }, "starts after it ends"},
		{"range starts below one", func(s *Scenario) { s.First = 0 }, "at most 5000 numbers"},
		{"range wider than 5000 numbers", func(s *Scenario) { s.Last = 5001 }, "at most 5000 numbers"},
		{"blank title", func(s *Scenario) { s.Entries[1].Title = "  " }, "title is blank"},
		{"blank author name", func(s *Scenario) { s.Entries[1].Authors[0].Name = " " }, "author name is blank"},
		{"blank site", func(s *Scenario) { s.Entries[1].Authors[0].Site = "" }, "site is blank"},
		{"no author at all", func(s *Scenario) { s.Entries[1].Authors = nil }, "no author is listed"},
		{"zero RFC number", func(s *Scenario) { s.Entries[1].RFC = 0 }, "RFC number must be positive"},
		{"negative RFC number", func(s *Scenario) { s.Entries[1].RFC = -2 }, "RFC number must be positive"},
		{"zero NIC number", func(s *Scenario) { s.Entries[1].NIC = 0 }, "NIC number must be positive"},
		{"negative NIC number", func(s *Scenario) { s.Entries[1].NIC = -101 }, "NIC number must be positive"},
		{"unparsable date", func(s *Scenario) { s.Entries[1].Date = "9 April 1969" }, "is not YYYY-MM-DD"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := clean()
			c.change(&s)
			r, err := plan(s)
			if err == nil {
				t.Fatalf("accepted %s: %+v", c.name, r)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not explain %q", err, c.want)
			}
			if r.Listed != 0 || r.Findings != 0 {
				t.Fatalf("rejection returned a partial report: %+v", r)
			}
		})
	}
	if _, err := plan(big); err == nil {
		t.Fatal("501 entries accepted")
	}
	big.Entries = big.Entries[:500]
	r, err := plan(big)
	if err != nil || r.Listed != 500 || r.GapList() != "501" {
		t.Fatalf("500 entries rejected or miscounted: %+v %v", r, err)
	}
}
