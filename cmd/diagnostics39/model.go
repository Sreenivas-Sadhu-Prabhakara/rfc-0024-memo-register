package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Snapshot struct {
	Connected     bool    `json:"connected"`
	Blocked       bool    `json:"blocked"`
	ProgramExists *bool   `json:"program_exists,omitempty"`
	TableUsed     *uint32 `json:"table_used,omitempty"`
	TableCapacity *uint32 `json:"table_capacity,omitempty"`
}
type Case struct {
	Name      string   `json:"name"`
	Operation string   `json:"operation"`
	Snapshot  Snapshot `json:"snapshot"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Result struct {
	Case
	Outcome            string `json:"outcome"`
	Class              string `json:"class"`
	Code               string `json:"code"`
	Reason             string `json:"reason"`
	HistoricalFollowUp string `json:"historical_follow_up,omitempty"`
}
type Count struct {
	Class string `json:"class"`
	Cases int    `json:"cases"`
}
type Report struct {
	Results []Result `json:"results"`
	Counts  []Count  `json:"counts"`
}

func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}, Counts: []Count{{Class: "none"}, {Class: "content"}, {Class: "status"}, {Class: "resource"}}}
	if len(s.Cases) == 0 || len(s.Cases) > 100 {
		return r, fmt.Errorf("expected 1–100 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || c.Name != strings.TrimSpace(c.Name) || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("case names must be unique trimmed 1–100 byte labels")
		}
		names[c.Name] = true
		v := c.Snapshot
		if v.Blocked && !v.Connected {
			return Report{}, fmt.Errorf("%s: blocked snapshot requires connected=true", c.Name)
		}
		row := Result{Case: c, Outcome: "allow", Class: "none", Code: "OK", Reason: "supplied preconditions pass"}
		reject := func(class, code, reason string) {
			row.Outcome = "reject"
			row.Class = class
			row.Code = code
			row.Reason = reason
		}
		switch c.Operation {
		case "connect":
			if v.ProgramExists == nil || v.TableUsed == nil || v.TableCapacity == nil {
				return Report{}, fmt.Errorf("%s: connect requires program_exists, table_used and table_capacity", c.Name)
			}
			if *v.TableUsed > *v.TableCapacity {
				return Report{}, fmt.Errorf("%s: table_used exceeds table_capacity", c.Name)
			}
			if v.Connected {
				reject("status", "ALREADY_CONNECTED", "model already has an established connection")
			} else if !*v.ProgramExists {
				reject("resource", "UNKNOWN_PROGRAM", "requested program is absent")
			} else if *v.TableUsed == *v.TableCapacity {
				reject("resource", "CONNECTION_TABLE_FULL", "no free connection-table slot")
			}
		default:
			if v.ProgramExists != nil || v.TableUsed != nil || v.TableCapacity != nil {
				return Report{}, fmt.Errorf("%s: resource fields are only valid for connect", c.Name)
			}
			switch c.Operation {
			case "send":
				if !v.Connected {
					reject("content", "UNCONNECTED_LINK", "no established destination")
				} else if v.Blocked {
					reject("status", "BLOCKED_LINK", "destination exists but sending is suspended")
				}
			case "resume":
				if !v.Connected {
					reject("content", "UNCONNECTED_LINK", "cannot resume an unconnected destination")
				} else if !v.Blocked {
					reject("status", "ALREADY_UNBLOCKED", "connection is already unblocked")
				}
			case "close":
				if !v.Connected {
					reject("content", "UNCONNECTED_LINK", "cannot close an unconnected destination")
				}
			default:
				return Report{}, fmt.Errorf("%s: unsupported operation", c.Name)
			}
		}
		if row.Class == "resource" {
			row.HistoricalFollowUp = "RFC 39 suggests CLS after a resource error on RFC; no command is emitted"
		}
		for i := range r.Counts {
			if r.Counts[i].Class == row.Class {
				r.Counts[i].Cases++
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 39 · Error diagnostics</title>
<style>body{font:18px system-ui;max-width:1100px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}article{padding:1rem 1.3rem;margin:1rem 0;background:white;border:1px solid #ccd6df;border-radius:10px}table{border-collapse:collapse;background:white;width:100%}th,td{text-align:left;padding:.7rem;border:1px solid #ccd6df}a{color:#075fa3}</style>
<h1>RFC 39 · Error diagnostics</h1>
<p>Educational classification of independent synthetic connection snapshots. Content describes invalid connection references, status describes operations invalid in the current state, and resource describes a missing program or full table.</p>
<table><thead><tr><th>Class</th><th>Cases</th></tr></thead><tbody>{{range .Counts}}<tr><td>{{.Class}}</td><td>{{.Cases}}</td></tr>{{end}}</tbody></table>
{{range .Results}}<article><h2>{{.Name}}</h2><p>Operation: {{.Operation}} · Outcome: {{.Outcome}} · Class: {{.Class}}</p><p><strong>{{.Code}}</strong>: {{.Reason}}</p>{{if .HistoricalFollowUp}}<p>{{.HistoricalFollowUp}}</p>{{end}}</article>{{end}}
<p>Symbolic codes, validation, and precedence are teaching choices. “Allow” means only these supplied preconditions pass; no connection or operation is executed. Each case is independent and leaves its snapshot unchanged.</p>
<p>This lab implements no historical wire format, queries, host notifications, broadcast, recovery, or complete NCP. The historical suggestions are not production recommendations or standards-compliance claims.</p>
<p>Static Go-generated report with no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc39.txt">Official RFC 39</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register/tree/main/cmd/diagnostics39">Source, tests and instructions</a></p></html>
`))
