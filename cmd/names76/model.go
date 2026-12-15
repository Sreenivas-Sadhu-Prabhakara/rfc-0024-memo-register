package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
)

// RFC 76, Connection-By-Name: User-Oriented Protocol, was written at the
// University of Illinois Center for Advanced Computation on 28 October 1970.
// Its users were about to reach the network through a port node with no local
// computing power of its own, and the authors found that what confused those
// users most was having to deal with protocol "at the 'nitty-gritty' level of
// sockets, links, etc." They proposed two control-link messages so a user
// could connect by name instead:
//
//	<RFSNL> <my socket #> <0> <label>          request for socket number
//	<AORP>  <desired socket #> <your socket #> it exists and is available
//	<AORN>  <desired socket #> <your socket #> it exists, not available now
//	<AORN>  <0> <your socket #>                no such user, device or process
//
// Only the responding host knows its own socket-number space, so the label is
// resolved there, not from a "telephone book" the user keeps. A <label> is a
// device name such as LP, CR, DSK or TTY, or a <usercode>/<filename> pair such
// as GROSSMAN/ALPHA.
//
// This lab is the responding host's lookup and nothing else: given a directory
// of labels a host has published, it resolves one requested label to the
// socket number that would come back in the AORP.

// Case is one named RFSNL presented to the directory. Label is the <label>
// requested; Directory maps the labels this host has published to the socket
// numbers it would answer with.
type Case struct {
	Name      string            `json:"name"`
	Label     string            `json:"label"`
	Directory map[string]string `json:"directory"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// resolve is the preserved exercise: an exact lookup of one symbolic name in
// an in-memory directory. A blank name and a name the directory does not
// publish are both refused; so is a published label with no socket number
// behind it. Matching is exact, byte for byte: no trimming and no case
// folding.
func resolve(name string, entries map[string]string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("missing name")
	}
	v, ok := entries[name]
	if !ok || v == "" {
		return "", fmt.Errorf("unresolved name")
	}
	return v, nil
}

// maxEntries bounds one case's directory so a scenario cannot ask for an
// unbounded echo; the 64 KiB input cap already bounds the whole document.
const maxEntries = 50

// Entry is one published label and the socket number behind it.
type Entry struct {
	Label  string `json:"label"`
	Socket string `json:"socket"`
}

type Result struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// Directory is sorted by label; JSON input carries no order of its own.
	Directory []Entry `json:"directory"`
	// Socket is absent when the label was not resolved.
	Socket string `json:"socket,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// entries flattens a case's directory into a stable order.
func entries(d map[string]string) []Entry {
	out := make([]Entry, 0, len(d))
	for label, socket := range d {
		out = append(out, Entry{Label: label, Socket: socket})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

func (r Result) DirectoryText() string {
	if len(r.Directory) == 0 {
		return "(empty)"
	}
	parts := make([]string, len(r.Directory))
	for i, e := range r.Directory {
		socket := e.Socket
		if socket == "" {
			socket = "(none)"
		}
		parts[i] = e.Label + " → " + socket
	}
	return strings.Join(parts, ", ")
}

func (r Result) LabelText() string {
	if r.Label == "" {
		return "(blank)"
	}
	return r.Label
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Label: c.Label, Directory: entries(c.Directory)}
		// A request the directory refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		if len(c.Directory) > maxEntries {
			row.Error = fmt.Sprintf("the directory was not searched: %d entries exceed the %d entry limit", len(c.Directory), maxEntries)
		} else if socket, err := resolve(c.Label, c.Directory); err != nil {
			row.Error = fmt.Sprintf("no socket number was returned: %v", err)
		} else {
			row.Socket = socket
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 76 &middot; Connection by name: resolving a label to a socket number</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 76 &middot; Connection by name</h1>
<p>RFC 76, <em>Connection-By-Name: User-Oriented Protocol</em>, was written by J. Bouknight, J. Madden and G. Grossman at the University of Illinois Center for Advanced Computation on 28 October 1970. The Center was about to join the ARPA network as a port node: a site with no computing power of its own, borrowing all of it from other hosts. Its users were not data communications people, and what the authors found confused them most was having to deal with protocol at what they called the &ldquo;nitty-gritty&rdquo; level of sockets and links. In their own systems those users already referred to a disk, a line printer or a file by name and let the software work out the rest.</p>
<p>So they proposed two additions to the host-to-host protocol. A host that wants a connection sends a request for socket number for this label on the control link, <code>&lt;RFSNL&gt; &lt;my socket #&gt; &lt;0&gt; &lt;label&gt;</code>, and the destination host answers with one of three things: <code>&lt;AORP&gt;</code> with the requested socket number, meaning the user, device or process exists and is available; <code>&lt;AORN&gt;</code> with the socket number, meaning it exists but is not currently available for connection; or <code>&lt;AORN&gt;</code> with zero, meaning no such user, device or process exists. The point of putting the lookup at the far end is that only the responding host knows its own socket-number space at any given instant, which is why the note rejects the &ldquo;telephone book&rdquo; approach of each user keeping a list of numbers. A <code>&lt;label&gt;</code> is either a device name or a <code>&lt;usercode&gt;/&lt;filename&gt;</code> pair, and the note suggests a standard set of device names: <code>LP</code>, <code>CR</code>, <code>CP</code>, <code>PTR</code>, <code>PTP</code>, <code>MT</code>, <code>DSK</code>, <code>TTY</code>.</p>
<p>This lab is the responding host's half of that exchange, and only that. Each row below is one named case from the committed sample input: a directory of the labels a host has published, each with the socket number it would answer with, and one label requested of it. An exact match returns that socket number. A blank label, a label the directory does not publish, or a published label with no socket number behind it returns nothing and is shown as a rejection.</p>
<table><thead><tr><th scope="col">Case</th><th scope="col">Label requested</th><th scope="col">Directory published by the host</th><th scope="col">Socket number returned</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}{{if .Error}}<br><strong>Rejected:</strong> {{.Error}}{{end}}</td><td><code>{{.LabelText}}</code></td><td><code>{{.DirectoryText}}</code></td><td>{{if .Socket}}<code>{{.Socket}}</code>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
<p>Matching is exact, byte for byte: nothing is trimmed and nothing is case folded, so <code>lp</code> does not find <code>LP</code>. RFC 76's own character set for a label is upper-case letters, digits, the full stop and the comma, which makes case folding tempting, but folding would be a modern addition and this lab does not make it. The directory values stand in for the socket numbers a responding host would return; the lab never dials one.</p>
<p>The lab answers one request against one directory and stops there. It does not encode or transmit RFSNL, AORP or AORN messages, does not carry the requesting host's own socket number, does not distinguish &ldquo;exists but unavailable&rdquo; from &ldquo;does not exist&rdquo; as the two AORN forms do, and has no notion of availability changing over time or of the <code>QUEUE</code> retries the note's control language offers. It does not parse the <code>&lt;label&gt;</code> grammar, implement any of the PDP-11 terminal control language in the appendix, or resemble DNS. This is an educational reading of a 1970 proposal that was never adopted as written, not a name-resolution protocol.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc76.txt">Official RFC 76</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
