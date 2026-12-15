package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// one runs plan() over a single stream, which is the path the CLI takes.
func one(t *testing.T, hex string) Result {
	t.Helper()
	r, err := plan(Scenario{Streams: []Stream{{Name: "case", Hex: hex}}})
	if err != nil {
		t.Fatalf("plan(%q): %v", hex, err)
	}
	return r.Results[0]
}

func TestSplitAtInterruptSync(t *testing.T) {
	for _, c := range []struct {
		name, hex     string
		sync          bool
		syncAt        int // -1 when no sync character appeared
		user, super   string
		userN, superN int
		ignored       []Ignored
		extra         []int
	}{
		{
			name: "characters before the sync go to the user process, after it to the supervisor",
			hex:  "44 49 52 80 51 55 49 54", // DIR <sync> QUIT
			sync: true, syncAt: 3,
			user: "DIR", userN: 3, super: "QUIT", superN: 4,
			ignored: []Ignored{}, extra: []int{},
		},
		{
			name: "sync as the very first octet leaves the user process nothing",
			hex:  "80 41 42",
			sync: true, syncAt: 0,
			user: "", userN: 0, super: "AB", superN: 2,
			ignored: []Ignored{}, extra: []int{},
		},
		{
			name: "sync as the very last octet leaves the supervisor nothing",
			hex:  "41 42 80",
			sync: true, syncAt: 2,
			user: "AB", userN: 2, super: "", superN: 0,
			ignored: []Ignored{}, extra: []int{},
		},
		{
			name: "no sync at all: nothing switches and the user process keeps the line",
			hex:  "4c 4f 47 49 4e 0d", // LOGIN<CR>
			sync: false, syncAt: -1,
			user: "LOGIN^M", userN: 6, super: "", superN: 0,
			ignored: []Ignored{}, extra: []int{},
		},
		{
			name: "reserved codes 201 and 377 are ignored and counted on both sides of the sync",
			hex:  "48 81 49 80 ff 53 81",
			sync: true, syncAt: 3,
			user: "HI", userN: 2, super: "S", superN: 1,
			ignored: []Ignored{
				{Offset: 1, Octal: "201", Side: "user process"},
				{Offset: 4, Octal: "377", Side: "supervisory"},
				{Offset: 6, Octal: "201", Side: "supervisory"},
			},
			extra: []int{},
		},
		{
			name: "boundary pair: octal 177 is a defined character, octal 200 is the sync",
			hex:  "7f 80 7f",
			sync: true, syncAt: 1,
			user: "^?", userN: 1, super: "^?", superN: 1,
			ignored: []Ignored{}, extra: []int{},
		},
		{
			name: "house rule: the first sync switches, a second is reported and filtered out",
			hex:  "41 80 42 80 43",
			sync: true, syncAt: 1,
			user: "A", userN: 1, super: "BC", superN: 2,
			ignored: []Ignored{}, extra: []int{3},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := one(t, c.hex)
			if got.Sync != c.sync {
				t.Errorf("interrupt_sync_seen = %v, want %v", got.Sync, c.sync)
			}
			at := -1
			if got.SyncOffset != nil {
				at = *got.SyncOffset
			}
			if at != c.syncAt {
				t.Errorf("sync_byte_offset = %d, want %d", at, c.syncAt)
			}
			if got.User != c.user || got.UserOctets != c.userN {
				t.Errorf("user process = %q (%d octets), want %q (%d)", got.User, got.UserOctets, c.user, c.userN)
			}
			if got.Super != c.super || got.SuperOctets != c.superN {
				t.Errorf("supervisory = %q (%d octets), want %q (%d)", got.Super, got.SuperOctets, c.super, c.superN)
			}
			if !reflect.DeepEqual(got.Ignored, c.ignored) || got.IgnoredOctets != len(c.ignored) {
				t.Errorf("reserved_ignored = %+v (%d), want %+v", got.Ignored, got.IgnoredOctets, c.ignored)
			}
			if !reflect.DeepEqual(got.ExtraSyncs, c.extra) {
				t.Errorf("additional_sync_offsets = %v, want %v", got.ExtraSyncs, c.extra)
			}
			// Every octet is routed exactly once: delivered, ignored, or a sync.
			syncs := len(c.extra)
			if c.sync {
				syncs++
			}
			if got.DeliveredOctets != c.userN+c.superN || got.Octets != got.DeliveredOctets+got.IgnoredOctets+syncs {
				t.Errorf("octets %d != delivered %d + ignored %d + syncs %d", got.Octets, got.DeliveredOctets, got.IgnoredOctets, syncs)
			}
		})
	}
}

func TestSyncTextAndMaximumStream(t *testing.T) {
	if got := one(t, "4100").SyncText(); got != "no interrupt sync character; nothing switched" {
		t.Errorf("SyncText without a sync = %q", got)
	}
	if got := one(t, "41 80").SyncText(); got != "byte 1" {
		t.Errorf("SyncText with a sync = %q", got)
	}
	r := one(t, strings.Repeat("41", maxOctets))
	if r.Octets != maxOctets || r.UserOctets != maxOctets {
		t.Errorf("a %d octet stream must be accepted, got %+v", maxOctets, r)
	}
}

func TestRejections(t *testing.T) {
	for _, c := range []struct {
		name string
		s    Scenario
	}{
		{"no streams", Scenario{}},
		{"empty stream list", Scenario{Streams: []Stream{}}},
		{"more than 20 streams", Scenario{Streams: make([]Stream, maxStreams+1)}},
		{"blank stream name", Scenario{Streams: []Stream{{Name: "   ", Hex: "41"}}}},
		{"missing stream name", Scenario{Streams: []Stream{{Hex: "41"}}}},
		{"non-hex digit", Scenario{Streams: []Stream{{Name: "n", Hex: "4g"}}}},
		{"odd number of hex digits", Scenario{Streams: []Stream{{Name: "n", Hex: "414"}}}},
		{"empty stream", Scenario{Streams: []Stream{{Name: "n", Hex: ""}}}},
		{"stream of whitespace only", Scenario{Streams: []Stream{{Name: "n", Hex: "   "}}}},
		{"more than 4096 octets", Scenario{Streams: []Stream{{Name: "n", Hex: strings.Repeat("41", maxOctets+1)}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := plan(c.s); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
	// A later stream's fault is still caught, and nothing panics.
	if _, err := plan(Scenario{Streams: []Stream{{Name: "ok", Hex: "41"}, {Name: "bad", Hex: "zz"}}}); err == nil {
		t.Fatal("accepted a malformed second stream")
	}
}

type failWriter struct{}

func (failWriter) Write(p []byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data := []byte(`{"streams":[{"name":"Clean split","hex":"44 49 52 80 51 55 49 54"}]}`)
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || len(r.Results) != 1 {
		t.Fatal(err, out.String())
	}
	if r.Results[0].User != "DIR" || r.Results[0].Super != "QUIT" {
		t.Fatalf("round trip = %+v", r.Results[0])
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil || !strings.Contains(out.String(), "<code>QUIT</code>") {
		t.Fatal("HTML report", err)
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, `{"streams":[{"name":"n","hex":"4g"}]}`} {
		if err := run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	raw := []byte(`{"streams":[{"name":"<script>alert(1)</script>","hex":"3c 62 3e"}]}`)
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil || strings.Contains(out.String(), "<script>") || strings.Contains(out.String(), "<code><b></code>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping", err)
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
