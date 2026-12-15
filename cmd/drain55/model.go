package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 55 describes a prototypical NCP as prose, tables and a ten-state socket
// diagram. This lab models one gate of that diagram: what happens on the send
// side when the local user executes a CLOSE system call.
//
// Section VI.3, Terminating by the Sender: the NCP "must accept it
// immediately, but may not send out a CLS command until all the data in the
// local buffers has been passed to the foreign host. It is thus necessary to
// test for both 'buffer-empty' and 'RFNM-received' before sending the CLS
// command."
//
// State (8) DATA-WAIT is entered when "our data buffer is not empty or if a
// RFNM for the last data message is outstanding". When both conditions are
// already satisfied the CLS goes out at once and the socket enters state (7)
// CLS-WAIT, waiting only for the acknowledging CLS.
const (
	stateDataWait = "DATA-WAIT"
	stateCLSWait  = "CLS-WAIT"
)

// Case is one send-side socket at the moment its local user calls CLOSE.
type Case struct {
	Name string `json:"name"`
	// Queued is the number of messages still in the local send buffer, not
	// yet passed to the foreign host.
	Queued int `json:"queued"`
	// Outstanding reports that the RFNM for the last data message has not
	// come back yet.
	Outstanding bool `json:"outstanding"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// closeState is the preserved gate: the state a send-side socket enters when
// the local user executes CLOSE.
func closeState(queued int, outstanding bool) (string, error) {
	if queued < 0 {
		return "", fmt.Errorf("negative queue")
	}
	if queued > 0 || outstanding {
		return stateDataWait, nil
	}
	return stateCLSWait, nil
}

type Result struct {
	Name        string `json:"name"`
	Queued      int    `json:"queued"`
	Outstanding bool   `json:"outstanding"`
	State       string `json:"state,omitempty"`
	// CLSMayIssue is true when the CLS command can go out immediately.
	CLSMayIssue bool   `json:"cls_may_issue"`
	Reason      string `json:"reason"`
	Error       string `json:"error,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

// reason names the RFC 55 tests that decided the state, in the document's own
// terms: buffer-empty and RFNM-received.
func reason(queued int, outstanding bool) string {
	var held []string
	if queued > 0 {
		held = append(held, fmt.Sprintf("buffer-empty fails: %d message(s) still in the local send buffer", queued))
	}
	if outstanding {
		held = append(held, "RFNM-received fails: the RFNM for the last data message is outstanding")
	}
	if len(held) == 0 {
		return "buffer-empty and RFNM-received both hold, so the CLS is sent at once"
	}
	return strings.Join(held, "; ") + ", so the CLS is withheld"
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if strings.TrimSpace(c.Name) != c.Name || c.Name == "" || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Queued: c.Queued, Outstanding: c.Outstanding}
		state, err := closeState(c.Queued, c.Outstanding)
		if err != nil {
			row.Error = fmt.Sprintf("a socket cannot hold %d queued messages: %v", c.Queued, err)
			row.Reason = "rejected before the gate was evaluated"
		} else {
			row.State = state
			row.CLSMayIssue = state == stateCLSWait
			row.Reason = reason(c.Queued, c.Outstanding)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 55 &middot; Sender close gate: DATA-WAIT or CLS-WAIT</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 55 &middot; Sender close gate: DATA-WAIT or CLS-WAIT</h1>
<p>RFC 55, written in June 1970 after its authors abandoned an Algol-like NCP as unreadable, describes a prototypical NCP in prose, tables and a ten-state socket diagram. It is offered as an example of what an NCP could look like, not as a required design.</p>
<p>This lab computes one gate of that diagram. When the local user on the send side executes a <code>CLOSE</code> system call, the NCP accepts it immediately but may not send the <code>CLS</code> command yet: RFC 55 requires it to test for both <code>buffer-empty</code> and <code>RFNM-received</code> first. If the local data buffer is not empty, or the RFNM for the last data message is still outstanding, the socket enters state (8) <strong>DATA-WAIT</strong> and holds the CLS back. If both tests already hold, the CLS goes out at once and the socket enters state (7) <strong>CLS-WAIT</strong>, waiting only for the acknowledging CLS. Each row below is one socket at the moment of its CLOSE.</p>
<table><thead><tr><th scope="col">Case</th><th scope="col">Queued messages</th><th scope="col">RFNM outstanding</th><th scope="col">State</th><th scope="col">CLS may issue</th><th scope="col">Why</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{.Queued}}</td><td>{{if .Outstanding}}yes{{else}}no{{end}}</td><td>{{if .Error}}&mdash;{{else}}{{.State}}{{end}}</td><td>{{if .Error}}&mdash;{{else if .CLSMayIssue}}yes{{else}}no{{end}}</td><td>{{if .Error}}<strong>Rejected:</strong> {{.Error}}{{else}}{{.Reason}}{{end}}</td></tr>
{{end}}</tbody></table>
<p>The DATA-WAIT rows above are reached by different failing tests, which is the point of the gate: an empty buffer is not on its own enough to close, because the network has not yet confirmed the last message it was given.</p>
<p>This models the gate only, not the ten-state machine. It does not transmit CLS, await the acknowledging CLS, model receiver-side closure (where the CLS is sent immediately and later data discarded), or implement RFNM or the RFNM-WAIT state a CLS arriving during DATA-WAIT would lead to. An educational model of a historical document, not standards compliance or a production protocol recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc55.txt">Official RFC 55</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
