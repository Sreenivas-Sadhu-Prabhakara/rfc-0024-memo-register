package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func profile() Profile {
	return Profile{Escape: "~", CharacterDelete: "@", LineDelete: "%", LogicalLineEnd: "#", SystemEscape: "|", HostLineEnd: "cr"}
}

func translate(t *testing.T, keys string) Result {
	t.Helper()
	r, e := plan(Scenario{Profile: profile(), Sequences: []Sequence{{Name: "case", Keys: keys}}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

// The three parts of the coverage partition must account for every ASCII code.
func TestCoveragePartition(t *testing.T) {
	c := coverage()
	for _, w := range []struct {
		label string
		got   int
		want  int
	}{
		{"graphic keys", c.GraphicKeys, 88},
		{"control keys", c.ControlKeys, 4},
		{"keyable keys", c.KeyableKeys, 92},
		{"directly keyable codes", c.DirectlyKeyable, 90},
		{"escape-only codes", c.EscapeOnly, 38},
		{"unreachable codes", c.Unreachable, 0},
		{"sum", c.Sum, 128},
		{"unkeyable graphics", len(c.UnkeyableGraphics), 7},
		{"unkeyable controls", len(c.UnkeyableControls), 31},
		{"keys with no single ASCII code", len(c.KeysWithoutASCII), 2},
	} {
		if w.got != w.want {
			t.Fatalf("%s = %d want %d", w.label, w.got, w.want)
		}
	}
	if !c.SumsTo128 {
		t.Fatal("partition does not sum to 128")
	}
	if c.DirectlyKeyable+c.EscapeOnly+c.Unreachable != 128 {
		t.Fatal("parts do not add to 128")
	}
	if len(c.UnkeyableGraphics)+len(c.UnkeyableControls) != c.EscapeOnly {
		t.Fatal("the listed codes do not match the escape-only count")
	}
	// The two keys with no ASCII code are not ASCII codes with no key.
	if c.GraphicKeys+c.ControlKeys-2 != c.DirectlyKeyable {
		t.Fatal("cent and NL are not excluded from the directly keyable codes")
	}
	for _, e := range c.UnkeyableGraphics {
		if !strings.ContainsRune(unkeyable, rune(e.Code)) {
			t.Fatalf("%s is not one of the seven unkeyable graphics", e.Name)
		}
	}
	for _, e := range c.UnkeyableControls {
		if e.Code >= 0x20 && e.Code != 0x7f {
			t.Fatalf("%s is not a control code", e.Name)
		}
		if e.Code == 0x08 || e.Code == 0x09 {
			t.Fatalf("%s can be keyed directly on a 2741", e.Name)
		}
	}
}

func TestTranslation(t *testing.T) {
	for _, c := range []struct {
		name     string
		keys     string
		lines    []string
		pending  string
		user     []string
		findings []string
	}{
		{name: "clean line closed by NL", keys: "AB\n", lines: []string{"AB"}},
		{name: "character delete removes itself and one preceding character", keys: "ABC@\n", lines: []string{"AB"}},
		{name: "character delete removes only one character each time", keys: "ABCD@@\n", lines: []string{"AB"}},
		{name: "character delete at line start has nothing to delete", keys: "@AB\n", lines: []string{"AB"},
			findings: []string{"keystroke 1: character delete with nothing to delete; the input line was empty"}},
		{name: "character delete after a closed line has nothing to delete", keys: "AB\n@CD\n", lines: []string{"AB", "CD"},
			findings: []string{"keystroke 4: character delete with nothing to delete; the input line was empty"}},
		{name: "line delete clears the current line only", keys: "AB\nCD%EF\n", lines: []string{"AB", "EF"}},
		{name: "line delete on an empty line", keys: "%AB\n", lines: []string{"AB"},
			findings: []string{"keystroke 1: line delete on an empty input line; nothing to delete"}},
		{name: "logical line end closes a line and starts another", keys: "AB#CD\n", lines: []string{"AB", "CD"}},
		// This lab's rule: a line end delivers a line only if something was keyed since the last one.
		{name: "logical line end then NL makes no empty extra line", keys: "AB#\nCD\n", lines: []string{"AB", "CD"}},
		{name: "NL then NL makes no empty line", keys: "AB\n\nCD\n", lines: []string{"AB", "CD"}},
		{name: "escape reaches a brace the keyboard cannot key", keys: "~7BA~7D\n", lines: []string{"{A}"}},
		{name: "escape reaches a control the keyboard cannot key", keys: "A~1B\n", lines: []string{"A<ESC>"}},
		{name: "escape can also name a directly keyable code", keys: "~41B\n", lines: []string{"AB"}},
		{name: "lower-case hexadecimal digits are accepted", keys: "~7b\n", lines: []string{"{"}},
		{name: "dangling escape at the end of input", keys: "AB~", pending: "AB",
			findings: []string{"keystroke 3: escape left dangling at the end of input; no target code followed it"}},
		{name: "escape abandoned by a key that is not a hexadecimal digit", keys: "~ZQ\n", lines: []string{"ZQ"},
			findings: []string{"keystroke 2: escape sequence abandoned; Z is not a hexadecimal digit"}},
		{name: "system escape routes text to the user program", keys: "AB|CD|EF\n", lines: []string{"ABEF"}, user: []string{"CD"}},
		{name: "an excursion never closed still goes to the user program", keys: "AB\n|CD", lines: []string{"AB"}, user: []string{"CD"},
			findings: []string{"the system-escape excursion was never closed; the rest of the input went to the user program"}},
		// This lab's rule: inside an excursion every key is literal text for the user program.
		{name: "editing characters inside an excursion are literal", keys: "|A@B#|\n", user: []string{"A@B#"}},
		{name: "the cent key has no single ASCII code", keys: "A¢B\n", lines: []string{"AB"},
			findings: []string{"keystroke 2: the cent key has no single ASCII code; nothing delivered to the server host"}},
		{name: "BS and HT are keyed directly", keys: "A\b\t\n", lines: []string{"A<BS><HT>"}},
		{name: "empty sequence", keys: ""},
	} {
		got := translate(t, c.keys)
		if len(got.Lines) != len(c.lines) {
			t.Fatalf("%s: lines %+v want %v", c.name, got.Lines, c.lines)
		}
		for i, want := range c.lines {
			if got.Lines[i].Text != want || got.Lines[i].Index != i+1 {
				t.Fatalf("%s: line %d = %+v want %q", c.name, i+1, got.Lines[i], want)
			}
			for _, code := range got.Lines[i].Codes {
				if code < 0 || code > 127 {
					t.Fatalf("%s: delivered %d outside 0..127", c.name, code)
				}
			}
		}
		if c.pending == "" && got.Pending != nil {
			t.Fatalf("%s: unexpected pending line %+v", c.name, got.Pending)
		}
		if c.pending != "" && (got.Pending == nil || got.Pending.Text != c.pending) {
			t.Fatalf("%s: pending line %+v want %q", c.name, got.Pending, c.pending)
		}
		if len(got.UserProgram) != len(c.user) {
			t.Fatalf("%s: user program %v want %v", c.name, got.UserProgram, c.user)
		}
		for i, want := range c.user {
			if got.UserProgram[i] != want {
				t.Fatalf("%s: user program %d = %q want %q", c.name, i, got.UserProgram[i], want)
			}
		}
		if len(got.Findings) != len(c.findings) {
			t.Fatalf("%s: findings %v want %v", c.name, got.Findings, c.findings)
		}
		for i, want := range c.findings {
			if got.Findings[i] != want {
				t.Fatalf("%s: finding %d = %q want %q", c.name, i, got.Findings[i], want)
			}
		}
		if len(got.Keys) != len([]rune(c.keys)) {
			t.Fatalf("%s: %d keystroke rows want %d", c.name, len(got.Keys), len([]rune(c.keys)))
		}
	}
}

// Text sent to the user program must never reach the server host.
func TestUserProgramTextIsExcludedFromTheServerStream(t *testing.T) {
	got := translate(t, "AB|SUPPRESS|EF\n")
	if len(got.Lines) != 1 || got.Lines[0].Text != "ABEF" {
		t.Fatalf("server stream = %+v", got.Lines)
	}
	if strings.Contains(got.Lines[0].Text, "SUPPRESS") {
		t.Fatal("user-program text reached the server host")
	}
}

// The escape form of this lab reaches every one of the 128 ASCII codes, and only those.
func TestEscapeReachesEveryASCIICode(t *testing.T) {
	for code := 0; code < 128; code++ {
		got := translate(t, fmt.Sprintf("~%02X", code))
		if got.Pending == nil || len(got.Pending.Codes) != 1 || got.Pending.Codes[0] != code {
			t.Fatalf("escape to %d delivered %+v", code, got.Pending)
		}
		if len(got.Findings) != 0 {
			t.Fatalf("escape to %d: %v", code, got.Findings)
		}
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"no sequences", func(s *Scenario) { s.Sequences = nil }},
		{"too many sequences", func(s *Scenario) {
			for len(s.Sequences) <= 20 {
				s.Sequences = append(s.Sequences, Sequence{Name: fmt.Sprint(len(s.Sequences)), Keys: "A"})
			}
		}},
		{"blank sequence name", func(s *Scenario) { s.Sequences[0].Name = "" }},
		{"untrimmed sequence name", func(s *Scenario) { s.Sequences[0].Name = " case " }},
		{"over-long sequence name", func(s *Scenario) { s.Sequences[0].Name = strings.Repeat("n", 101) }},
		{"escape equals character delete", func(s *Scenario) { s.Profile.CharacterDelete = s.Profile.Escape }},
		{"line delete equals logical line end", func(s *Scenario) { s.Profile.LineDelete = s.Profile.LogicalLineEnd }},
		{"system escape equals escape", func(s *Scenario) { s.Profile.SystemEscape = s.Profile.Escape }},
		{"special character is a control", func(s *Scenario) { s.Profile.Escape = "\n" }},
		{"special character is non-ASCII", func(s *Scenario) { s.Profile.LineDelete = "¢" }},
		{"special character is two characters", func(s *Scenario) { s.Profile.SystemEscape = "||" }},
		{"special character is empty", func(s *Scenario) { s.Profile.CharacterDelete = "" }},
		{"special character is not on the 2741 keyboard", func(s *Scenario) { s.Profile.Escape = "{" }},
		{"unknown host line end", func(s *Scenario) { s.Profile.HostLineEnd = "crlf" }},
		{"blank host line end", func(s *Scenario) { s.Profile.HostLineEnd = "" }},
		{"keyed graphic the 2741 cannot key", func(s *Scenario) { s.Sequences[0].Keys = "A{B" }},
		{"keyed control the 2741 cannot key", func(s *Scenario) { s.Sequences[0].Keys = "A\x1bB" }},
		{"keyed character outside ASCII", func(s *Scenario) { s.Sequences[0].Keys = "Aé" }},
		{"too many keystrokes", func(s *Scenario) { s.Sequences[0].Keys = strings.Repeat("A", 1025) }},
		{"escape target code above 127", func(s *Scenario) { s.Sequences[0].Keys = "~FF" }},
		{"escape target code at the top of a byte", func(s *Scenario) { s.Sequences[0].Keys = "~80" }},
	} {
		s := Scenario{Profile: profile(), Sequences: []Sequence{{Name: "case", Keys: "A"}}}
		c.change(&s)
		if _, e := plan(s); e == nil {
			t.Fatalf("accepted %s", c.name)
		}
	}
	s := Scenario{Profile: profile(), Sequences: []Sequence{{Name: "case", Keys: strings.Repeat("A", 1024)}}}
	r, e := plan(s)
	if e != nil || r.Results[0].Pending == nil || len(r.Results[0].Pending.Codes) != 1024 {
		t.Fatal("rejected the maximum keystroke count", e)
	}
	if _, e := plan(Scenario{Profile: profile(), Sequences: []Sequence{{Name: "case", Keys: "~7F"}}}); e != nil {
		t.Fatal("rejected the highest valid target code", e)
	}
}

func TestHostLineEnd(t *testing.T) {
	for _, c := range []struct {
		host string
		code int
	}{{"cr", 13}, {"lf", 10}} {
		p := profile()
		p.HostLineEnd = c.host
		r, e := plan(Scenario{Profile: p, Sequences: []Sequence{{Name: "case", Keys: "A\n"}}})
		if e != nil || r.HostLineEndCode == nil || *r.HostLineEndCode != c.code {
			t.Fatalf("%s: %+v %v", c.host, r.HostLineEndCode, e)
		}
	}
	p := profile()
	p.HostLineEnd = "nl"
	r, e := plan(Scenario{Profile: p, Sequences: []Sequence{{Name: "case", Keys: "A\n"}}})
	if e != nil || r.HostLineEndCode != nil || r.HostLineEndText() != "no single ASCII code" {
		t.Fatalf("nl: %+v %v", r.HostLineEndCode, e)
	}
}

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("scenario.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	if len(r.Results) != 4 || r.Coverage.Sum != 128 || !r.Coverage.SumsTo128 {
		t.Fatal(r.Coverage)
	}
	if len(r.Results[1].Lines) != 1 || r.Results[1].Lines[0].Text != "OPEN<SP>HOST" {
		t.Fatal("fixture lost its line editing", r.Results[1].Lines)
	}
	if len(r.Results[2].Lines) != 2 || r.Results[2].Lines[0].Text != "SET<SP>{A}" {
		t.Fatal("fixture lost its escaped braces", r.Results[2].Lines)
	}
	if len(r.Results[3].UserProgram) != 1 || r.Results[3].UserProgram[0] != "SUPPRESS TYPEOUT" || len(r.Results[3].Findings) != 2 {
		t.Fatal("fixture lost its excursion or findings", r.Results[3])
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "SET&lt;SP&gt;{A}") {
		t.Fatal("HTML report", e)
	}
	escaped := Scenario{Profile: profile(), Sequences: []Sequence{{Name: "<script>alert(1)</script>", Keys: "A"}}}
	raw, _ := json.Marshal(escaped)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", e)
	}
	for _, v := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatalf("accepted invalid JSON %.20q", v)
		}
	}
	if e = run([]string{"unexpected"}, bytes.NewReader(data), &out); e == nil {
		t.Fatal("accepted an unexpected argument")
	}
}
