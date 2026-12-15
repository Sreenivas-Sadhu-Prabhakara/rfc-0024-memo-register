package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 56 describes the logger protocol: how a user's teletype reaches a
// foreign monitor. The receive-logger is user zero at the foreign host and
// always listens to socket zero. The send-logger pulls an unused even/odd
// socket pair (2N and 2N+1) from its free pool and CONNECTs from 2N+1 to
// <foreign host, 0, 0>. The receive-logger accepts that bootstrap link and
// immediately closes it, so other hosts can call socket zero again. It then
// pulls its own pair (2M and 2M+1) and CONNECTs from 2M+1 back to 2N; the
// send-logger accepts and CONNECTs from 2N+1 to 2M, which the receive-logger
// accepts. Both loggers then activate the sender and receiver handlers, and
// when the user escapes back to his monitor the sender closes both links.
//
// This lab turns one such pair of socket numbers into that symbolic link
// lifecycle. It is a naming and ordering exercise, not a network: nothing is
// connected, listened to or closed.

// Case names one send-logger / receive-logger socket pairing to trace.
// SendSocket is 2N, the socket the send-logger listens on; ReceiveSocket is
// 2M, the socket the receive-logger listens on. Both are the even half of the
// pair, so the odd initiating sockets are 2N+1 and 2M+1.
type Case struct {
	Name          string `json:"name"`
	SendSocket    uint32 `json:"send_socket"`
	ReceiveSocket uint32 `json:"receive_socket"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Step struct {
	Number int    `json:"number"`
	Action string `json:"action"`
}

type Result struct {
	Name          string `json:"name"`
	SendSocket    uint32 `json:"send_socket"`
	ReceiveSocket uint32 `json:"receive_socket"`
	Steps         []Step `json:"steps"`
	// Error holds a rejected pairing's reason. A rejected case does not fail
	// the whole run, so the report can show why a pairing is not legal.
	Error string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// trace is the original lab logic, unchanged: it renders the six-stage link
// lifecycle for an even send socket 2N and an even receive socket 2M. The
// explicit ^uint32(0) guards are unreachable because 4294967295 is odd; they
// are kept so the accepted/rejected boundary is exactly what it always was.
func trace(n, m uint32) ([]string, error) {
	if n == 0 || m == 0 || n%2 != 0 || m%2 != 0 || n == ^uint32(0) || m == ^uint32(0) {
		return nil, fmt.Errorf("send socket 2N=%d and receive socket 2M=%d must both be even and greater than zero; socket zero is the receive-logger's own well-known socket", n, m)
	}
	return []string{fmt.Sprintf("bootstrap %d -> remote:0", n+1), "accept then close bootstrap", fmt.Sprintf("callback %d -> local:%d", m+1, n), fmt.Sprintf("forward %d -> remote:%d", n+1, m), "activate handlers", "close both data links"}, nil
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d needs a name of 1 to 100 bytes with no leading or trailing space", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("duplicate case name %q", c.Name)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, SendSocket: c.SendSocket, ReceiveSocket: c.ReceiveSocket, Steps: []Step{}}
		steps, err := trace(c.SendSocket, c.ReceiveSocket)
		if err != nil {
			row.Error = err.Error()
		}
		for j, step := range steps {
			row.Steps = append(row.Steps, Step{Number: j + 1, Action: step})
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 56 &middot; Logger link lifecycle</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 56 &middot; Logger link lifecycle</h1>
<p>RFC 56 explains how a user's teletype reaches a foreign monitor. Four programs do the work in two pairs: a send-logger and a receive-logger set up the connection, then a sender and a receiver carry the traffic. The receive-logger is user zero at the foreign host and always listens to <code>socket 0</code>.</p>
<p>To open a session the send-logger takes an unused even/odd socket pair <code>2N</code> and <code>2N+1</code> from its free pool and connects from <code>2N+1</code> to socket zero at the foreign host. The receive-logger accepts that bootstrap link and closes it straight away, so other hosts can call socket zero again; refusing it is how a full host says no. It then takes its own pair <code>2M</code> and <code>2M+1</code> and connects from <code>2M+1</code> back to <code>2N</code>. The send-logger accepts, and connects from <code>2N+1</code> to <code>2M</code>, which the receive-logger accepts. Two simplex links now make one full duplex connection, the loggers hand over to the sender and receiver handlers, and when the user escapes back to his own monitor the sender closes both links.</p>
<p>This lab takes a pair of socket numbers and prints that lifecycle with the numbers filled in, so the sockets named at each stage can be checked against the note's own twelve-step outline. Only the even half of each pair is supplied; the odd initiating sockets follow from it. A pairing where either socket is odd, or is socket zero, is rejected rather than traced. Nothing here connects, listens or closes: it is a naming and ordering exercise.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Send-logger listens on socket {{.SendSocket}} &middot; receive-logger listens on socket {{.ReceiveSocket}}</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{end}}
{{if .Steps}}<table>
<thead><tr><th scope="col">Stage</th><th scope="col">Link action</th></tr></thead>
<tbody>
{{range .Steps}}<tr><td>{{.Number}}</td><td>{{.Action}}</td></tr>
{{end}}</tbody>
</table>{{end}}
</article>
{{end}}
<p>Static saved Go output; there is no live backend. Run the command line tool for other socket pairs.</p>
<p><a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
