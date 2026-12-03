package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func base(frame string) Scenario {
	return Scenario{
		[]Host{{"A", []LocalType{{7, "A-text", "ascii7"}, {1, "A-unicode", "utf8"}, {255, "A-opaque", "opaque"}}}, {"B", []LocalType{{7, "B-bytes", "opaque"}}}},
		[]Message{{"case", "A", "B", frame}},
	}
}
func inspect(t *testing.T, s Scenario) Result {
	t.Helper()
	r, e := plan(s)
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestNamespaceOwnership(t *testing.T) {
	a := inspect(t, base("0007ff"))
	b := inspect(t, base("0107ff"))
	if a.Owner != "B" || a.Representation != "B-bytes" || a.Status != "unchecked" || b.Owner != "A" || b.Representation != "A-text" || b.Status != "invalid payload" {
		t.Fatal(a, b)
	}
	if a.PayloadHex != "FF" || b.PayloadHex != "FF" || a.HeaderBytes != 2 || b.HeaderBytes != 2 {
		t.Fatal("payload changed")
	}
	s := base("0107ff")
	s.Messages[0].Sender, s.Messages[0].Receiver = "B", "A"
	if r := inspect(t, s); r.Owner != "B" || r.Status != "unchecked" {
		t.Fatal("ownership did not follow sender", r)
	}
}
func TestAllASCIIBytes(t *testing.T) {
	for n := 0; n < 256; n++ {
		frame := hex.EncodeToString([]byte{2, byte(n)})
		r := inspect(t, base(frame))
		want := "validated"
		if n > 127 {
			want = "invalid payload"
		}
		if r.Status != want || r.HeaderBytes != 1 || r.PayloadHex != strings.ToUpper(hex.EncodeToString([]byte{byte(n)})) {
			t.Fatal(n, r)
		}
	}
}
func TestLocalRulesAndBoundaries(t *testing.T) {
	for _, v := range []struct{ frame, status string }{{"0100ff", "unchecked"}, {"0000ff", "unchecked"}, {"0101e282ac", "validated"}, {"0101ff", "invalid payload"}, {"01074f4b", "validated"}, {"0009ff", "unsupported"}, {"03c1", "unsupported"}, {"05ff", "unsupported"}, {"ff00", "unsupported"}, {"02", "validated"}} {
		r := inspect(t, base(v.frame))
		if r.Status != v.status {
			t.Fatal(v, r)
		}
	}
	for _, id := range []byte{0, 255} {
		for _, prefix := range []byte{0, 1} {
			s := base(hex.EncodeToString(append([]byte{prefix, id}, []byte{0, 255, 42}...)))
			if id == 255 {
				s.Hosts[1].Types = append(s.Hosts[1].Types, LocalType{255, "B-opaque", "opaque"})
			}
			r := inspect(t, s)
			if r.Status != "unchecked" || r.LocalNumber == nil || *r.LocalNumber != uint16(id) || r.PayloadHex != "00FF2A" {
				t.Fatal("prefix stripping", r)
			}
		}
	}
	s := base("0100" + strings.Repeat("ff", 4094))
	if r := inspect(t, s); r.Status != "unchecked" || len(r.PayloadHex) != 8188 {
		t.Fatal("max frame", r.Status)
	}
}
func TestMalformedAndConfiguration(t *testing.T) {
	for _, v := range []string{"", "0", "zz", "00", "01"} {
		if r := inspect(t, base(v)); r.Status != "malformed" {
			t.Fatal(r)
		}
	}
	for _, change := range []func(*Scenario){
		func(s *Scenario) { s.Hosts = nil }, func(s *Scenario) { s.Messages = nil }, func(s *Scenario) { s.Hosts = append(s.Hosts, s.Hosts[0]) },
		func(s *Scenario) { s.Hosts[0].Types = append(s.Hosts[0].Types, s.Hosts[0].Types[0]) },
		func(s *Scenario) { s.Hosts[0].Types[0].Number = 0 }, func(s *Scenario) { s.Hosts[0].Types[0].Number = 256 },
		func(s *Scenario) { s.Hosts[0].Types[0].Validation = "guess" }, func(s *Scenario) { s.Messages[0].Sender = "missing" },
		func(s *Scenario) { s.Messages[0].MessageHex = strings.Repeat("ff", 4097) }, func(s *Scenario) { s.Messages = append(s.Messages, s.Messages[0]) },
	} {
		s := base("02")
		change(&s)
		if _, e := plan(s); e == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
}
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("messages.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 7 {
		t.Fatal("JSON", e)
	}
	want := []string{"unchecked", "invalid payload", "validated", "unchecked", "malformed", "unsupported", "unsupported"}
	for i, v := range want {
		if r.Results[i].Status != v {
			t.Fatal(r.Results[i])
		}
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "gateway-bytes") {
		t.Fatal("HTML", e)
	}
	for _, v := range []string{"null", string(data) + "{}", "{\"unknown\":true}", strings.Repeat(" ", 65537), strings.Replace(string(data), "\"number\": 7", "\"number\": -1", 1)} {
		if e = run(nil, strings.NewReader(v), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	s := base("02")
	s.Messages[0].Name = "<script>alert(1)</script>"
	raw, _ := json.Marshal(s)
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") {
		t.Fatal("escaping", e)
	}
}
