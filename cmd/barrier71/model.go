package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 71, Tjaart Schipper of UCLA-CCN, 25 September 1970, gives the recovery
// protocol the CCN-Host at UCLA will use when a message read from the IMP
// cannot have its length determined because of an input error:
//
//	"If an input error is detected and the NCP can find the intended link
//	number, it will send a GVB with frac = O to the sending Host and
//	disregard further incoming messages on that link. When the RET has been
//	received, a new ALL will be sent."
//
//	"If the sending Host is not waiting for a RFNM when the GVB arrives, it
//	will send the RET immediately. If it is waiting for a RFNM corresponding
//	to the message with the error or a RFNM corresponding to a following
//	message, it will send the RET after the RFNM has been received."
//
//	"In this way, the receiving Host will know that the link is clear before
//	it issues a new ALL."
//
// This lab models that barrier as a state gate on one link: four events, and
// the order in which RFC 71 permits them.
const (
	eventError    = "error"
	eventRFNM     = "rfnm"
	eventRET      = "ret"
	eventAllocate = "allocate"
)

// Recovery is the link's recovery state. Draining means the input error has
// been detected, a GVB with frac = 0 has gone out and further incoming
// messages on the link are being disregarded. Outstanding means the sending
// host is still waiting for a RFNM, so it may not send the RET yet. Returned
// means the RET has come back, which is what tells the receiving host the
// link is clear.
type Recovery struct {
	Draining    bool `json:"draining"`
	Outstanding bool `json:"outstanding"`
	Returned    bool `json:"returned"`
}

// Apply is the preserved gate: it admits an event only where RFC 71 allows it,
// and leaves the state untouched when it does not.
func (s *Recovery) Apply(e string) error {
	switch e {
	case eventError:
		if s.Draining {
			return fmt.Errorf("already draining")
		}
		s.Draining = true
		s.Returned = false
	case eventRFNM:
		if !s.Outstanding {
			return fmt.Errorf("no outstanding message")
		}
		s.Outstanding = false
	case eventRET:
		if !s.Draining || s.Outstanding {
			return fmt.Errorf("not clear")
		}
		s.Returned = true
	case eventAllocate:
		if !s.Draining || !s.Returned {
			return fmt.Errorf("barrier incomplete")
		}
		s.Draining = false
		s.Returned = false
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}

// meanings restates each event in the document's own terms for the report.
var meanings = map[string]string{
	eventError:    "an input error is detected: a GVB with frac = 0 goes to the sending host and further incoming messages on the link are disregarded",
	eventRFNM:     "the RFNM the sending host was waiting for comes back, so it may now send the RET",
	eventRET:      "the RET arrives, telling the receiving host the link is clear",
	eventAllocate: "a new ALL is sent and the link resumes normal allocation",
}

// Case is one link driven through an ordered sequence of events. Outstanding
// reports whether the sending host was already waiting for a RFNM when the
// input error was detected.
type Case struct {
	Name        string   `json:"name"`
	Outstanding bool     `json:"outstanding"`
	Events      []string `json:"events"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// maxEvents bounds one case's sequence; the 64 KiB input cap already bounds
// the whole document.
const maxEvents = 50

// Step is one event offered to the gate, with the state it left behind.
type Step struct {
	Index int    `json:"index"`
	Event string `json:"event"`
	Recovery
	Error string `json:"error,omitempty"`
}

// Meaning restates the step in the document's own terms for the HTML report.
// It is static per event name, so it is rendered rather than stored.
func (s Step) Meaning() string {
	if s.Error != "" {
		return "the gate refuses this event here: " + s.Error
	}
	return meanings[s.Event]
}

type Result struct {
	Name        string    `json:"name"`
	Outstanding bool      `json:"initial_outstanding"`
	Steps       []Step    `json:"steps,omitempty"`
	Final       *Recovery `json:"final,omitempty"`
	Reallocated bool      `json:"reallocated"`
	Rejected    int       `json:"rejected_events"`
	Error       string    `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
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
		r.Results = append(r.Results, replay(c))
	}
	return r, nil
}

// replay drives one case through the gate. A case whose event list is empty or
// far too long is rejected on its own row rather than failing the whole run, so
// the committed sample can show a rejection on the hosted page.
func replay(c Case) Result {
	row := Result{Name: c.Name, Outstanding: c.Outstanding}
	switch {
	case len(c.Events) == 0:
		row.Error = "no events: a recovery sequence needs at least one event"
		return row
	case len(c.Events) > maxEvents:
		row.Error = fmt.Sprintf("a sequence of %d events exceeds the %d event limit", len(c.Events), maxEvents)
		return row
	}
	state := Recovery{Outstanding: c.Outstanding}
	row.Steps = []Step{}
	for i, e := range c.Events {
		step := Step{Index: i + 1, Event: e}
		if err := state.Apply(e); err != nil {
			step.Error = err.Error()
			row.Rejected++
		} else if e == eventAllocate {
			row.Reallocated = true
		}
		step.Recovery = state
		row.Steps = append(row.Steps, step)
	}
	final := state
	row.Final = &final
	return row
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 71 &middot; Reallocation barrier after an input error</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{color:#a01a2d}</style>
<h1>RFC 71 &middot; Reallocation barrier after an input error</h1>
<p>RFC 71, <strong>Reallocation in Case of Input Error</strong>, was written by Tjaart Schipper of UCLA-CCN on 25 September 1970. When a message is read from the IMP and an input error occurs, the receiving NCP may be unable to work out how long the message was, so its flow-control accounting for that link can no longer be trusted. RFC 71 gives the resynchronization the CCN-Host at UCLA would use.</p>
<p>If the NCP can still find the intended link number, it sends a <code>GVB</code> with <code>frac = 0</code> to the sending host, giving back the whole allocation, and disregards further incoming messages on that link. It waits for the <code>RET</code>, the sending host's return of the allocation, and only then sends a new <code>ALL</code>. The sending host returns the <code>RET</code> at once if it is not waiting for a <code>RFNM</code>; if it is waiting for the RFNM of the errored message or of a message following it, it sends the <code>RET</code> only after that RFNM arrives. &ldquo;In this way, the receiving Host will know that the link is clear before it issues a new ALL.&rdquo;</p>
<p>This lab is that barrier as a state gate on one link. Each case starts with a link, says whether the sending host was already waiting for a RFNM, and offers an ordered sequence of four events: <code>error</code>, <code>rfnm</code>, <code>ret</code> and <code>allocate</code>. The gate admits an event only where RFC 71 permits it; an event offered out of order is refused and leaves the state untouched. The barrier releases at the point where <code>allocate</code> is finally admitted: not before the <code>ret</code>, and the <code>ret</code> not before the outstanding <code>rfnm</code>.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
{{if .Error}}<p class="bad"><strong>Rejected:</strong> {{.Error}}</p>{{else}}
<p>Sending host waiting for a RFNM at the start: {{if .Outstanding}}yes{{else}}no{{end}} &middot; Events refused: {{.Rejected}} &middot; New ALL sent: {{if .Reallocated}}yes{{else}}no{{end}} &middot; Final state: draining {{if .Final.Draining}}yes{{else}}no{{end}}, RFNM outstanding {{if .Final.Outstanding}}yes{{else}}no{{end}}, RET returned {{if .Final.Returned}}yes{{else}}no{{end}}</p>
<table><thead><tr><th scope="col">#</th><th scope="col">Event</th><th scope="col">What it means here</th><th scope="col">Draining</th><th scope="col">RFNM outstanding</th><th scope="col">RET returned</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Index}}</td><td><code>{{.Event}}</code>{{if .Error}} <span class="bad">refused</span>{{end}}</td><td>{{if .Error}}<span class="bad">{{.Meaning}}</span>{{else}}{{.Meaning}}{{end}}</td><td>{{if .Draining}}yes{{else}}no{{end}}</td><td>{{if .Outstanding}}yes{{else}}no{{end}}</td><td>{{if .Returned}}yes{{else}}no{{end}}</td></tr>
{{end}}</tbody></table>{{end}}</article>{{end}}
<p>A refused event is the barrier doing its job: an <code>allocate</code> before the <code>ret</code> is the new ALL that RFC 71 forbids, and a <code>ret</code> while a RFNM is still outstanding is the return the sending host is not yet allowed to make.</p>
<p>This models ordering on a single link only, not flow control. It sends no GVB, RET or ALL, carries no allocation counts or <code>frac</code> values, models no IMP, no message lengths and no concurrent links, and nothing here detects an input error: the error is an event supplied by the input. The four event names and the per-case event sequence are this lab's own framing, not the document's. An educational model of a historical document, not standards compliance or a production protocol recommendation.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc71.txt">Official RFC 71</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
