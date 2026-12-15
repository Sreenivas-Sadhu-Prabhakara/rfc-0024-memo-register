package main

import (
	"reflect"
	"strings"
	"testing"
)

func one(d Descriptor) Scenario { return Scenario{[]Descriptor{d}} }

func TestClassifySections(t *testing.T) {
	for _, c := range []struct {
		name             string
		in               Descriptor
		present, missing []string
	}{
		{
			"all four present",
			Descriptor{Name: "c", Environment: "e", Data: "d", Control: "c", Operations: "o"},
			[]string{"environment", "data", "control", "operations"}, []string{},
		},
		{
			"empty descriptor misses all four in memo order",
			Descriptor{Name: "c"},
			[]string{}, []string{"environment", "data", "control", "operations"},
		},
		{
			"whitespace-only sections are missing",
			Descriptor{Name: "c", Environment: " ", Data: "d", Control: "", Operations: "o"},
			[]string{"data", "operations"}, []string{"environment", "control"},
		},
		{
			"tabs and newlines are whitespace too",
			Descriptor{Name: "c", Environment: "\t", Data: "\n", Control: "\r\n ", Operations: "o"},
			[]string{"operations"}, []string{"environment", "data", "control"},
		},
		{
			"only the operation section omitted",
			Descriptor{Name: "c", Environment: "e", Data: "d", Control: "c"},
			[]string{"environment", "data", "control"}, []string{"operations"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			present, missing := classify(c.in)
			if !reflect.DeepEqual(present, c.present) || !reflect.DeepEqual(missing, c.missing) {
				t.Fatalf("present %v missing %v", present, missing)
			}
			// Every section is in exactly one of the two lists.
			if len(present)+len(missing) != 4 {
				t.Fatalf("lost a section: %v %v", present, missing)
			}
		})
	}
}

func TestPlanReportsEachDescriptor(t *testing.T) {
	report, err := plan(Scenario{[]Descriptor{
		{Name: "complete", Environment: "e", Data: "d", Control: "c", Operations: "o"},
		{Name: "partial", Environment: "e", Data: "d"},
		{Name: "blank", Environment: "  "},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Total != 3 || report.CompleteCount != 1 {
		t.Fatalf("totals: %+v", report)
	}
	if !report.Results[0].Complete || report.Results[0].Verdict() != "complete" || report.Results[0].MissingText() != "none" {
		t.Fatalf("complete row: %+v", report.Results[0])
	}
	if report.Results[1].Complete || report.Results[1].MissingText() != "control, operations" || report.Results[1].PresentText() != "environment, data" {
		t.Fatalf("partial row: %+v", report.Results[1])
	}
	if report.Results[2].Verdict() != "incomplete" || report.Results[2].PresentText() != "none" ||
		report.Results[2].MissingText() != "environment, data, control, operations" {
		t.Fatalf("blank row: %+v", report.Results[2])
	}
}

func TestPlanDescriptorsAreIndependent(t *testing.T) {
	report, err := plan(Scenario{[]Descriptor{
		{Name: "a", Environment: "e", Data: "d", Control: "c", Operations: "o"},
		{Name: "b"},
		{Name: "c", Environment: "e", Data: "d", Control: "c", Operations: "o"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Results[0].Complete || report.Results[1].Complete || !report.Results[2].Complete || report.CompleteCount != 2 {
		t.Fatalf("%+v", report)
	}
}

func TestPlanRejections(t *testing.T) {
	long := strings.Repeat("x", 101)
	for _, c := range []struct {
		name string
		in   Scenario
	}{
		{"no descriptors", Scenario{}},
		{"empty slice", Scenario{[]Descriptor{}}},
		{"more than twenty", Scenario{make([]Descriptor, 21)}},
		{"empty name", one(Descriptor{Name: ""})},
		{"untrimmed name", one(Descriptor{Name: " padded"})},
		{"whitespace name", one(Descriptor{Name: " "})},
		{"name over 100 bytes", one(Descriptor{Name: long})},
		{"duplicate names", Scenario{[]Descriptor{{Name: "same"}, {Name: "same"}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := plan(c.in); err == nil {
				t.Fatal("accepted invalid scenario")
			}
		})
	}
	if _, err := plan(Scenario{make([]Descriptor, 20)}); err == nil {
		t.Fatal("twenty unnamed descriptors should still fail on the name rule")
	}
	named := make([]Descriptor, 20)
	for i := range named {
		named[i].Name = strings.Repeat("n", i+1)
	}
	if report, err := plan(Scenario{named}); err != nil || report.Total != 20 {
		t.Fatal("twenty valid descriptors rejected", err)
	}
	if report, err := plan(one(Descriptor{Name: strings.Repeat("x", 100)})); err != nil || report.Total != 1 {
		t.Fatal("100-byte name rejected", err)
	}
}
