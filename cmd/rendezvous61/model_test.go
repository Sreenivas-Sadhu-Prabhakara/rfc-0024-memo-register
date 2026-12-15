package main

import (
	"fmt"
	"strings"
	"testing"
)

func one(t *testing.T, c Case) Result {
	t.Helper()
	c.Name = "case"
	r, err := plan(Scenario{Cases: []Case{c}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestOriginalFixedExample pins the input this lab used to hardcode inside
// main(): Pair{"s", "r"} on both sides with the payload "ok". Supplied through
// the new scenario input it must still deliver "ok".
func TestOriginalFixedExample(t *testing.T) {
	p := Pair{Send: "s", Receive: "r"}
	out, err := transfer(p, p, []byte("ok"))
	if err != nil || string(out) != "ok" {
		t.Fatalf("transfer: %q %v", out, err)
	}
	r := one(t, Case{Sender: p, Receiver: p, Payload: "ok"})
	if !r.Matched || r.Delivered == nil || *r.Delivered != "ok" || r.Bytes != 2 || r.Error != "" {
		t.Fatalf("%+v", r)
	}
}

func TestRendezvousPredicate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		sender    Pair
		receiver  Pair
		payload   string
		matched   bool
		delivered string
		reason    string
	}{
		{
			name:      "identical pairs match",
			sender:    Pair{"s", "r"},
			receiver:  Pair{"s", "r"},
			payload:   "ok",
			matched:   true,
			delivered: "ok",
			reason:    "monitor matches them up",
		},
		{
			name:     "a different receive port does not match",
			sender:   Pair{"s", "r"},
			receiver: Pair{"s", "other"},
			payload:  "ok",
			reason:   "RECEIVE is pending at port",
		},
		{
			name:     "a different send port does not match",
			sender:   Pair{"s", "r"},
			receiver: Pair{"x", "r"},
			payload:  "ok",
			reason:   "will only accept from port",
		},
		{
			name:     "neither port agrees",
			sender:   Pair{"s", "r"},
			receiver: Pair{"x", "y"},
			reason:   "neither number agrees",
		},
		{
			name:     "two empty pairs never match",
			sender:   Pair{},
			receiver: Pair{},
			reason:   "does not name both port numbers",
		},
		{
			name:     "an identical pair with a missing send port never matches",
			sender:   Pair{"", "r"},
			receiver: Pair{"", "r"},
			payload:  "ok",
			reason:   "does not name both port numbers",
		},
		{
			name:     "an identical pair with a missing receive port never matches",
			sender:   Pair{"s", ""},
			receiver: Pair{"s", ""},
			reason:   "does not name both port numbers",
		},
		{
			name:      "an empty payload still rendezvouses",
			sender:    Pair{"s", "r"},
			receiver:  Pair{"s", "r"},
			matched:   true,
			delivered: "",
			reason:    "monitor matches them up",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := match(tc.sender, tc.receiver); got != tc.matched {
				t.Fatalf("match = %v, want %v", got, tc.matched)
			}
			r := one(t, Case{Sender: tc.sender, Receiver: tc.receiver, Payload: tc.payload})
			if r.Error != "" {
				t.Fatalf("unexpected rejection: %s", r.Error)
			}
			if r.Matched != tc.matched || r.Bytes != len(tc.payload) {
				t.Fatalf("%+v", r)
			}
			if !tc.matched {
				if r.Delivered != nil {
					t.Fatalf("delivered a payload without a rendezvous: %q", *r.Delivered)
				}
			} else if r.Delivered == nil || *r.Delivered != tc.delivered {
				t.Fatalf("delivered %v, want %q", r.Delivered, tc.delivered)
			}
			if !strings.Contains(r.Reason, tc.reason) {
				t.Fatalf("reason %q does not mention %q", r.Reason, tc.reason)
			}
		})
	}
}

// TestTransferCopies pins that the receiving process does not share storage
// with the sending one.
func TestTransferCopies(t *testing.T) {
	p := Pair{"s", "r"}
	payload := []byte("ok")
	out, err := transfer(p, p, payload)
	if err != nil {
		t.Fatal(err)
	}
	payload[0] = 'X'
	if string(out) != "ok" {
		t.Fatalf("delivered payload aliases the sender's buffer: %q", out)
	}
	if _, err := transfer(p, Pair{"x", "r"}, nil); err == nil || err.Error() != "no rendezvous" {
		t.Fatalf("mismatch must report no rendezvous, got %v", err)
	}
}

func TestRejectedCases(t *testing.T) {
	long := strings.Repeat("p", 65)
	for _, tc := range []struct {
		name string
		c    Case
		want string
	}{
		{"whitespace in the send from-port", Case{Sender: Pair{Send: "a b", Receive: "r"}, Receiver: Pair{Send: "a b", Receive: "r"}}, "contains whitespace"},
		{"tab in the receive at-port", Case{Sender: Pair{Send: "s", Receive: "r"}, Receiver: Pair{Send: "s", Receive: "r\tx"}}, "contains whitespace"},
		{"overlong send to-port", Case{Sender: Pair{Send: "s", Receive: long}}, "longer than 64 characters"},
		{"overlong receive from-port", Case{Sender: Pair{Send: "s", Receive: "r"}, Receiver: Pair{Send: long, Receive: "r"}}, "longer than 64 characters"},
		{"oversized payload", Case{Sender: Pair{"s", "r"}, Receiver: Pair{"s", "r"}, Payload: strings.Repeat("x", 4097)}, "over the 4096 byte limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkPorts(tc.c); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkPorts = %v, want %q", err, tc.want)
			}
			// A rejected case is reported in place, not as a run failure.
			r := one(t, tc.c)
			if !strings.Contains(r.Error, tc.want) || r.Matched || r.Delivered != nil {
				t.Fatalf("%+v", r)
			}
		})
	}
	// The boundaries themselves are accepted.
	if err := checkPorts(Case{Sender: Pair{Send: strings.Repeat("p", 64), Receive: "r"}, Payload: strings.Repeat("x", 4096)}); err != nil {
		t.Fatalf("boundary values must be accepted: %v", err)
	}
}

func TestScenarioEnvelopeValidation(t *testing.T) {
	ok := Pair{"s", "r"}
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Sender: ok, Receiver: ok, Payload: "ok"},
		{Name: "second", Sender: Pair{Send: "a b", Receive: "r"}},
		{Name: "third", Sender: ok, Receiver: Pair{"s", "elsewhere"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if !r.Results[0].Matched || r.Results[1].Error == "" || r.Results[2].Matched || r.Results[2].Error != "" {
		t.Fatalf("%+v", r.Results)
	}

	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: ""}}},
		{"untrimmed name", []Case{{Name: " x"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101)}}},
		{"duplicate names", []Case{{Name: "x"}, {Name: "x"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: fmt.Sprintf("case %d", i), Sender: ok, Receiver: ok}
	}
	if _, err := plan(Scenario{Cases: twenty}); err != nil {
		t.Fatalf("20 cases must be accepted: %v", err)
	}
}
