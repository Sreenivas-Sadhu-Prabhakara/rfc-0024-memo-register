package main

import "testing"

func one(t *testing.T, requests ...Request) CaseReport {
	t.Helper()
	r, err := plan(Scenario{[]Case{{"case", requests}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Cases[0]
}

// The law covers all four operations identically: only the actor's own socket.
func TestOwnershipAcrossOperations(t *testing.T) {
	for _, operation := range []string{"connect", "accept", "send", "receive"} {
		for _, tc := range []struct {
			actor, owner, reason string
			allowed              bool
		}{
			{"alice", "alice", "matching owner", true},
			{"bob", "alice", "owner mismatch", false},
			{"Alice", "alice", "owner mismatch", false},
			{"alice ", "alice", "owner mismatch", false},
		} {
			row := one(t, Request{tc.actor, tc.owner, operation})
			got := row.Results[0]
			if got.Allowed != tc.allowed || got.Reason != tc.reason || got.Error != "" {
				t.Fatalf("%s %q/%q: %+v", operation, tc.actor, tc.owner, got)
			}
			if got.OperationText() == "not one of the four RFC 49 operations" {
				t.Fatalf("%s is an RFC 49 operation", operation)
			}
			allowed, denied := 0, 1
			if tc.allowed {
				allowed, denied = 1, 0
			}
			if row.Allowed != allowed || row.Denied != denied || row.Rejected != 0 {
				t.Fatalf("%s %q/%q counters: %+v", operation, tc.actor, tc.owner, row)
			}
		}
	}
}

// Every rejection the lab recognises, reported rather than fatal.
func TestRejectedRequests(t *testing.T) {
	for _, tc := range []struct {
		request Request
		message string
	}{
		{Request{"", "alice", "send"}, "actor and owner required"},
		{Request{"alice", "", "send"}, "actor and owner required"},
		{Request{"", "", "send"}, "actor and owner required"},
		{Request{"alice", "alice", "unknown"}, "unsupported operation"},
		{Request{"alice", "alice", ""}, "unsupported operation"},
		{Request{"alice", "alice", "CONNECT"}, "unsupported operation"},
		{Request{"alice", "alice", "close"}, "unsupported operation"},
	} {
		if _, err := check(tc.request); err == nil || err.Error() != tc.message {
			t.Fatalf("%+v: %v", tc.request, err)
		}
		row := one(t, tc.request)
		got := row.Results[0]
		if got.Error != tc.message || got.Allowed || got.Reason != "rejected before the ownership check" {
			t.Fatalf("%+v: %+v", tc.request, got)
		}
		if row.Rejected != 1 || row.Allowed != 0 || row.Denied != 0 {
			t.Fatalf("%+v counters: %+v", tc.request, row)
		}
	}
	// A rejected request is never decided, so an unsupported operation on a
	// matching owner must not come back allowed.
	if got := one(t, Request{"alice", "alice", "close"}).Results[0]; got.Allowed {
		t.Fatal("decided a rejected request", got)
	}
}

func TestMixedCaseCountersAndIndependence(t *testing.T) {
	row := one(t,
		Request{"alice", "alice", "send"},
		Request{"bob", "alice", "send"},
		Request{"alice", "alice", "receive"},
		Request{"", "alice", "connect"},
		Request{"alice", "alice", "telnet"},
	)
	if len(row.Results) != 5 || row.Allowed != 2 || row.Denied != 1 || row.Rejected != 2 {
		t.Fatalf("%+v", row)
	}
	if row.Results[4].OperationText() != "not one of the four RFC 49 operations" {
		t.Fatal(row.Results[4])
	}
	report, err := plan(Scenario{[]Case{
		{"first", []Request{{"alice", "alice", "send"}}},
		{"second", []Request{{"bob", "alice", "send"}}},
	}})
	if err != nil || len(report.Cases) != 2 {
		t.Fatal(report, err)
	}
	if report.Cases[0].Allowed != 1 || report.Cases[0].Denied != 0 || report.Cases[1].Allowed != 0 || report.Cases[1].Denied != 1 {
		t.Fatalf("%+v", report.Cases)
	}
	if report.Cases[0].Name != "first" || report.Cases[1].Name != "second" {
		t.Fatalf("case order: %+v", report.Cases)
	}
}

func TestScenarioLimits(t *testing.T) {
	valid := []Request{{"alice", "alice", "send"}}
	many := make([]Request, 200)
	for i := range many {
		many[i] = valid[0]
	}
	row := one(t, many...)
	if row.Allowed != 200 || len(row.Results) != 200 {
		t.Fatalf("%+v", row.Allowed)
	}
	full := make([]Case, 20)
	for i := range full {
		full[i] = Case{string(rune('a' + i)), valid}
	}
	if report, err := plan(Scenario{full}); err != nil || len(report.Cases) != 20 {
		t.Fatal(err)
	}
	for name, s := range map[string]Scenario{
		"no cases":        {nil},
		"empty cases":     {[]Case{}},
		"21 cases":        {append(append([]Case{}, full...), Case{"extra", valid})},
		"blank name":      {[]Case{{"", valid}}},
		"whitespace name": {[]Case{{" ", valid}}},
		"untrimmed name":  {[]Case{{" x", valid}}},
		"long name":       {[]Case{{string(make([]byte, 101)), valid}}},
		"duplicate name":  {[]Case{{"case", valid}, {"case", valid}}},
		"no requests":     {[]Case{{"case", nil}}},
		"201 requests":    {[]Case{{"case", make([]Request, 201)}}},
	} {
		if _, err := plan(s); err == nil {
			t.Fatalf("accepted %s", name)
		}
	}
}
