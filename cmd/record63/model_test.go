package main

import (
	"strings"
	"testing"
)

// The inspector itself, over every type the meeting agreed on plus the cases
// the pre-upgrade test covered: a local type whose second byte is present, an
// empty record, a local type that stops before its second byte, and a type
// byte outside 0..5.
func TestInspect(t *testing.T) {
	for _, c := range []struct {
		record  []byte
		name    string
		payload string
	}{
		{[]byte{0, 72, 73}, "bits", "HI"},
		{[]byte{1, 65}, "ascii8", "A"},
		{[]byte{2, 193}, "ebcdic", "\xc1"},
		{[]byte{3, 65}, "ascii7", "A"},
		{[]byte{4, 9, 65}, "your-local", "A"},
		{[]byte{5, 9, 65, 66}, "my-local", "AB"},
		{[]byte{1}, "ascii8", ""},
		{[]byte{4, 9}, "your-local", ""},
	} {
		name, payload, err := inspect(c.record)
		if err != nil || name != c.name || string(payload) != c.payload {
			t.Fatalf("inspect(%v) = %q, %q, %v; want %q, %q", c.record, name, payload, err, c.name, c.payload)
		}
	}
	for _, record := range [][]byte{nil, {}, {4}, {5}, {6}, {7}, {255}} {
		if name, payload, err := inspect(record); err == nil {
			t.Fatalf("inspect(%v) = %q, %q; want an error", record, name, payload)
		}
	}
}

// The record that used to be hardcoded inside main() must still give its
// original answer now that it arrives as input.
func TestFormerlyHardcodedRecordStillReportsAscii8A(t *testing.T) {
	name, payload, err := inspect([]byte{1, 65})
	if err != nil || name != "ascii8" || string(payload) != "A" {
		t.Fatalf("inspect([1 65]) = %q, %q, %v; want \"ascii8\", \"A\"", name, payload, err)
	}
	report, err := plan(Scenario{Cases: []Case{{Name: "shipped", Record: []int{1, 65}}}})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Results[0]
	if got.Error != "" || got.Type != "ascii8" || got.PayloadText != "A" || len(got.Payload) != 1 || got.Payload[0] != 65 {
		t.Fatalf("plan lost the original answer: %+v", got)
	}
	if got.TypeByte == nil || *got.TypeByte != 1 || got.LocalType != nil {
		t.Fatalf("type byte reporting wrong: %+v", got)
	}
}

// inspect copies the payload, so a caller cannot reach back into the record.
func TestInspectCopiesPayload(t *testing.T) {
	record := []byte{1, 65}
	_, payload, err := inspect(record)
	if err != nil {
		t.Fatal(err)
	}
	payload[0] = 66
	if record[1] != 65 {
		t.Fatal("inspect aliased the caller's record")
	}
}

func TestPlanResults(t *testing.T) {
	for _, c := range []struct {
		record    []int
		typeName  string
		localType int
		payload   string
		rejection string
	}{
		{record: []int{1, 65}, typeName: "ascii8", localType: -1, payload: "A"},
		{record: []int{0, 72, 73}, typeName: "bits", localType: -1, payload: "HI"},
		{record: []int{4, 9, 65, 66}, typeName: "your-local", localType: 9, payload: "AB"},
		{record: []int{5, 200}, typeName: "my-local", localType: 200, payload: ""},
		{record: []int{2, 0, 193}, typeName: "ebcdic", localType: -1, payload: `\x00\xc1`},
		{record: nil, localType: -1, rejection: "missing type"},
		{record: []int{}, localType: -1, rejection: "missing type"},
		{record: []int{6, 65}, localType: -1, rejection: "unknown type"},
		{record: []int{4}, localType: -1, rejection: "missing local type"},
		{record: []int{256}, localType: -1, rejection: "not a value in 0..255"},
		{record: []int{-1}, localType: -1, rejection: "not a value in 0..255"},
	} {
		report, err := plan(Scenario{Cases: []Case{{Name: "case", Record: c.record}}})
		if err != nil {
			t.Fatalf("plan(%v): %v", c.record, err)
		}
		if len(report.Results) != 1 {
			t.Fatalf("plan(%v) returned %d results", c.record, len(report.Results))
		}
		got := report.Results[0]
		if c.rejection != "" {
			if !strings.Contains(got.Error, c.rejection) {
				t.Fatalf("plan(%v) error = %q; want it to mention %q", c.record, got.Error, c.rejection)
			}
			if got.Type != "" || got.TypeByte != nil || len(got.Payload) != 0 {
				t.Fatalf("rejected case still reported a type: %+v", got)
			}
			continue
		}
		if got.Error != "" {
			t.Fatalf("plan(%v) rejected a valid record: %q", c.record, got.Error)
		}
		if got.Type != c.typeName || got.PayloadText != c.payload {
			t.Fatalf("plan(%v) = %q, %q; want %q, %q", c.record, got.Type, got.PayloadText, c.typeName, c.payload)
		}
		if c.localType < 0 {
			if got.LocalType != nil {
				t.Fatalf("plan(%v) invented a second type byte: %+v", c.record, got)
			}
		} else if got.LocalType == nil || *got.LocalType != c.localType {
			t.Fatalf("plan(%v) second type byte = %v; want %d", c.record, got.LocalType, c.localType)
		}
		if got.RecordText() == "" || got.PayloadOctets() == "" {
			t.Fatalf("plan(%v) rendered empty octet text: %+v", c.record, got)
		}
	}
}

func TestPlanRunsEveryCaseIndependently(t *testing.T) {
	report, err := plan(Scenario{Cases: []Case{
		{Name: "ascii", Record: []int{1, 65}},
		{Name: "undefined", Record: []int{9}},
		{Name: "local", Record: []int{5, 1, 66}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ascii8", "", "my-local"}
	if len(report.Results) != len(want) {
		t.Fatalf("got %d results, want %d", len(report.Results), len(want))
	}
	for i, typeName := range want {
		if report.Results[i].Type != typeName {
			t.Fatalf("result %d = %+v; want type %q", i, report.Results[i], typeName)
		}
	}
	if report.Results[1].Error == "" || report.Results[0].Error != "" || report.Results[2].Error != "" {
		t.Fatal("a rejected case did not stay confined to its own row")
	}
}

func TestPlanAcceptsTheLargestRecord(t *testing.T) {
	record := make([]int, maxRecord)
	record[0] = 1
	for i := 1; i < len(record); i++ {
		record[i] = 65
	}
	report, err := plan(Scenario{Cases: []Case{{Name: "full", Record: record}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := report.Results[0]; got.Error != "" || len(got.Payload) != maxRecord-1 {
		t.Fatalf("largest record = %q, %d payload octets", got.Error, len(got.Payload))
	}
	report, err = plan(Scenario{Cases: []Case{{Name: "over", Record: make([]int, maxRecord+1)}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.Results[0].Error, "exceeds") {
		t.Fatalf("an over-long record was accepted: %+v", report.Results[0])
	}
}

func TestPlanRejectsInvalidScenarios(t *testing.T) {
	many := make([]Case, 21)
	for i := range many {
		many[i] = Case{Name: string(rune('a' + i)), Record: []int{1}}
	}
	for name, cases := range map[string][]Case{
		"empty case list": nil,
		"no cases at all": {},
		"far too many":    many,
		"blank name":      {{Name: "", Record: []int{1}}},
		"whitespace name": {{Name: "   ", Record: []int{1}}},
		"untrimmed name":  {{Name: " record ", Record: []int{1}}},
		"over-long name":  {{Name: strings.Repeat("x", 101), Record: []int{1}}},
		"duplicate names": {{Name: "record", Record: []int{1}}, {Name: "record", Record: []int{2}}},
		"blank second":    {{Name: "record", Record: []int{1}}, {Name: "", Record: []int{2}}},
	} {
		if _, err := plan(Scenario{Cases: cases}); err == nil {
			t.Fatalf("accepted invalid scenario: %s", name)
		}
	}
	if _, err := plan(Scenario{Cases: []Case{{Name: strings.Repeat("x", 100), Record: []int{1}}}}); err != nil {
		t.Fatalf("rejected a valid 100-byte name: %v", err)
	}
	if _, err := plan(Scenario{Cases: make([]Case, 20)}); err == nil {
		t.Fatal("accepted twenty blank names")
	}
}
