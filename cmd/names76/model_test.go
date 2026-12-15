package main

import (
	"fmt"
	"strings"
	"testing"
)

// TestResolve keeps the cases the pre-upgrade test covered — a published
// label resolving, a blank label and an unpublished label — and adds the
// published-but-empty socket number, which takes the same branch.
func TestResolve(t *testing.T) {
	directory := map[string]string{"bank": "endpoint-a", "LP": "socket-21", "TECO": ""}
	for _, tc := range []struct {
		label, socket, err string
	}{
		{label: "bank", socket: "endpoint-a"},
		{label: "LP", socket: "socket-21"},
		{label: "", err: "missing name"},
		{label: "other", err: "unresolved name"},
		{label: "TECO", err: "unresolved name"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			socket, err := resolve(tc.label, directory)
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Fatalf("resolve(%q) error = %v, want %q", tc.label, err, tc.err)
				}
				if socket != "" {
					t.Fatalf("resolve(%q) returned %q with an error", tc.label, socket)
				}
				return
			}
			if err != nil || socket != tc.socket {
				t.Fatalf("resolve(%q) = %q, %v; want %q", tc.label, socket, err, tc.socket)
			}
		})
	}
}

// TestFormerlyHardcodedBankAPIStillResolvesSandboxEndpoint pins the exact
// request the pre-upgrade lab hardcoded in main(): the label "bank-api"
// against the one-entry directory {"bank-api": "sandbox-endpoint"}. Supplied
// as input it must still answer "sandbox-endpoint".
func TestFormerlyHardcodedBankAPIStillResolvesSandboxEndpoint(t *testing.T) {
	socket, err := resolve("bank-api", map[string]string{"bank-api": "sandbox-endpoint"})
	if err != nil || socket != "sandbox-endpoint" {
		t.Fatalf("resolve = %q, %v; want %q", socket, err, "sandbox-endpoint")
	}
	report, err := plan(Scenario{Cases: []Case{{
		Name:      "bank-api: the request this lab shipped with",
		Label:     "bank-api",
		Directory: map[string]string{"bank-api": "sandbox-endpoint"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(report.Results))
	}
	got := report.Results[0]
	if got.Socket != "sandbox-endpoint" || got.Error != "" {
		t.Fatalf("result = %+v", got)
	}
}

// TestMatchingIsExact states the normalisation rule by pinning its absence:
// two labels differing only by case, or only by surrounding space, are
// different labels here.
func TestMatchingIsExact(t *testing.T) {
	directory := map[string]string{"LP": "socket-21"}
	for _, label := range []string{"lp", "Lp", " LP", "LP "} {
		if _, err := resolve(label, directory); err == nil {
			t.Fatalf("resolve(%q) matched the published LP", label)
		}
	}
}

func TestPlanReportsEachCase(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{Name: "resolved", Label: "DSK", Directory: map[string]string{"LP": "socket-21", "DSK": "socket-17"}},
		{Name: "blank label", Label: "", Directory: map[string]string{"LP": "socket-21"}},
		{Name: "unpublished", Label: "CR", Directory: map[string]string{"LP": "socket-21"}},
		{Name: "no directory at all", Label: "LP"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct{ socket, err string }{
		{socket: "socket-17"},
		{err: "no socket number was returned: missing name"},
		{err: "no socket number was returned: unresolved name"},
		{err: "no socket number was returned: unresolved name"},
	} {
		got := report.Results[i]
		if got.Socket != want.socket || got.Error != want.err {
			t.Fatalf("result %d = %+v", i, got)
		}
	}
	// The directory is echoed in label order whatever order the map yields.
	first := report.Results[0].Directory
	if len(first) != 2 || first[0].Label != "DSK" || first[1].Label != "LP" {
		t.Fatalf("directory not sorted by label: %+v", first)
	}
	if report.Results[0].DirectoryText() != "DSK → socket-17, LP → socket-21" {
		t.Fatalf("directory text %q", report.Results[0].DirectoryText())
	}
	if report.Results[3].DirectoryText() != "(empty)" || report.Results[1].LabelText() != "(blank)" {
		t.Fatal("empty directory or blank label rendering")
	}
}

// An over-large directory is a per-case rejection: it is recorded in that
// case's error field and leaves the other cases alone.
func TestOversizedDirectoryIsRejectedPerCase(t *testing.T) {
	big := map[string]string{}
	for i := 0; i < maxEntries+1; i++ {
		big[fmt.Sprintf("L%02d", i)] = "socket-1"
	}
	atLimit := map[string]string{}
	for i := 0; i < maxEntries; i++ {
		atLimit[fmt.Sprintf("L%02d", i)] = "socket-1"
	}
	report, err := plan(Scenario{Cases: []Case{
		{Name: "over the limit", Label: "L00", Directory: big},
		{Name: "at the limit", Label: "L00", Directory: atLimit},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("the directory was not searched: %d entries exceed the %d entry limit", maxEntries+1, maxEntries)
	if report.Results[0].Error != want || report.Results[0].Socket != "" {
		t.Fatalf("result 0 = %+v", report.Results[0])
	}
	if report.Results[1].Error != "" || report.Results[1].Socket != "socket-1" {
		t.Fatalf("result 1 = %+v", report.Results[1])
	}
}

func TestPlanRejectsBadScenarios(t *testing.T) {
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: fmt.Sprintf("case %d", i), Label: "LP", Directory: map[string]string{"LP": "socket-21"}}
	}
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"empty case list", []Case{}},
		{"nil case list", nil},
		{"far too many cases", many},
		{"blank name", []Case{{Name: "", Label: "LP"}}},
		{"whitespace name", []Case{{Name: "   ", Label: "LP"}}},
		{"untrimmed name", []Case{{Name: " LP lookup", Label: "LP"}}},
		{"over-long name", []Case{{Name: strings.Repeat("x", 101), Label: "LP"}}},
		{"duplicate names", []Case{{Name: "same", Label: "LP"}, {Name: "same", Label: "CR"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100), Label: "LP"}}}); err != nil {
		t.Fatalf("rejected a 100-byte name: %v", err)
	}
}
