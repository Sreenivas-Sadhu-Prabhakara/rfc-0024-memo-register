package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func upperProfile() Profile {
	return Profile{DefaultCase: "upper", CaseShift: "^", ControlEscape: "#", EchoCase: 2}
}
func translate(t *testing.T, p Profile, keys string) Result {
	t.Helper()
	r, e := plan(Scenario{Profile: p, Sequences: []Sequence{{Name: "case", Keys: keys}}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}

func TestTranslation(t *testing.T) {
	lower := upperProfile()
	lower.DefaultCase = "lower"
	for _, c := range []struct {
		name     string
		profile  Profile
		keys     string
		codes    []int
		emitted  []string
		findings []string
	}{
		{"default upper case", upperProfile(), "a", []int{65}, []string{"A"}, nil},
		{"default lower case", lower, "A", []int{97}, []string{"a"}, nil},
		{"shift flips exactly one key", upperProfile(), "^ab", []int{97, 66}, []string{"none", "a", "B"}, nil},
		{"shift flips one key downward from lower default", lower, "^ab", []int{65, 98}, []string{"none", "A", "b"}, nil},
		{"control escape on C", upperProfile(), "#C", []int{3}, []string{"none", "ETX"}, nil},
		{"control escape on lower c", upperProfile(), "#c", []int{3}, []string{"none", "ETX"}, nil},
		{"control escape reaches DEL", upperProfile(), "#?", []int{127}, []string{"none", "DEL"}, nil},
		{"control escape on a format control key", upperProfile(), "#M", []int{13}, []string{"none", "CR"}, nil},
		{"no control equivalent is flagged", upperProfile(), "#1A", []int{65}, []string{"none", "none", "A"},
			[]string{`key 2: control escape applied to "1", which has no control equivalent; nothing emitted`}},
		{"dangling case shift", upperProfile(), "a^", []int{65}, []string{"A", "none"},
			[]string{"key 2: case shift struck at the end of the sequence with nothing to modify"}},
		{"dangling control escape", upperProfile(), "a#", []int{65}, []string{"A", "none"},
			[]string{"key 2: control escape struck at the end of the sequence with nothing to modify"}},
		// Precedence: modifiers never stack, so the key after a modifier is always data.
		{"escape then shift character", upperProfile(), "#^", []int{30}, []string{"none", "RS"}, nil},
		{"shift then escape character", upperProfile(), "^#A", []int{35, 65}, []string{"none", "#", "A"}, nil},
		{"shift then shift character", upperProfile(), "^^a", []int{94, 65}, []string{"none", "^", "A"}, nil},
		{"escape then escape character", upperProfile(), "##", []int{}, []string{"none", "none"},
			[]string{`key 2: control escape applied to "#", which has no control equivalent; nothing emitted`}},
		{"empty sequence", upperProfile(), "", []int{}, []string{}, nil},
	} {
		got := translate(t, c.profile, c.keys)
		if len(got.Codes) != len(c.codes) {
			t.Fatalf("%s: codes %v want %v", c.name, got.Codes, c.codes)
		}
		for i, want := range c.codes {
			if got.Codes[i] != want {
				t.Fatalf("%s: code %d = %d want %d", c.name, i, got.Codes[i], want)
			}
		}
		if len(got.Keys) != len(c.emitted) {
			t.Fatalf("%s: %d key rows want %d", c.name, len(got.Keys), len(c.emitted))
		}
		for i, want := range c.emitted {
			if got.Keys[i].Emitted != want || got.Keys[i].Index != i+1 || got.Keys[i].Struck != string(c.keys[i]) {
				t.Fatalf("%s: key row %d = %+v want emitted %q", c.name, i+1, got.Keys[i], want)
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
		if !got.Within {
			t.Fatalf("%s: reported a code outside the 128-code set", c.name)
		}
		for _, code := range got.Codes {
			if code < 0 || code > 127 {
				t.Fatalf("%s: emitted %d outside 0..127", c.name, code)
			}
		}
	}
}

// '#' plus every printable key must either emit a code in 0..127 or be flagged, never both and never neither.
func TestEveryEscapedKeyIsInRangeOrFlagged(t *testing.T) {
	for k := byte(0x20); k <= 0x7e; k++ {
		if k == '#' || k == '^' {
			continue
		}
		got := translate(t, upperProfile(), "#"+string(k))
		row := got.Keys[1]
		if row.Code == nil {
			if len(got.Findings) != 1 || row.Emitted != "none" {
				t.Fatalf("key %q: unflagged impossible conversion %+v", string(k), got)
			}
			continue
		}
		if len(got.Findings) != 0 || *row.Code < 0 || *row.Code > 127 || !got.Within {
			t.Fatalf("key %q: %+v", string(k), got)
		}
	}
}

func TestPlainKeysSpanTheCodeSet(t *testing.T) {
	var keys strings.Builder
	for k := byte(0x20); k <= 0x7e; k++ {
		if k == '#' || k == '^' {
			continue
		}
		keys.WriteByte(k)
	}
	got := translate(t, upperProfile(), keys.String())
	if len(got.Codes) != keys.Len() || len(got.Findings) != 0 || !got.Within {
		t.Fatal(got)
	}
	for _, c := range got.Codes {
		if c < 0x20 || c > 0x7e {
			t.Fatalf("plain key emitted %d", c)
		}
	}
}

func TestEchoResponsibility(t *testing.T) {
	for echo, want := range map[int]string{1: "serving site", 2: "user site", 3: "user site"} {
		p := upperProfile()
		p.EchoCase = echo
		r, e := plan(Scenario{Profile: p, Sequences: []Sequence{{Name: "case", Keys: "a"}}})
		if e != nil || r.EchoedBy != want {
			t.Fatal(echo, r.EchoedBy, e)
		}
		if (echo == 1) != strings.Contains(r.EchoNote, "explicitly command the server") {
			t.Fatal("convention 3A note", echo, r.EchoNote)
		}
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*Scenario)
	}{
		{"no sequences", func(s *Scenario) { s.Sequences = nil }},
		{"too many sequences", func(s *Scenario) { s.Sequences = make([]Sequence, 21) }},
		{"blank sequence name", func(s *Scenario) { s.Sequences[0].Name = "" }},
		{"untrimmed sequence name", func(s *Scenario) { s.Sequences[0].Name = " case" }},
		{"long sequence name", func(s *Scenario) { s.Sequences[0].Name = strings.Repeat("x", 101) }},
		{"bad default case", func(s *Scenario) { s.Profile.DefaultCase = "mixed" }},
		{"empty default case", func(s *Scenario) { s.Profile.DefaultCase = "" }},
		{"echo case zero", func(s *Scenario) { s.Profile.EchoCase = 0 }},
		{"echo case four", func(s *Scenario) { s.Profile.EchoCase = 4 }},
		{"empty case shift", func(s *Scenario) { s.Profile.CaseShift = "" }},
		{"two-character case shift", func(s *Scenario) { s.Profile.CaseShift = "^^" }},
		{"non-ASCII case shift", func(s *Scenario) { s.Profile.CaseShift = "é" }},
		{"empty control escape", func(s *Scenario) { s.Profile.ControlEscape = "" }},
		{"two-character control escape", func(s *Scenario) { s.Profile.ControlEscape = "##" }},
		{"non-ASCII control escape", func(s *Scenario) { s.Profile.ControlEscape = "é" }},
		{"shift equals escape", func(s *Scenario) { s.Profile.ControlEscape = s.Profile.CaseShift }},
		{"control character in the typed stream", func(s *Scenario) { s.Sequences[0].Keys = "a\tb" }},
		{"high byte in the typed stream", func(s *Scenario) { s.Sequences[0].Keys = "aé" }},
		{"too many keys", func(s *Scenario) { s.Sequences[0].Keys = strings.Repeat("a", 1025) }},
	} {
		s := Scenario{Profile: upperProfile(), Sequences: []Sequence{{Name: "case", Keys: "a"}}}
		c.change(&s)
		if _, e := plan(s); e == nil {
			t.Fatalf("accepted %s", c.name)
		}
	}
	s := Scenario{Profile: upperProfile(), Sequences: []Sequence{{Name: "case", Keys: strings.Repeat("a", 1024)}}}
	if r, e := plan(s); e != nil || len(r.Results[0].Codes) != 1024 {
		t.Fatal("rejected the maximum key count", e)
	}
}

func TestCLI(t *testing.T) {
	data, e := os.ReadFile("keystrokes.json")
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
	if len(r.Results) != 4 || r.EchoedBy != "user site" {
		t.Fatal(r)
	}
	if len(r.Results[1].Codes) != 9 || r.Results[1].Codes[8] != 3 {
		t.Fatal("fixture lost its control code", r.Results[1].Codes)
	}
	if len(r.Results[2].Findings) != 1 || len(r.Results[3].Findings) != 1 {
		t.Fatal("fixture lost its findings", r.Results[2], r.Results[3])
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "<td>ETX</td>") {
		t.Fatal("HTML report", e)
	}
	escaped := Scenario{Profile: upperProfile(), Sequences: []Sequence{{Name: "<script>alert(1)</script>", Keys: "a"}}}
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
