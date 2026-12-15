package main

import (
	"strings"
	"testing"
)

func one(t *testing.T, reply string) Result {
	t.Helper()
	r, err := plan(Scenario{Cases: []Case{{Name: "case", Reply: reply}}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Results[0]
}

// TestHardcodedReplyStillYieldsTwoAndThree pins the one input this lab used to
// hardcode inside main: four octets 00 00 00 02, answered 2 and 3. It must give
// the same answer now that it arrives through the scenario file.
func TestHardcodedReplyStillYieldsTwoAndThree(t *testing.T) {
	receive, send, err := sockets([]byte{0, 0, 0, 2})
	if err != nil || receive != 2 || send != 3 {
		t.Fatalf("sockets: %d %d %v", receive, send, err)
	}
	r := one(t, "00 00 00 02")
	if r.Error != "" || r.Octets != 4 || r.Receive != 2 || r.Send != 3 || r.Pair != "2 and 3" {
		t.Fatalf("%+v", r)
	}
}

// TestSockets keeps every case the pre-upgrade test covered.
func TestSockets(t *testing.T) {
	for _, tc := range []struct {
		name          string
		in            []byte
		receive, send uint32
		err           string
	}{
		{name: "four octets, even", in: []byte{0, 0, 0, 2}, receive: 2, send: 3},
		// Width and parity are the only checks; allocation policy is not modelled.
		{name: "socket zero is accepted", in: []byte{0, 0, 0, 0}, receive: 0, send: 1},
		{name: "largest even value, successor does not wrap", in: []byte{255, 255, 255, 254}, receive: 4294967294, send: 4294967295},
		{name: "most significant octet first", in: []byte{1, 2, 3, 4}, receive: 16909060, send: 16909061},
		{name: "no octets", in: nil, err: "require four bytes"},
		{name: "three octets", in: []byte{0, 0, 2}, err: "require four bytes"},
		{name: "five octets", in: []byte{0, 0, 0, 0, 0}, err: "require four bytes"},
		{name: "odd value", in: []byte{0, 0, 0, 1}, err: "require even receive socket"},
		{name: "odd value at the top of the range", in: []byte{255, 255, 255, 255}, err: "require even receive socket"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			receive, send, err := sockets(tc.in)
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Fatalf("got %v, want %q", err, tc.err)
				}
				if receive != 0 || send != 0 {
					t.Fatalf("rejected reply returned %d %d", receive, send)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if receive != tc.receive || send != tc.send {
				t.Fatalf("got %d %d, want %d %d", receive, send, tc.receive, tc.send)
			}
			if send != receive+1 {
				t.Fatalf("partner %d is not the successor of %d", send, receive)
			}
		})
	}
}

// TestSuccessorNeverWraps checks the property the even-number rule buys: for
// every even 32-bit SS, SS+1 is still a 32-bit socket greater than SS.
func TestSuccessorNeverWraps(t *testing.T) {
	for _, n := range []uint32{0, 2, 4, 1024, 65534, 2147483648, 4294967292, 4294967294} {
		receive, send, err := sockets([]byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)})
		if err != nil {
			t.Fatalf("%d: %v", n, err)
		}
		if receive != n || send != n+1 || send <= receive {
			t.Fatalf("%d gave %d %d", n, receive, send)
		}
	}
}

func TestPlanReportsPerCaseRejections(t *testing.T) {
	for _, tc := range []struct {
		name, reply, want string
	}{
		{"odd reply", "00 00 00 01", "require even receive socket"},
		{"too narrow", "0002", "require four bytes"},
		{"too wide", "00 00 00 00 02", "require four bytes"},
		{"empty reply", "", "require four bytes"},
		{"non-hex digit", "00 00 00 0z", "reply is not hex octets: encoding/hex: invalid byte: U+007A 'z'"},
		{"odd number of hex digits", "00 00 00 2", "reply is not hex octets: encoding/hex: odd length hex string"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := one(t, tc.reply)
			if r.Error != tc.want {
				t.Fatalf("got %q, want %q", r.Error, tc.want)
			}
			if r.Receive != 0 || r.Send != 0 || r.Pair != "" {
				t.Fatalf("rejected case carries a pair: %+v", r)
			}
		})
	}
}

func TestPlanAcceptsHexSpellings(t *testing.T) {
	for _, reply := range []string{"00 00 00 02", "00000002", "0000 0002", "00 00 00 02 "} {
		r := one(t, reply)
		if r.Error != "" || r.Receive != 2 || r.Send != 3 {
			t.Fatalf("%q: %+v", reply, r)
		}
		// The reply is echoed exactly as supplied.
		if r.Reply != reply {
			t.Fatalf("echoed %q, want %q", r.Reply, reply)
		}
	}
	// Upper case hex is accepted too.
	if r := one(t, "FF FF FF FE"); r.Error != "" || r.Receive != 4294967294 {
		t.Fatalf("%+v", r)
	}
}

func TestCasesAreIndependent(t *testing.T) {
	r, err := plan(Scenario{Cases: []Case{
		{Name: "first", Reply: "00 00 04 00"},
		{Name: "second", Reply: "00 00 00 01"},
		{Name: "third", Reply: "00 00 04 00"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 3 {
		t.Fatalf("want 3 results, got %d", len(r.Results))
	}
	if r.Results[0].Receive != 1024 || r.Results[0].Send != 1025 {
		t.Fatalf("%+v", r.Results[0])
	}
	if r.Results[1].Error != "require even receive socket" {
		t.Fatalf("%+v", r.Results[1])
	}
	// A rejection in an earlier case must not disturb a later one, and the same
	// reply may appear in more than one case.
	if r.Results[2].Error != "" || r.Results[2].Receive != 1024 {
		t.Fatalf("%+v", r.Results[2])
	}
}

func TestScenarioEnvelopeValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cases []Case
	}{
		{"no cases", nil},
		{"empty case list", []Case{}},
		{"far too many cases", make([]Case, 21)},
		{"blank name", []Case{{Name: "", Reply: "00 00 00 02"}}},
		{"untrimmed name", []Case{{Name: " x", Reply: "00 00 00 02"}}},
		{"overlong name", []Case{{Name: strings.Repeat("x", 101), Reply: "00 00 00 02"}}},
		{"duplicate names", []Case{{Name: "x", Reply: "00 00 00 02"}, {Name: "x", Reply: "00 00 00 04"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := plan(Scenario{Cases: tc.cases}); err == nil {
				t.Fatal("accepted an invalid scenario")
			}
		})
	}
	// Twenty cases and a hundred-byte name are the accepted boundaries.
	twenty := make([]Case, 20)
	for i := range twenty {
		twenty[i] = Case{Name: strings.Repeat("x", 100) + string(rune('a'+i)), Reply: "00 00 00 02"}
	}
	if _, err := plan(Scenario{Cases: twenty}); err == nil {
		t.Fatal("a 101-byte name must be rejected")
	}
	for i := range twenty {
		twenty[i].Name = strings.Repeat("x", 99) + string(rune('a'+i))
	}
	r, err := plan(Scenario{Cases: twenty})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 20 {
		t.Fatalf("want 20 results, got %d", len(r.Results))
	}
}
