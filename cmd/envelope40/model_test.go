package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func c(v uint16) *uint16 { return &v }
func n(v uint32) *uint32 { return &v }
func inspect(t *testing.T, v Envelope) Result {
	t.Helper()
	r, e := plan(Scenario{[]Envelope{v}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Results[0]
}
func TestAllCodeValues(t *testing.T) {
	for code := uint16(0); code < 256; code++ {
		r := inspect(t, Envelope{"case", c(code), n(1), "1"})
		assigned := code == 0 || code == 1 || code == 2 || (code >= 16 && code <= 19) || (code >= 32 && code <= 40)
		if r.Assigned != assigned || len(r.Issues) != map[bool]int{true: 0, false: 1}[assigned] {
			t.Fatalf("%02x %+v", code, r)
		}
	}
	for _, v := range []struct {
		code  uint16
		class string
	}{{0, "unspecified"}, {1, "resource"}, {2, "resource"}, {16, "status"}, {19, "status"}, {32, "content"}, {40, "content"}, {3, "unassigned"}, {255, "unassigned"}} {
		if r := inspect(t, Envelope{"class", c(v.code), n(0), ""}); r.Class != v.class {
			t.Fatal(r)
		}
	}
}
func TestBitLengthsAndBoundaries(t *testing.T) {
	for _, size := range []int{0, 1, 7, 8, 9, 65535} {
		r := inspect(t, Envelope{"length", c(1), n(uint32(size)), strings.Repeat("1", size)})
		if !r.LengthMatches || r.ActualBits != uint32(size) {
			t.Fatal(r)
		}
	}
	r := inspect(t, Envelope{"mismatch", c(33), n(16), "01010101"})
	if r.LengthMatches || len(r.Issues) != 1 {
		t.Fatal(r)
	}
	r = inspect(t, Envelope{"both", c(255), n(0), "1"})
	if len(r.Issues) != 2 {
		t.Fatal(r)
	}
}
func TestInvalidInput(t *testing.T) {
	for _, v := range []Envelope{{"x", nil, n(0), ""}, {"x", c(256), n(0), ""}, {"x", c(0), nil, ""}, {"x", c(0), n(65536), ""}, {"x", c(0), n(0), strings.Repeat("0", 65536)}, {"x", c(0), n(1), "2"}, {"x", c(0), n(1), "１"}, {" ", c(0), n(0), ""}} {
		if _, e := plan(Scenario{[]Envelope{v}}); e == nil {
			t.Fatal("accepted invalid envelope")
		}
	}
	if _, e := plan(Scenario{}); e == nil {
		t.Fatal("empty scenario")
	}
	v := Envelope{"x", c(0), n(0), ""}
	if _, e := plan(Scenario{[]Envelope{v, v}}); e == nil {
		t.Fatal("duplicate name")
	}
	if _, e := plan(Scenario{make([]Envelope, 101)}); e == nil {
		t.Fatal("too many envelopes")
	}
}
func TestCLI(t *testing.T) {
	data, e := os.ReadFile("envelopes.json")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = run(nil, bytes.NewReader(data), &out); e != nil {
		t.Fatal(e)
	}
	var r Report
	if e = json.Unmarshal(out.Bytes(), &r); e != nil || len(r.Results) != 7 || r.Passing != 5 || r.Review != 2 {
		t.Fatal("JSON", e, r)
	}
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(data), &out); e != nil || !strings.Contains(out.String(), "10-0F") {
		t.Fatal("HTML", e)
	}
	for _, s := range []string{"null", string(data) + "{}", "{\"envelopes\":[],\"unknown\":true}", strings.Repeat(" ", 262145), strings.Replace(string(data), "\"code\": 1", "\"code\": -1", 1)} {
		if e = run(nil, strings.NewReader(s), &bytes.Buffer{}); e == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	// The CLI's total input limit must still permit a maximal-length command.
	v := Envelope{"max", c(1), n(65535), strings.Repeat("0", 65535)}
	raw, _ := json.Marshal(Scenario{[]Envelope{v}})
	out.Reset()
	if e = run(nil, bytes.NewReader(raw), &out); e != nil {
		t.Fatal("maximum command via CLI", e)
	}
	v.Name = "<script>alert(1)</script>"
	v.CommandBits = ""
	v.DeclaredBits = n(0)
	raw, _ = json.Marshal(Scenario{[]Envelope{v}})
	out.Reset()
	if e = run([]string{"-html"}, bytes.NewReader(raw), &out); e != nil || strings.Contains(out.String(), "<script>") {
		t.Fatal("escaping", e)
	}
}
