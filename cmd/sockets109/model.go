package main

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"
)

// RFC 109 describes the LOGGER on the Lincoln Laboratory 360/67 waiting for an
// RTS control command for socket X'0A 0000 01', and decomposes that identifier
// as home X'0A', user X'0000' and tag X'01' (send gender). Those are an 8 bit
// home, a 16 bit user and an 8 bit tag. The note separately calls a socket ID
// "32 bit"; this lab adds the three field widths up and asserts the sum is 32
// rather than hardcoding it, so the layout checks itself.
const (
	homeBits = 8
	userBits = 16
	tagBits  = 8

	// statedSocketBits is the width RFC 109 states for a socket ID.
	statedSocketBits = 32

	// sendTag is the only tag RFC 109 gives a meaning: X'01', send gender.
	sendTag = 0x01

	// loggerICP is the LOGGER's ICP socket, X'0A 0000 01'.
	loggerICP = 0x0A000001

	maxItems     = 50
	maxNameBytes = 100
)

// Field is one field of a socket identifier, in bits, most significant first.
type Field struct {
	Name   string `json:"name"`
	Offset int    `json:"bit_offset"`
	Width  int    `json:"bit_width"`
}

// Socket is one identifier presented for decoding. Give it either as Hex, the
// four octets of the identifier, or as all three of Home, User and Tag.
type Socket struct {
	Name string `json:"name"`
	Hex  string `json:"hex,omitempty"`
	Home *int   `json:"home,omitempty"`
	User *int   `json:"user,omitempty"`
	Tag  *int   `json:"tag,omitempty"`
	// ClaimedHost is the host this socket is claimed to belong to. RFC 109
	// gives the Lincoln Laboratory LOGGER home X'0A'; a socket whose home
	// disagrees with the host it is claimed for is reported as a finding.
	ClaimedHost *int `json:"claimed_host,omitempty"`
}

// Event is one thing that happens on the ICP socket. "request" stacks a
// connection request; "service" serves the longest-waiting request and hands
// back a receive socket ID; "refuse" closes the longest-waiting request
// without completing it. RFC 109 describes all three.
type Event struct {
	Name string `json:"event"`
	Who  string `json:"who,omitempty"`
	// Socket is the receive socket ID handed back, required on "service".
	Socket string `json:"socket,omitempty"`
}

// Scenario is a set of socket identifiers to decode plus an ICP queue trace.
// No connection is opened and no RTS is ever sent or received.
type Scenario struct {
	Sockets []Socket `json:"sockets"`
	Queue   []Event  `json:"queue"`
}

// SocketReport is one decoded identifier.
type SocketReport struct {
	Name      string  `json:"name"`
	SocketID  string  `json:"socket_id"`
	Home      int     `json:"home"`
	User      int     `json:"user"`
	Tag       int     `json:"tag"`
	Fields    []Field `json:"fields"`
	TotalBits int     `json:"total_bits"`
	// Gender is what the tag carries. RFC 109 defines only X'01' (send), so
	// any other tag is reported "undefined" rather than guessed at.
	Gender        string   `json:"gender"`
	GenderDefined bool     `json:"gender_defined"`
	IsLoggerICP   bool     `json:"is_logger_icp_socket"`
	ClaimedHost   *int     `json:"claimed_host,omitempty"`
	HomeMatches   *bool    `json:"home_matches_claimed_host,omitempty"`
	Findings      []string `json:"findings,omitempty"`
}

// ClaimedHostHex renders the claimed host, if any, for the report page.
// Templates cannot dereference a pointer and printf would print the address.
func (s SocketReport) ClaimedHostHex() string {
	if s.ClaimedHost == nil {
		return ""
	}
	return fmt.Sprintf("%02X", *s.ClaimedHost)
}

// HomeAgrees reports whether the home matched the claimed host. A nil
// HomeMatches means no host was claimed, so there is nothing to disagree with.
func (s SocketReport) HomeAgrees() bool {
	return s.HomeMatches == nil || *s.HomeMatches
}

// Step is one step of the ICP queue walk.
type Step struct {
	Index       int    `json:"step"`
	Event       string `json:"event"`
	Who         string `json:"who,omitempty"`
	DepthBefore int    `json:"queue_depth_before"`
	DepthAfter  int    `json:"queue_depth_after"`
	Serving     string `json:"serving,omitempty"`
	HandedOut   string `json:"receive_socket_handed_out,omitempty"`
	ICPReleased bool   `json:"icp_socket_released"`
	Note        string `json:"note"`
}

type Report struct {
	Layout []Field `json:"socket_id_layout"`
	// ComputedBits is the sum of the field widths above, not a constant.
	ComputedBits    int            `json:"computed_socket_bits"`
	MatchesStated   bool           `json:"computed_bits_match_rfc_32"`
	LoggerICPSocket string         `json:"logger_icp_socket"`
	Sockets         []SocketReport `json:"sockets"`
	Steps           []Step         `json:"queue_steps"`
	MaxDepth        int            `json:"max_queue_depth"`
	Served          int            `json:"served"`
	Refused         int            `json:"refused"`
	StillWaiting    []string       `json:"still_waiting"`
}

// layout places the three fields of a socket identifier in order, most
// significant first, and returns them with the total width the walk reaches.
func layout() ([]Field, int) {
	widths := []Field{
		{Name: "home", Width: homeBits},
		{Name: "user", Width: userBits},
		{Name: "tag (gender)", Width: tagBits},
	}
	at := 0
	fields := make([]Field, 0, len(widths))
	for _, f := range widths {
		f.Offset = at
		at += f.Width
		fields = append(fields, f)
	}
	return fields, at
}

// gender reports the gender a tag carries. RFC 109 names exactly one.
func gender(tag int) (string, bool) {
	if tag == sendTag {
		return "send", true
	}
	return "undefined", false
}

// parseHex reads an identifier written as hex octets, spaces allowed so the
// RFC's own X'0A 0000 01' spelling can be used, and requires exactly the
// number of hex digits the computed field widths call for.
func parseHex(s string, total int) (uint32, error) {
	clean := strings.ReplaceAll(s, " ", "")
	digits := total / 4
	for _, r := range clean {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return 0, fmt.Errorf("%q is not hexadecimal", s)
		}
	}
	if len(clean) != digits {
		return 0, fmt.Errorf("%q is %d hex digits; a socket identifier is exactly four octets (%d hex digits)", s, len(clean), digits)
	}
	v, err := strconv.ParseUint(clean, 16, total)
	if err != nil {
		return 0, fmt.Errorf("%q is not a %d bit value: %w", s, total, err)
	}
	return uint32(v), nil
}

// split pulls each field out of a packed identifier using the walked offsets.
func split(v uint32, fields []Field, total int) []int {
	out := make([]int, len(fields))
	for i, f := range fields {
		shift := uint(total - f.Offset - f.Width)
		mask := uint32(1)<<uint(f.Width) - 1
		out[i] = int((v >> shift) & mask)
	}
	return out
}

// pack puts field values back together, the inverse of split.
func pack(values []int, fields []Field, total int) uint32 {
	var v uint32
	for i, f := range fields {
		v |= uint32(values[i]) << uint(total-f.Offset-f.Width)
	}
	return v
}

func plan(s Scenario) (Report, error) {
	fields, total := layout()
	r := Report{
		Layout:        fields,
		ComputedBits:  total,
		MatchesStated: total == statedSocketBits,
		Sockets:       []SocketReport{},
		Steps:         []Step{},
		StillWaiting:  []string{},
	}
	r.LoggerICPSocket = fmt.Sprintf("%0*X", total/4, uint32(loggerICP))
	if len(s.Sockets) == 0 && len(s.Queue) == 0 {
		return Report{}, fmt.Errorf("provide at least one socket identifier or one queue event")
	}
	if len(s.Sockets) > maxItems {
		return Report{}, fmt.Errorf("provide at most %d socket identifiers, got %d", maxItems, len(s.Sockets))
	}
	if len(s.Queue) > maxItems {
		return Report{}, fmt.Errorf("provide at most %d queue events, got %d", maxItems, len(s.Queue))
	}
	for i, in := range s.Sockets {
		out, err := decode(in, i, fields, total)
		if err != nil {
			return Report{}, err
		}
		r.Sockets = append(r.Sockets, out)
	}
	if err := walk(&r, s.Queue, total); err != nil {
		return Report{}, err
	}
	return r, nil
}

func decode(in Socket, i int, fields []Field, total int) (SocketReport, error) {
	if strings.TrimSpace(in.Name) == "" || len(in.Name) > maxNameBytes {
		return SocketReport{}, fmt.Errorf("socket %d needs a name of 1..%d bytes", i+1, maxNameBytes)
	}
	explicit := in.Home != nil && in.User != nil && in.Tag != nil
	partial := in.Home != nil || in.User != nil || in.Tag != nil
	if in.Hex == "" && !explicit {
		return SocketReport{}, fmt.Errorf("socket %q: give either hex, or all three of home, user and tag", in.Name)
	}
	if in.Hex != "" && partial {
		return SocketReport{}, fmt.Errorf("socket %q: give hex or the three fields, not both", in.Name)
	}
	var packed uint32
	if explicit {
		limits := []int{1<<homeBits - 1, 1<<userBits - 1, 1<<tagBits - 1}
		values := []int{*in.Home, *in.User, *in.Tag}
		for j, f := range fields {
			if values[j] < 0 || values[j] > limits[j] {
				return SocketReport{}, fmt.Errorf("socket %q: %s is %d, outside 0..%d for a %d bit field", in.Name, f.Name, values[j], limits[j], f.Width)
			}
		}
		packed = pack(values, fields, total)
	} else {
		v, err := parseHex(in.Hex, total)
		if err != nil {
			return SocketReport{}, fmt.Errorf("socket %q: %w", in.Name, err)
		}
		packed = v
	}
	values := split(packed, fields, total)
	out := SocketReport{
		Name:        in.Name,
		SocketID:    fmt.Sprintf("%0*X", total/4, packed),
		Home:        values[0],
		User:        values[1],
		Tag:         values[2],
		Fields:      fields,
		TotalBits:   total,
		IsLoggerICP: packed == loggerICP,
		ClaimedHost: in.ClaimedHost,
		Findings:    []string{},
	}
	out.Gender, out.GenderDefined = gender(out.Tag)
	if !out.GenderDefined {
		out.Findings = append(out.Findings, fmt.Sprintf("tag X'%02X' is not a gender RFC 109 defines; the note gives only X'%02X' (send), so the gender is reported undefined rather than guessed", out.Tag, sendTag))
	}
	if in.ClaimedHost != nil {
		if *in.ClaimedHost < 0 || *in.ClaimedHost > 1<<homeBits-1 {
			return SocketReport{}, fmt.Errorf("socket %q: claimed host is %d, outside 0..%d for an %d bit home", in.Name, *in.ClaimedHost, 1<<homeBits-1, homeBits)
		}
		matches := out.Home == *in.ClaimedHost
		out.HomeMatches = &matches
		if !matches {
			out.Findings = append(out.Findings, fmt.Sprintf("home X'%02X' does not match the host X'%02X' this socket is claimed for", out.Home, *in.ClaimedHost))
		}
	}
	if len(out.Findings) == 0 {
		out.Findings = nil
	}
	return out, nil
}

// walk replays the ICP queue. RFC 109: requests for connection on the ICP
// socket are stacked until it becomes free; if the LOGGER will serve another
// user a 32 bit socket ID of a receive socket is sent over the initial
// connection and the ICP socket is then released.
func walk(r *Report, events []Event, total int) error {
	queue := []string{}
	for i, e := range events {
		step := Step{Index: i + 1, Event: e.Name, Who: e.Who, DepthBefore: len(queue)}
		switch e.Name {
		case "request":
			if strings.TrimSpace(e.Who) == "" || len(e.Who) > maxNameBytes {
				return fmt.Errorf("queue step %d: a request needs a who of 1..%d bytes", i+1, maxNameBytes)
			}
			if e.Socket != "" {
				return fmt.Errorf("queue step %d: a request hands out no socket", i+1)
			}
			queue = append(queue, e.Who)
			step.DepthAfter = len(queue)
			if step.DepthBefore == 0 {
				step.Note = fmt.Sprintf("%s requests a connection; nothing is ahead of it", e.Who)
			} else {
				step.Note = fmt.Sprintf("%s is stacked behind %d earlier request(s) until the ICP socket becomes free", e.Who, step.DepthBefore)
			}
		case "service", "refuse":
			if e.Who != "" {
				return fmt.Errorf("queue step %d: %s serves the longest-waiting request, so who is set by arrival order, not by the event", i+1, e.Name)
			}
			if len(queue) == 0 {
				return fmt.Errorf("queue step %d: %s with an empty queue; the LOGGER can only act on a request that is stacked", i+1, e.Name)
			}
			step.Serving, queue = queue[0], queue[1:]
			step.DepthAfter = len(queue)
			step.ICPReleased = true
			if e.Name == "service" {
				if e.Socket == "" {
					return fmt.Errorf("queue step %d: a service must hand back the 32 bit socket ID of a receive socket", i+1)
				}
				v, err := parseHex(e.Socket, total)
				if err != nil {
					return fmt.Errorf("queue step %d: receive socket %w", i+1, err)
				}
				step.HandedOut = fmt.Sprintf("%0*X", total/4, v)
				r.Served++
				step.Note = fmt.Sprintf("the LOGGER will serve %s: receive socket X'%s' is sent over the initial connection and the ICP socket is released", step.Serving, step.HandedOut)
			} else {
				if e.Socket != "" {
					return fmt.Errorf("queue step %d: a refuse hands out no socket", i+1)
				}
				r.Refused++
				step.Note = fmt.Sprintf("the LOGGER will not serve %s: the initial connection is closed without being completed and the ICP socket is released", step.Serving)
			}
		default:
			return fmt.Errorf("queue step %d: event %q is not one of request, service, refuse", i+1, e.Name)
		}
		if step.DepthAfter > r.MaxDepth {
			r.MaxDepth = step.DepthAfter
		}
		if step.DepthBefore > r.MaxDepth {
			r.MaxDepth = step.DepthBefore
		}
		r.Steps = append(r.Steps, step)
	}
	r.StillWaiting = append(r.StillWaiting, queue...)
	return nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 109 &middot; Socket identifier decoder and ICP queue walker</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{color:#8b1a1a}</style>
<h1>RFC 109 &middot; Socket identifier decoder and ICP queue walker</h1>
<p>J. Winett of MIT Lincoln Laboratory wrote this note on 24 March 1971 to say how a network user reaches a CP-67 virtual machine on the Laboratory's IBM 360/67. Once logged in, the user has a 360 virtual machine with a virtual 1052 online console, a virtual card reader, card punch and line printer, and some disk storage devices. Getting there starts with one socket number.</p>
<h2>Three fields in one number</h2>
<p>The LOGGER sits waiting for an RTS control command for socket <code>X'0A 0000 01'</code>. That looks like one opaque number, but the note takes it apart: <strong>home X'0A', user X'0000', tag X'01' (send gender)</strong>. So the identifier is not a number at all, it is three packed fields read most significant first &mdash; which host, which user on it, and which end of which pair of links. The note elsewhere calls a socket ID "32 bit"; this page adds the three widths up instead of taking 32 on trust.</p>
<table><thead><tr><th scope="col">Field</th><th scope="col">Bit offset</th><th scope="col">Bit width</th><th scope="col">In the LOGGER's ICP socket</th></tr></thead><tbody>
<tr><td>home</td><td>0</td><td>8</td><td>X'0A'</td></tr>
<tr><td>user</td><td>8</td><td>16</td><td>X'0000'</td></tr>
<tr><td>tag (gender)</td><td>24</td><td>8</td><td>X'01', send gender</td></tr>
</tbody></table>
<p>Computed total: <strong>{{.ComputedBits}} bits</strong> &mdash; {{if .MatchesStated}}matches the 32 bits RFC 109 states for a socket ID{{else}}<span class="bad">does not match the 32 bits RFC 109 states</span>{{end}}. The LOGGER's ICP socket is <code>X'{{.LoggerICPSocket}}'</code>.</p>
<p>RFC 109 gives a meaning to exactly one tag value, X'01', and calls it the send gender. This page therefore reports the gender of a X'01' tag and reports every other tag as <strong>undefined</strong>. Guessing at the rest would be inventing protocol the note does not contain.</p>
<h2>What the queue does</h2>
<p>There is only one ICP socket and it serves one caller at a time, so <strong>requests for connection on it are stacked until it becomes free</strong>. When the LOGGER is willing to serve another network user it sends the 32 bit socket ID of a receive socket over that initial connection, and the ICP socket is then released for the next caller. When it is not willing, it simply does not complete the initial connection and closes it. That is an admission queue with a single server, written down in 1971.</p>
<h2>Decoded identifiers</h2>
{{range .Sockets}}<article><h3>{{.Name}}</h3>
<p><code>X'{{.SocketID}}'</code> &rarr; home <strong>X'{{printf "%02X" .Home}}'</strong> ({{.Home}}) &middot; user <strong>X'{{printf "%04X" .User}}'</strong> ({{.User}}) &middot; tag <strong>X'{{printf "%02X" .Tag}}'</strong> ({{.Tag}}) &middot; gender {{if .GenderDefined}}<strong>{{.Gender}}</strong>{{else}}<strong class="bad">undefined</strong>{{end}} &middot; total {{.TotalBits}} bits{{if .IsLoggerICP}} &middot; <strong>this is the LOGGER's ICP socket</strong>{{end}}</p>
{{if .ClaimedHostHex}}<p>Claimed for host X'{{.ClaimedHostHex}}' &mdash; {{if .HomeAgrees}}home agrees{{else}}<span class="bad">home disagrees</span>{{end}}.</p>{{end}}
{{if .Findings}}<ul>{{range .Findings}}<li class="bad">{{.}}</li>{{end}}</ul>{{end}}
<table><thead><tr><th scope="col">Field</th><th scope="col">Bit offset</th><th scope="col">Bit width</th></tr></thead><tbody>
{{range .Fields}}<tr><td>{{.Name}}</td><td>{{.Offset}}</td><td>{{.Width}}</td></tr>
{{end}}</tbody></table></article>
{{end}}
<h2>ICP queue walk</h2>
<p>Maximum queue depth: <strong>{{.MaxDepth}}</strong> &middot; served: <strong>{{.Served}}</strong> &middot; refused: <strong>{{.Refused}}</strong> &middot; still waiting at the end: <strong>{{if .StillWaiting}}{{len .StillWaiting}}{{else}}none{{end}}</strong>{{if .StillWaiting}} ({{range $i, $w := .StillWaiting}}{{if $i}}, {{end}}{{$w}}{{end}}){{end}}</p>
<table><thead><tr><th scope="col">Step</th><th scope="col">Event</th><th scope="col">Depth before</th><th scope="col">Depth after</th><th scope="col">Being served</th><th scope="col">Receive socket handed out</th><th scope="col">What happens</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Index}}</td><td>{{.Event}}{{if .Who}} ({{.Who}}){{end}}</td><td>{{.DepthBefore}}</td><td>{{.DepthAfter}}</td><td>{{if .Serving}}{{.Serving}}{{else}}&mdash;{{end}}</td><td>{{if .HandedOut}}<code>X'{{.HandedOut}}'</code>{{else}}&mdash;{{end}}</td><td>{{.Note}}</td></tr>
{{end}}</tbody></table>
<p>This lab decodes identifiers and replays a queue on paper. There is no Network Control Program, no CP-67, and no virtual machine is created; no RTS is sent or received and no login is attempted. The rest of RFC 109's level III command set &mdash; the data type byte, the X'80' prompting and interrupt codes, the INS pairing and the EBCDIC/ASCII conversion tables &mdash; is out of scope here.</p>
<p>This repository's <code>cmd/icp80</code> lab covers RFC 80's ICP socket assignment and <code>cmd/datatype93</code> covers RFC 93's message framing correction. Neither is repeated here: this page is about the <em>structure of one socket identifier</em> and the queue in front of it, not about ICP message framing or socket parity.</p>
<p>Static saved Go output, not a live backend. Run the CLI for your own input. Historical document, not a production protocol recommendation.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc109.txt">Official RFC 109</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
