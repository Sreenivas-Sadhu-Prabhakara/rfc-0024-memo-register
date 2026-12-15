package main

import (
	"strings"
	"testing"
)

func one(t *testing.T, links int, ops ...Operation) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Links: links, Operations: ops}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

func alloc(destination string) Operation { return Operation{Op: "allocate", Destination: destination} }
func free(link int) Operation            { return Operation{Op: "release", Link: link} }

func links(t *testing.T, s Step) int {
	t.Helper()
	if s.Link == nil {
		t.Fatalf("step %d touched no link: %+v", s.Order, s)
	}
	return *s.Link
}

// TestFormerlyHardcodedTwoDestinationCase pins the exact input the pre-upgrade
// main() hardcoded: two links, allocate "bank-api" then "cloud-worker".
func TestFormerlyHardcodedTwoDestinationCase(t *testing.T) {
	r := one(t, 2, alloc("bank-api"), alloc("cloud-worker"))
	if links(t, r.Steps[0]) != 0 || links(t, r.Steps[1]) != 1 {
		t.Fatalf("want links 0 then 1, got %+v", r.Steps)
	}
	if got := strings.Join(r.FinalTable, ","); got != "bank-api,cloud-worker" {
		t.Fatalf("final table %q, want the original [bank-api cloud-worker]", got)
	}
	if r.Allocated != 2 || r.Refused != 0 || r.InUse != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestFirstFreeLinkAndExhaustion(t *testing.T) {
	for _, tc := range []struct {
		name   string
		links  int
		ops    []Operation
		wantAt map[int]int // step index (zero-based) -> allocated link
		errAt  map[int]string
		table  string
	}{
		{
			name: "distinct destinations take successive links", links: 3,
			ops:    []Operation{alloc("a"), alloc("b"), alloc("c")},
			wantAt: map[int]int{0: 0, 1: 1, 2: 2},
			table:  "a,b,c",
		},
		{
			name: "a full table refuses further allocation", links: 2,
			ops:    []Operation{alloc("a"), alloc("b"), alloc("c")},
			wantAt: map[int]int{0: 0, 1: 1},
			errAt:  map[int]string{2: "full"},
			table:  "a,b",
		},
		{
			name: "a released link is reused before the end of the table", links: 2,
			ops:    []Operation{alloc("a"), alloc("b"), alloc("c"), free(0), alloc("c")},
			wantAt: map[int]int{3: 0, 4: 0},
			errAt:  map[int]string{2: "full"},
			table:  "c,b",
		},
		{
			name: "the lowest free link wins after several releases", links: 4,
			ops:    []Operation{alloc("a"), alloc("b"), alloc("c"), alloc("d"), free(2), free(1), alloc("e")},
			wantAt: map[int]int{6: 1},
			table:  "a,e,,d",
		},
		{
			name: "an empty destination is refused without taking a link", links: 2,
			ops:    []Operation{alloc(""), alloc("a")},
			wantAt: map[int]int{1: 0},
			errAt:  map[int]string{0: "empty destination"},
			table:  "a,",
		},
		{
			name: "releasing a link that is already free is refused", links: 2,
			ops:    []Operation{free(1), alloc("a"), free(0), free(0)},
			wantAt: map[int]int{1: 0},
			errAt:  map[int]string{0: "link 1 is already free", 3: "link 0 is already free"},
			table:  ",",
		},
		{
			name: "no operations leaves an empty table", links: 1,
			table: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, tc.links, tc.ops...)
			if r.Error != "" {
				t.Fatalf("case rejected: %s", r.Error)
			}
			if len(r.Steps) != len(tc.ops) {
				t.Fatalf("want %d steps, got %d", len(tc.ops), len(r.Steps))
			}
			for i, want := range tc.wantAt {
				if got := links(t, r.Steps[i]); got != want {
					t.Fatalf("step %d took link %d, want %d", i+1, got, want)
				}
				if r.Steps[i].Error != "" {
					t.Fatalf("step %d unexpectedly refused: %s", i+1, r.Steps[i].Error)
				}
			}
			for i, want := range tc.errAt {
				if r.Steps[i].Error != want {
					t.Fatalf("step %d error %q, want %q", i+1, r.Steps[i].Error, want)
				}
			}
			if got := strings.Join(r.FinalTable, ","); got != tc.table {
				t.Fatalf("final table %q, want %q", got, tc.table)
			}
			if r.Refused != len(tc.errAt) || r.Allocated+r.Released+r.Refused != len(tc.ops) {
				t.Fatalf("counters disagree with steps: %+v", r)
			}
		})
	}
}

// A refused allocation must not consume a link, and in_use must equal the
// number of named links left in the final table.
func TestCountersMatchFinalTable(t *testing.T) {
	r := one(t, 3, alloc("a"), alloc(""), alloc("b"), free(0), alloc("c"), alloc("d"), alloc("e"))
	inUse := 0
	for _, d := range r.FinalTable {
		if d != "" {
			inUse++
		}
	}
	if r.InUse != inUse || r.InUse != 3 {
		t.Fatalf("in_use %d, counted %d: %+v", r.InUse, inUse, r)
	}
	if r.Allocated != 4 || r.Released != 1 || r.Refused != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestPerCaseRejectionsAreReportedInPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		c    Case
		want string
	}{
		{"zero links", Case{Name: "x", Links: 0, Operations: []Operation{alloc("a")}}, "link table must hold 1..256 links, got 0"},
		{"negative links", Case{Name: "x", Links: -1}, "link table must hold 1..256 links, got -1"},
		{"too many links", Case{Name: "x", Links: 257}, "link table must hold 1..256 links, got 257"},
		{"unknown op", Case{Name: "x", Links: 2, Operations: []Operation{{Op: "reserve"}}}, `operation 1 has unknown op "reserve", want allocate or release`},
		{"blank op", Case{Name: "x", Links: 2, Operations: []Operation{{}}}, `operation 1 has unknown op "", want allocate or release`},
		{"release above the table", Case{Name: "x", Links: 2, Operations: []Operation{alloc("a"), free(5)}}, "operation 2 releases link 5, outside a 2-link table"},
		{"release below the table", Case{Name: "x", Links: 2, Operations: []Operation{free(-1)}}, "operation 1 releases link -1, outside a 2-link table"},
		{"overlong destination", Case{Name: "x", Links: 2, Operations: []Operation{alloc(strings.Repeat("d", 101))}}, "operation 1 names a destination longer than 100 bytes"},
		{"too many operations", Case{Name: "x", Links: 2, Operations: make([]Operation, 201)}, "maximum 200 operations, got 201"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := plan(Scenario{Cases: []Case{tc.c}})
			if err != nil {
				t.Fatalf("envelope failed instead of reporting the case: %v", err)
			}
			if r.Results[0].Error != tc.want {
				t.Fatalf("error %q, want %q", r.Results[0].Error, tc.want)
			}
			if len(r.Results[0].Steps) != 0 || len(r.Results[0].FinalTable) != 0 {
				t.Fatal("rejected case ran operations anyway")
			}
		})
	}
	// The boundaries just inside the limits are accepted.
	ok := []Case{
		{Name: "max links", Links: maxLinks, Operations: []Operation{alloc("a")}},
		{Name: "max operations", Links: 1, Operations: make([]Operation, 200)},
		{Name: "max destination", Links: 1, Operations: []Operation{alloc(strings.Repeat("d", 100))}},
	}
	for i := range ok[1].Operations {
		ok[1].Operations[i] = alloc("a")
	}
	r, err := plan(Scenario{Cases: ok})
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range r.Results {
		if got.Error != "" {
			t.Fatalf("case %d rejected at the limit: %s", i, got.Error)
		}
	}
	if r.Results[1].Allocated != 1 || r.Results[1].Refused != 199 {
		t.Fatalf("one-link table over 200 allocations: %+v", r.Results[1])
	}
}

func TestScenarioEnvelopeRejections(t *testing.T) {
	good := Case{Name: "case", Links: 1, Operations: []Operation{alloc("a")}}
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"empty case list", nil},
		{"far too many cases", make([]Case, 21)},
		{"blank case name", []Case{{Name: "", Links: 1}}},
		{"untrimmed case name", []Case{{Name: " case", Links: 1}}},
		{"overlong case name", []Case{{Name: strings.Repeat("n", 101), Links: 1}}},
		{"duplicate case name", []Case{good, good}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario envelope")
			}
		})
	}
}

// Each case gets its own table, so the same destination may hold a link in
// more than one case.
func TestCasesAreIndependent(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Links: 1, Operations: []Operation{alloc("bank-api")}},
		{Name: "second", Links: 1, Operations: []Operation{alloc("bank-api")}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for i, got := range r.Results {
		if got.Allocated != 1 || got.Refused != 0 || got.FinalTable[0] != "bank-api" {
			t.Fatalf("case %d: %+v", i, got)
		}
	}
}

func TestTableText(t *testing.T) {
	r := one(t, 3, alloc("bank-api"), alloc("cloud-worker"), free(0))
	if got := r.TableText(); got != "0: free, 1: cloud-worker, 2: free" {
		t.Fatalf("final table text %q", got)
	}
	if got := r.Steps[1].TableText(); got != "0: bank-api, 1: cloud-worker, 2: free" {
		t.Fatalf("step table text %q", got)
	}
	if got := tableText(nil); got != "no links" {
		t.Fatalf("empty table text %q", got)
	}
}

// release is also reachable directly; an out-of-range link must error, not panic.
func TestReleaseRejectsOutOfRangeLink(t *testing.T) {
	slots := make([]string, 2)
	for _, link := range []int{-1, 2} {
		if err := release(slots, link); err == nil {
			t.Fatalf("accepted link %d", link)
		}
	}
}
