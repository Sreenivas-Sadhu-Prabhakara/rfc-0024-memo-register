package main

import (
	"bytes"
	"strings"
	"testing"
)

func ptr(v int) *int { return &v }

func one(t *testing.T, s Socket) SocketReport {
	t.Helper()
	r, err := plan(Scenario{Sockets: []Socket{s}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Sockets[0]
}

func walked(t *testing.T, events ...Event) Report {
	t.Helper()
	r, err := plan(Scenario{Queue: events})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// RFC 109: the LOGGER waits for an RTS for socket X'0A 0000 01', which the
// note decomposes as home X'0A', user X'0000' and tag X'01' (send gender).
func TestLoggerICPSocketDecodes(t *testing.T) {
	for _, spelling := range []string{"0A 0000 01", "0A000001", "0a000001"} {
		got := one(t, Socket{Name: "icp", Hex: spelling, ClaimedHost: ptr(0x0A)})
		if got.Home != 0x0A {
			t.Fatalf("%s: home = %#x, want 0x0A", spelling, got.Home)
		}
		if got.User != 0x0000 {
			t.Fatalf("%s: user = %#x, want 0x0000", spelling, got.User)
		}
		if got.Tag != 0x01 {
			t.Fatalf("%s: tag = %#x, want 0x01", spelling, got.Tag)
		}
		if got.Gender != "send" || !got.GenderDefined {
			t.Fatalf("%s: gender = %q (defined %v), want send", spelling, got.Gender, got.GenderDefined)
		}
		if !got.IsLoggerICP {
			t.Fatalf("%s: not recognised as the LOGGER's ICP socket", spelling)
		}
		if got.SocketID != "0A000001" {
			t.Fatalf("%s: socket_id = %q, want 0A000001", spelling, got.SocketID)
		}
		if got.HomeMatches == nil || !*got.HomeMatches || len(got.Findings) != 0 {
			t.Fatalf("%s: unexpected findings %v", spelling, got.Findings)
		}
		want := []Field{{"home", 0, 8}, {"user", 8, 16}, {"tag (gender)", 24, 8}}
		if len(got.Fields) != len(want) {
			t.Fatalf("%s: %d fields, want %d", spelling, len(got.Fields), len(want))
		}
		for i, w := range want {
			if got.Fields[i] != w {
				t.Fatalf("%s: field %d = %+v, want %+v", spelling, i, got.Fields[i], w)
			}
		}
	}
}

// The 32 bit width is arrived at from the field widths, not typed in.
func TestFieldWidthsSumTo32(t *testing.T) {
	fields, total := layout()
	sum := 0
	at := 0
	for _, f := range fields {
		if f.Offset != at {
			t.Fatalf("field %q starts at %d, want %d", f.Name, f.Offset, at)
		}
		at += f.Width
		sum += f.Width
	}
	if sum != 32 || total != 32 || at != 32 {
		t.Fatalf("field widths sum to %d (layout total %d, walk reached %d), want 32", sum, total, at)
	}
	r, err := plan(Scenario{Sockets: []Socket{{Name: "icp", Hex: "0A000001"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.ComputedBits != 32 || !r.MatchesStated || r.LoggerICPSocket != "0A000001" {
		t.Fatalf("report = %d bits, matches %v, icp %q", r.ComputedBits, r.MatchesStated, r.LoggerICPSocket)
	}
}

// RFC 109 names only X'01'. Any other tag is undefined, never guessed.
func TestUndefinedTagsAreNotGuessed(t *testing.T) {
	for _, tag := range []int{0x00, 0x02, 0x03, 0x7F, 0x80, 0xFF} {
		got := one(t, Socket{Name: "other", Home: ptr(0x0A), User: ptr(1), Tag: ptr(tag)})
		if got.Gender != "undefined" || got.GenderDefined {
			t.Fatalf("tag %#x: gender = %q (defined %v), want undefined", tag, got.Gender, got.GenderDefined)
		}
		if len(got.Findings) != 1 || !strings.Contains(got.Findings[0], "undefined") {
			t.Fatalf("tag %#x: findings = %v", tag, got.Findings)
		}
	}
	if got := one(t, Socket{Name: "send", Hex: "0A000101"}); got.Gender != "send" || got.Findings != nil {
		t.Fatalf("send tag reported as %q with findings %v", got.Gender, got.Findings)
	}
}

func TestMaximumFieldValuesAccepted(t *testing.T) {
	got := one(t, Socket{Name: "max", Home: ptr(0xFF), User: ptr(0xFFFF), Tag: ptr(0xFF)})
	if got.Home != 0xFF || got.User != 0xFFFF || got.Tag != 0xFF {
		t.Fatalf("got home %#x user %#x tag %#x", got.Home, got.User, got.Tag)
	}
	if got.SocketID != "FFFFFFFF" {
		t.Fatalf("socket_id = %q, want FFFFFFFF", got.SocketID)
	}
	// The hex and field forms must agree.
	if hexForm := one(t, Socket{Name: "max", Hex: "FFFFFFFF"}); hexForm.Home != got.Home || hexForm.User != got.User || hexForm.Tag != got.Tag {
		t.Fatalf("hex form %+v disagrees with field form %+v", hexForm, got)
	}
	if zero := one(t, Socket{Name: "zero", Home: ptr(0), User: ptr(0), Tag: ptr(0)}); zero.SocketID != "00000000" || zero.Home != 0 {
		t.Fatalf("zero socket = %+v", zero)
	}
}

func TestHomeMismatchIsAFindingNotAnError(t *testing.T) {
	got := one(t, Socket{Name: "elsewhere", Hex: "1F000201", ClaimedHost: ptr(0x0A)})
	if got.Home != 0x1F {
		t.Fatalf("home = %#x, want 0x1F", got.Home)
	}
	if got.HomeMatches == nil || *got.HomeMatches || got.HomeAgrees() {
		t.Fatal("mismatched home reported as agreeing")
	}
	if len(got.Findings) != 1 || !strings.Contains(got.Findings[0], "does not match") {
		t.Fatalf("findings = %v", got.Findings)
	}
	if got.ClaimedHostHex() != "0A" {
		t.Fatalf("claimed host rendered %q", got.ClaimedHostHex())
	}
	if ok := one(t, Socket{Name: "ok", Hex: "0A000101", ClaimedHost: ptr(0x0A)}); !ok.HomeAgrees() || ok.Findings != nil {
		t.Fatalf("matching home reported as a finding: %v", ok.Findings)
	}
	if none := one(t, Socket{Name: "unclaimed", Hex: "1F000201"}); none.HomeMatches != nil || !none.HomeAgrees() || none.ClaimedHostHex() != "" {
		t.Fatal("home compared against a host that was never claimed")
	}
}

// Requests stack while the ICP socket is busy and are served in arrival order.
func TestQueueStacksThenServesInArrivalOrder(t *testing.T) {
	r := walked(t,
		Event{Name: "request", Who: "UCLA"},
		Event{Name: "request", Who: "SRI"},
		Event{Name: "request", Who: "Utah"},
		Event{Name: "service", Socket: "0A 0001 00"},
		Event{Name: "service", Socket: "0A000200"},
		Event{Name: "service", Socket: "0A000300"},
	)
	if r.MaxDepth != 3 {
		t.Fatalf("max queue depth = %d, want 3", r.MaxDepth)
	}
	if r.Served != 3 || r.Refused != 0 || len(r.StillWaiting) != 0 {
		t.Fatalf("served %d refused %d waiting %v", r.Served, r.Refused, r.StillWaiting)
	}
	wantDepth := [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 2}, {2, 1}, {1, 0}}
	for i, w := range wantDepth {
		if got := [2]int{r.Steps[i].DepthBefore, r.Steps[i].DepthAfter}; got != w {
			t.Fatalf("step %d depth %v, want %v", i+1, got, w)
		}
	}
	for i, who := range []string{"UCLA", "SRI", "Utah"} {
		s := r.Steps[3+i]
		if s.Serving != who {
			t.Fatalf("step %d served %q, want %q (arrival order)", s.Index, s.Serving, who)
		}
		if !s.ICPReleased {
			t.Fatalf("step %d did not release the ICP socket", s.Index)
		}
	}
	if r.Steps[3].HandedOut != "0A000100" || r.Steps[4].HandedOut != "0A000200" {
		t.Fatalf("receive sockets handed out: %q, %q", r.Steps[3].HandedOut, r.Steps[4].HandedOut)
	}
	if r.Steps[0].HandedOut != "" || r.Steps[0].ICPReleased || r.Steps[0].Serving != "" {
		t.Fatalf("a request served someone: %+v", r.Steps[0])
	}
}

func TestRefusalAndRequestsLeftWaiting(t *testing.T) {
	r := walked(t,
		Event{Name: "request", Who: "UCLA"},
		Event{Name: "request", Who: "SRI"},
		Event{Name: "refuse"},
		Event{Name: "request", Who: "RAND"},
	)
	if r.Served != 0 || r.Refused != 1 {
		t.Fatalf("served %d refused %d", r.Served, r.Refused)
	}
	if r.Steps[2].Serving != "UCLA" || r.Steps[2].HandedOut != "" || !r.Steps[2].ICPReleased {
		t.Fatalf("refusal step = %+v", r.Steps[2])
	}
	if len(r.StillWaiting) != 2 || r.StillWaiting[0] != "SRI" || r.StillWaiting[1] != "RAND" {
		t.Fatalf("still waiting = %v, want [SRI RAND]", r.StillWaiting)
	}
	if r.MaxDepth != 2 {
		t.Fatalf("max queue depth = %d, want 2", r.MaxDepth)
	}
}

func TestRejections(t *testing.T) {
	fifty := func(n int) []Socket {
		out := make([]Socket, n)
		for i := range out {
			out[i] = Socket{Name: "s", Hex: "0A000001"}
		}
		return out
	}
	events := func(n int) []Event {
		out := make([]Event, n)
		for i := range out {
			out[i] = Event{Name: "request", Who: "caller"}
		}
		return out
	}
	for _, tc := range []struct {
		name string
		s    Scenario
	}{
		{"no sockets and no requests", Scenario{}},
		{"empty slices", Scenario{Sockets: []Socket{}, Queue: []Event{}}},
		{"more than 50 sockets", Scenario{Sockets: fifty(51)}},
		{"more than 50 queue events", Scenario{Queue: events(51)}},
		{"blank socket name", Scenario{Sockets: []Socket{{Name: "  ", Hex: "0A000001"}}}},
		{"over-long socket name", Scenario{Sockets: []Socket{{Name: strings.Repeat("x", maxNameBytes+1), Hex: "0A000001"}}}},
		{"malformed hex", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A00zz01"}}}},
		{"signed hex", Scenario{Sockets: []Socket{{Name: "s", Hex: "+0A00001"}}}},
		{"three octets", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A0000"}}}},
		{"five octets", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A00000101"}}}},
		{"empty hex and no fields", Scenario{Sockets: []Socket{{Name: "s"}}}},
		{"partial fields", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(10)}}}},
		{"hex and fields together", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A000001", Tag: ptr(1)}}}},
		{"home below zero", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(-1), User: ptr(0), Tag: ptr(1)}}}},
		{"home above 255", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(256), User: ptr(0), Tag: ptr(1)}}}},
		{"tag below zero", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(10), User: ptr(0), Tag: ptr(-1)}}}},
		{"tag above 255", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(10), User: ptr(0), Tag: ptr(256)}}}},
		{"user below zero", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(10), User: ptr(-1), Tag: ptr(1)}}}},
		{"user above 65535", Scenario{Sockets: []Socket{{Name: "s", Home: ptr(10), User: ptr(65536), Tag: ptr(1)}}}},
		{"claimed host above 255", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A000001", ClaimedHost: ptr(256)}}}},
		{"claimed host below zero", Scenario{Sockets: []Socket{{Name: "s", Hex: "0A000001", ClaimedHost: ptr(-1)}}}},
		{"unknown event name", Scenario{Queue: []Event{{Name: "stack", Who: "UCLA"}}}},
		{"empty event name", Scenario{Queue: []Event{{Who: "UCLA"}}}},
		{"service with an empty queue", Scenario{Queue: []Event{{Name: "service", Socket: "0A000100"}}}},
		{"service after the queue drains", Scenario{Queue: []Event{
			{Name: "request", Who: "UCLA"},
			{Name: "service", Socket: "0A000100"},
			{Name: "service", Socket: "0A000200"},
		}}},
		{"refuse with an empty queue", Scenario{Queue: []Event{{Name: "refuse"}}}},
		{"request without a who", Scenario{Queue: []Event{{Name: "request"}}}},
		{"request with a blank who", Scenario{Queue: []Event{{Name: "request", Who: " "}}}},
		{"request handing out a socket", Scenario{Queue: []Event{{Name: "request", Who: "UCLA", Socket: "0A000100"}}}},
		{"service without a socket", Scenario{Queue: []Event{
			{Name: "request", Who: "UCLA"},
			{Name: "service"},
		}}},
		{"service with malformed socket", Scenario{Queue: []Event{
			{Name: "request", Who: "UCLA"},
			{Name: "service", Socket: "0A0001"},
		}}},
		{"service naming who", Scenario{Queue: []Event{
			{Name: "request", Who: "UCLA"},
			{Name: "service", Who: "SRI", Socket: "0A000100"},
		}}},
		{"refuse handing out a socket", Scenario{Queue: []Event{
			{Name: "request", Who: "UCLA"},
			{Name: "refuse", Socket: "0A000100"},
		}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := plan(tc.s)
			if err == nil {
				t.Fatalf("accepted invalid input, got %+v", got)
			}
			if len(got.Sockets) != 0 || len(got.Steps) != 0 {
				t.Fatalf("partial report returned alongside an error: %+v", got)
			}
		})
	}
	// The boundaries themselves are accepted.
	if _, err := plan(Scenario{Sockets: fifty(maxItems), Queue: events(maxItems)}); err != nil {
		t.Fatalf("%d sockets and %d events rejected: %v", maxItems, maxItems, err)
	}
}

func TestHTMLEscaping(t *testing.T) {
	r, err := plan(Scenario{
		Sockets: []Socket{{Name: "<script>alert(1)</script>", Hex: "0A000001"}},
		Queue:   []Event{{Name: "request", Who: "<img onerror=x>"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, r); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "<script>alert(1)</script>") || strings.Contains(out, "<img onerror=x>") {
		t.Fatal("unescaped input reached the page")
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Fatal("escaped name missing from the page")
	}
}

func TestCLIRoundTrip(t *testing.T) {
	in := `{"sockets":[{"name":"icp","hex":"0A 0000 01"}]}`
	var out bytes.Buffer
	if err := run(nil, strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"gender": "send"`) {
		t.Fatalf("JSON output = %s", out.String())
	}
	out.Reset()
	if err := run([]string{"-html"}, strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<!doctype html>") {
		t.Fatal("HTML output missing its doctype")
	}
	if err := run(nil, strings.NewReader(`{"sockets":[],"queue":[]}`), &bytes.Buffer{}); err == nil {
		t.Fatal("empty scenario accepted by the CLI")
	}
	if err := run(nil, strings.NewReader(`{"unknown":1}`), &bytes.Buffer{}); err == nil {
		t.Fatal("unknown field accepted by the CLI")
	}
}
