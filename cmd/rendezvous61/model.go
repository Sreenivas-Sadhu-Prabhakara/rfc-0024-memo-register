package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 61 is Walden's July 1970 draft on interprocess communication in a
// resource sharing computer network. A process communicates only through
// ports, "a particular data path to or from a process", each with an
// associated unique number. Two processes talk by naming the same two port
// numbers from opposite ends:
//
//	"Process A executes a RECEIVE at port N from port M. Process B executes a
//	SEND to port N from port M. The monitor matches up the port numbers and
//	transfers the message from process B to process A."
//
// Nothing happens until both halves are present: "When a SEND is executed,
// nothing happens until a matching RECEIVE is executed." In the distributed
// form of the design the match is made in a rendezvous table at a rendezvous
// site, and "a matching SEND/RECEIVE pair is cleared from the table as soon as
// the match takes place".
//
// This lab models that single matching decision. For each named case it takes
// the port pair the SEND names, the port pair the RECEIVE names, and a
// payload, and reports whether the monitor would find a rendezvous and hand
// the message across.

// Pair is the two port numbers one operation names. Send is the port the
// message travels from (M above) and Receive is the port awaiting it (N).
// A port with no number is the absence of a port, not a port named "".
type Pair struct {
	Send    string `json:"send_port"`
	Receive string `json:"receive_port"`
}

// match is the preserved rendezvous predicate: both port numbers must be
// present and the two operations must name the same pair.
func match(s, r Pair) bool { return s.Send != "" && s.Receive != "" && s == r }

// transfer hands the payload across only on a rendezvous, and copies it, so
// the receiving process never shares storage with the sending one.
func transfer(s, r Pair, payload []byte) ([]byte, error) {
	if !match(s, r) {
		return nil, fmt.Errorf("no rendezvous")
	}
	return append([]byte{}, payload...), nil
}

// Case is one SEND and one RECEIVE offered to the monitor at the same moment.
type Case struct {
	Name string `json:"name"`
	// Sender is the pair named by the process executing SEND.
	Sender Pair `json:"sender"`
	// Receiver is the pair named by the process executing RECEIVE.
	Receiver Pair   `json:"receiver"`
	Payload  string `json:"payload"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name     string `json:"name"`
	Sender   Pair   `json:"sender"`
	Receiver Pair   `json:"receiver"`
	Payload  string `json:"payload"`
	Bytes    int    `json:"payload_bytes"`
	Matched  bool   `json:"matched"`
	// Delivered is what the receiving process gets, absent when no
	// rendezvous was found.
	Delivered *string `json:"delivered,omitempty"`
	Reason    string  `json:"reason"`
	Error     string  `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// ports are opaque identifiers here rather than RFC 61's unique numbers, so
// they are bounded and must be a single token.
func checkPorts(c Case) error {
	for _, p := range []struct{ label, port string }{
		{"SEND to-port", c.Sender.Receive},
		{"SEND from-port", c.Sender.Send},
		{"RECEIVE at-port", c.Receiver.Receive},
		{"RECEIVE from-port", c.Receiver.Send},
	} {
		if len(p.port) > 64 {
			return fmt.Errorf("the %s is longer than 64 characters", p.label)
		}
		if strings.ContainsAny(p.port, " \t\r\n") {
			return fmt.Errorf("the %s %q contains whitespace, so it is not one port identifier", p.label, p.port)
		}
	}
	if len(c.Payload) > 4096 {
		return fmt.Errorf("the payload is %d bytes, over the 4096 byte limit", len(c.Payload))
	}
	return nil
}

// reason names the test that decided the case, in RFC 61's own terms.
func reason(s, r Pair) string {
	if s.Send == "" || s.Receive == "" {
		return "the SEND does not name both port numbers, so there is nothing for the monitor to match"
	}
	if s.Receive != r.Receive && s.Send != r.Send {
		return fmt.Sprintf("the SEND is to port %q from port %q while the RECEIVE is at port %q from port %q: neither number agrees, so the entries stay unmatched", s.Receive, s.Send, r.Receive, r.Send)
	}
	if s.Receive != r.Receive {
		return fmt.Sprintf("the SEND is to port %q but the RECEIVE is pending at port %q, so the entries stay unmatched in the rendezvous table", s.Receive, r.Receive)
	}
	if s.Send != r.Send {
		return fmt.Sprintf("both name port %q, but the SEND is from port %q while the RECEIVE will only accept from port %q, so no match is made", s.Receive, s.Send, r.Send)
	}
	return fmt.Sprintf("both operations name port %q from port %q, so the monitor matches them up and transfers the message", s.Receive, s.Send)
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed, overlong or duplicate name", i+1)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Sender: c.Sender, Receiver: c.Receiver, Payload: c.Payload, Bytes: len(c.Payload)}
		// A case the field validation refuses is reported in place rather than
		// failing the run, so the committed sample can show a rejection.
		if err := checkPorts(c); err != nil {
			row.Error = err.Error()
			row.Reason = "rejected before the rendezvous was evaluated"
			r.Results = append(r.Results, row)
			continue
		}
		row.Reason = reason(c.Sender, c.Receiver)
		if out, err := transfer(c.Sender, c.Receiver, []byte(c.Payload)); err == nil {
			row.Matched = true
			delivered := string(out)
			row.Delivered = &delivered
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

func (r Result) PortText(p string) string {
	if p == "" {
		return "(none)"
	}
	return p
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 61 &middot; SEND/RECEIVE port rendezvous</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.note{background:#fff3cd;border:1px solid #e0c86a;padding:.8rem 1rem}</style>
<h1>RFC 61 &middot; SEND/RECEIVE port rendezvous</h1>
<p class="note"><strong>RFC 61 was obsoleted by <a href="https://www.rfc-editor.org/rfc/rfc62.txt">RFC 62</a>.</strong> Walden circulated it in July 1970 as a draft of a study he was still working on, and replaced it the following month. It is a superseded historical proposal, not a protocol in use.</p>
<p>RFC 61 argues that resource sharing between autonomous computers is really a problem of interprocess communication, and that a process should reach the outside world only through <em>ports</em>: a port is "a particular data path to or from a process", identified by a unique number. Two processes talk by naming the same two port numbers from opposite ends. Process A executes a <code>RECEIVE</code> at port N from port M; process B executes a <code>SEND</code> to port N from port M; the monitor matches up the port numbers and transfers the message from B to A. Until both halves are present nothing moves &mdash; "when a SEND is executed, nothing happens until a matching RECEIVE is executed" &mdash; which is how the design gets its flow control for free. In the distributed version the unmatched halves wait in a <em>rendezvous table</em> at a rendezvous site, and a matching pair is cleared from the table as soon as the match is made.</p>
<p>This lab computes that one matching decision. Each case below offers the monitor a <code>SEND</code> and a <code>RECEIVE</code> at the same moment, with the port pair each one names and a payload. The payload is handed across only when both port numbers are present and the two operations agree on both of them; otherwise the two entries simply sit in the table unmatched. A delivered payload is a copy, so the receiving process never shares storage with the sender.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<table><thead><tr><th scope="col">Operation</th><th scope="col">To / at port</th><th scope="col">From port</th></tr></thead><tbody>
<tr><td><code>SEND</code></td><td>{{.PortText .Sender.Receive}}</td><td>{{.PortText .Sender.Send}}</td></tr>
<tr><td><code>RECEIVE</code></td><td>{{.PortText .Receiver.Receive}}</td><td>{{.PortText .Receiver.Send}}</td></tr>
</tbody></table>
<p>Payload offered: {{if .Payload}}<code>{{.Payload}}</code>{{else}}(empty){{end}} &middot; {{.Bytes}} byte(s)</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{else}}<p><strong>{{if .Matched}}Rendezvous: the message is transferred{{else}}No rendezvous: the message is not transferred{{end}}</strong> &mdash; {{.Reason}}</p>
{{if .Delivered}}<p>Delivered to the receiving process: <code>{{.Delivered}}</code></p>{{end}}{{end}}
</article>
{{end}}
<p>Note that two operations naming an identical pair still fail to match when a port number is missing: an absent port is not a port whose number happens to be blank, and RFC 61's monitor has nothing to look up for it.</p>
<p>This is the matching predicate and the copy, nothing more. There is no rendezvous table held across cases, no <code>RECEIVE ANY</code> or <code>SEND FROM ANY</code>, no timeout for an unmatched half, no table-overflow notification, no restart locations, no site parameter or remote rendezvous site, no <code>UNIQUE</code> number allocation and no protection or capability mechanism. Ports here are opaque bounded identifiers rather than the unique numbers the note assumes. An educational reading of a superseded 1970 design note, not standards compliance or a production protocol recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc61.txt">Official RFC 61</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
