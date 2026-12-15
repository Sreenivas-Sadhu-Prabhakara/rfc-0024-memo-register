package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func chars(n int) Buffer { return Buffer{Chars: &n} }

func yes() *bool { b := true; return &b }

func analyse(t *testing.T, sites ...Site) Report {
	t.Helper()
	r, err := plan(Scenario{Sites: sites})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestInternalRepresentationSplit(t *testing.T) {
	for _, c := range []struct {
		name  string
		sites []Site
		want  []string
	}{
		{
			"ebcdic against ascii needs conversion",
			[]Site{{Name: "LL", Repr: "ebcdic"}, {Name: "BBN", Repr: "ascii"}},
			[]string{"LL <-> BBN"},
		},
		{
			"two ascii sites need none",
			[]Site{{Name: "BBN", Repr: "ascii"}, {Name: "CMU", Repr: "ascii"}},
			nil,
		},
		{
			"two ebcdic sites need none",
			[]Site{{Name: "LL", Repr: "ebcdic"}, {Name: "SDC", Repr: "ebcdic"}},
			nil,
		},
		{
			"an unstated representation raises no pair",
			[]Site{{Name: "LL", Repr: "ebcdic"}, {Name: "X", Repr: ""}},
			nil,
		},
		{
			"each pair once, never reversed",
			[]Site{{Name: "A", Repr: "ascii"}, {Name: "E", Repr: "ebcdic"}, {Name: "B", Repr: "ascii"}, {Name: "F", Repr: "ebcdic"}},
			[]string{"A <-> E", "A <-> F", "E <-> B", "B <-> F"},
		},
	} {
		r := analyse(t, c.sites...)
		if strings.Join(r.Conversion, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s: got %v, want %v", c.name, r.Conversion, c.want)
		}
	}

	r := analyse(t, Site{Name: "LL", Repr: "ebcdic"}, Site{Name: "BBN", Repr: "ascii"}, Site{Name: "X"})
	if strings.Join(r.EBCDIC, ",") != "LL" || strings.Join(r.ASCII, ",") != "BBN" || strings.Join(r.ReprUnknown, ",") != "X" {
		t.Fatal("representation buckets", r.EBCDIC, r.ASCII, r.ReprUnknown)
	}
	for _, g := range r.Gaps {
		if g.Site == "X" && g.Column == "6 internal representation" {
			return
		}
	}
	t.Fatal("a blank representation must be a coverage gap, not a default")
}

func TestLineVersusCharacterDiscipline(t *testing.T) {
	r := analyse(t,
		Site{Name: "SDC", Mode: "line"},
		Site{Name: "UCSB", Mode: "char"},
		Site{Name: "CMU", Mode: "both"},
		Site{Name: "LL", Mode: "line"},
		Site{Name: "X"},
	)
	want := []string{"SDC <-> UCSB", "UCSB <-> LL"}
	if strings.Join(r.Disagree, "|") != strings.Join(want, "|") {
		t.Fatalf("disagreements: got %v, want %v", r.Disagree, want)
	}
	if strings.Join(r.Line, ",") != "SDC,LL" || strings.Join(r.Char, ",") != "UCSB" ||
		strings.Join(r.Both, ",") != "CMU" || strings.Join(r.ModeUnknown, ",") != "X" {
		t.Fatal("discipline buckets", r.Line, r.Char, r.Both, r.ModeUnknown)
	}
}

func TestBothIsCompatibleWithEither(t *testing.T) {
	for _, other := range []string{"line", "char", "both"} {
		r := analyse(t, Site{Name: "B", Mode: "both"}, Site{Name: "O", Mode: other})
		if len(r.Disagree) != 0 {
			t.Errorf("both against %s must not disagree: %v", other, r.Disagree)
		}
	}
	r := analyse(t, Site{Name: "L", Mode: "line"}, Site{Name: "C", Mode: "char"})
	if len(r.Disagree) != 1 {
		t.Fatal("line against char must disagree", r.Disagree)
	}
}

func TestEndOfLineConventions(t *testing.T) {
	r := analyse(t,
		Site{Name: "CMU", EndOfLine: "cr"},
		Site{Name: "UCSB", EndOfLine: "nl"},
		Site{Name: "SDC", EndOfLine: "cr"},
		Site{Name: "X"},
	)
	if len(r.EndOfLine) != 2 || r.EndOfLine[0].Value != "cr" || r.EndOfLine[0].Count != 2 ||
		r.EndOfLine[1].Value != "nl" || r.EndOfLine[1].Count != 1 {
		t.Fatal("end of line tally", r.EndOfLine)
	}
	if strings.Join(r.EOLDistinct, ",") != "cr,nl" {
		t.Fatal("blank cell leaked into the convention set", r.EOLDistinct)
	}
	if strings.Join(r.EOLUnknown, ",") != "X" {
		t.Fatal("unknown end of line", r.EOLUnknown)
	}
}

func TestBufferStatistics(t *testing.T) {
	r := analyse(t,
		Site{Name: "BBN", In: chars(64), Out: chars(64)},
		Site{Name: "SUAI", In: chars(150), Out: chars(150)},
		Site{Name: "UTAH", In: Buffer{Dynamic: true, Note: "dynamic buffer"}, Out: Buffer{Dynamic: true}},
		Site{Name: "SRAI", In: Buffer{Note: "illegible"}, Out: Buffer{}},
	)
	in := r.BufferIn
	if in.Minimum == nil || in.Minimum.Chars != 64 || in.Minimum.Site != "BBN" ||
		in.Maximum == nil || in.Maximum.Chars != 150 || in.Maximum.Site != "SUAI" {
		t.Fatal("dynamic or unknown buffer leaked into the statistics", in)
	}
	if strings.Join(in.Dynamic, ",") != "UTAH" || strings.Join(in.Unknown, ",") != "SRAI" {
		t.Fatal("buffer categories", in.Dynamic, in.Unknown)
	}
	if (Buffer{Dynamic: true, Note: "dynamic buffer"}).Text() != "dynamic (dynamic buffer)" ||
		(Buffer{Note: "illegible"}).Text() != "unknown (illegible)" ||
		(Buffer{}).Text() != "unknown" || chars(80).Text() != "80" {
		t.Fatal("a dynamic or blank buffer must never render as a number")
	}
	only := analyse(t, Site{Name: "UTAH", In: Buffer{Dynamic: true}, Out: Buffer{Dynamic: true}})
	if only.BufferIn.Minimum != nil || only.BufferOut.Maximum != nil {
		t.Fatal("no fixed size reported, so there is no minimum or maximum", only.BufferIn)
	}
}

func TestEchoErrorAndPaperTape(t *testing.T) {
	r := analyse(t,
		Site{Name: "CMU", Echo: "assumes terminal wants echo", Error: new(bool), Tape: yes()},
		Site{Name: "CASE", Echo: "assumes terminal wants echo", Error: new(bool), Tape: new(bool)},
		Site{Name: "RADC", Echo: "no echo", Error: yes(), Tape: yes()},
		Site{Name: "LL"},
	)
	if len(r.Echo) != 2 || r.Echo[0].Value != "assumes terminal wants echo" || r.Echo[0].Count != 2 ||
		strings.Join(r.Echo[0].Sites, ",") != "CMU,CASE" || r.Echo[1].Value != "no echo" || r.Echo[1].Count != 1 {
		t.Fatal("echo tally", r.Echo)
	}
	if strings.Join(r.EchoUnknown, ",") != "LL" {
		t.Fatal("blank echo must be unknown", r.EchoUnknown)
	}
	if strings.Join(r.ErrorYes, ",") != "RADC" || strings.Join(r.ErrorNo, ",") != "CMU,CASE" ||
		strings.Join(r.ErrorUnknown, ",") != "LL" {
		t.Fatal("error detection", r.ErrorYes, r.ErrorNo, r.ErrorUnknown)
	}
	if strings.Join(r.TapeYes, ",") != "CMU,RADC" || strings.Join(r.TapeNo, ",") != "CASE" ||
		strings.Join(r.TapeUnknown, ",") != "LL" {
		t.Fatal("punched paper tape", r.TapeYes, r.TapeNo, r.TapeUnknown)
	}
}

func TestCoverageGapsAreNeverDefaults(t *testing.T) {
	r := analyse(t, Site{Name: "X"})
	want := []string{
		"1 line or char", "2 terminal I/O buffer (IN)", "2 terminal I/O buffer (OUT)",
		"3 end of line", "6 internal representation", "8 initial echo mode",
		"9 error detection", "10 punched paper tape",
	}
	if len(r.Gaps) != len(want) {
		t.Fatalf("got %d gaps, want %d: %v", len(r.Gaps), len(want), r.Gaps)
	}
	for i, column := range want {
		if r.Gaps[i].Site != "X" || r.Gaps[i].Column != column {
			t.Fatalf("gap %d: got %v, want X / %s", i, r.Gaps[i], column)
		}
	}
	full := analyse(t, Site{Name: "Y", Mode: "both", In: chars(80), Out: chars(80), EndOfLine: "cr",
		Repr: "ascii", Echo: "echo", Error: new(bool), Tape: new(bool)})
	if len(full.Gaps) != 0 {
		t.Fatal("a completely filled row has no gaps", full.Gaps)
	}
}

func TestRejections(t *testing.T) {
	negative, oversized, size := -1, maxBuffer+1, 10
	many := make([]Site, maxSites+1)
	for i := range many {
		many[i] = Site{Name: fmt.Sprintf("site %d", i)}
	}
	for _, c := range []struct {
		name  string
		sites []Site
	}{
		{"no sites", []Site{}},
		{"more than fifty sites", many},
		{"blank site name", []Site{{Name: "   "}}},
		{"line-or-char outside the allowed set", []Site{{Name: "A", Mode: "LINE"}}},
		{"internal representation outside the allowed set", []Site{{Name: "A", Repr: "utf-8"}}},
		{"end of line outside the allowed set", []Site{{Name: "A", EndOfLine: "newline"}}},
		{"negative buffer size", []Site{{Name: "A", In: Buffer{Chars: &negative}}}},
		{"buffer size above the bound", []Site{{Name: "A", Out: Buffer{Chars: &oversized}}}},
		{"buffer both a size and dynamic", []Site{{Name: "A", In: Buffer{Chars: &size, Dynamic: true}}}},
		{"duplicate site name", []Site{{Name: "A"}, {Name: "A"}}},
	} {
		if _, err := plan(Scenario{Sites: c.sites}); err == nil {
			t.Errorf("%s: expected an error, got none", c.name)
		}
	}
	if _, err := plan(Scenario{Sites: many[:maxSites]}); err != nil {
		t.Fatal("exactly fifty sites must be accepted:", err)
	}
}

func TestShippedChartTranscription(t *testing.T) {
	data, err := os.ReadFile("scenario.json")
	if err != nil {
		t.Fatal(err)
	}
	var s Scenario
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	r, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Sites) != 16 {
		t.Fatalf("the chart has 16 site rows, transcription has %d", len(r.Sites))
	}
	if strings.Join(r.EBCDIC, ",") != "UCLA,UCSB,SDC,RAND,LL" {
		t.Fatal("EBCDIC sites", r.EBCDIC)
	}
	if len(r.ASCII) != 11 || len(r.Conversion) != len(r.ASCII)*len(r.EBCDIC) {
		t.Fatal("conversion pairs", len(r.ASCII), len(r.Conversion))
	}
	if strings.Join(r.EOLDistinct, ",") != "cr,nl" {
		t.Fatal("end of line conventions", r.EOLDistinct)
	}
	if len(r.Gaps) != 13 {
		t.Fatalf("got %d coverage gaps, want the 13 unreadable or N/A cells: %v", len(r.Gaps), r.Gaps)
	}
}
