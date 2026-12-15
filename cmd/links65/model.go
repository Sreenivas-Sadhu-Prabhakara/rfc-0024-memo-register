package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 65 is Dave Walden's page-by-page commentary on Host-Host Protocol
// Document No. 1. His comment on page 6 is the one this lab models:
//
//	"since there are possibly 512 links with the same number, links don't aid
//	table look-ups very much. Also finding the next available link to a
//	particular destination is very ugly. Therefore, I suggest limiting the
//	number of links to a total of n (where n = 32, 64, or 256 or some other
//	good number) for all destinations. In other words, a particular link is
//	only in use to one destination at a time ... This change makes picking the
//	next available link very simple."
//
// This lab keeps one bounded table of links shared by all destinations. An
// allocation takes the first free link, scanning from the start, which is the
// "very simple" picking Walden argues for. A release puts a link back, and the
// next allocation reuses it rather than running on to the end of the table.

// maxLinks follows the sizes RFC 65 suggests for the whole table: 32, 64 or 256.
const maxLinks = 256

// Operation is one request against the link table: "allocate" takes the first
// free link for a destination, "release" frees the named link.
type Operation struct {
	Op          string `json:"op"`
	Destination string `json:"destination,omitempty"`
	Link        int    `json:"link,omitempty"`
}

// Case is one named link table and the ordered operations applied to it.
type Case struct {
	Name       string      `json:"name"`
	Links      int         `json:"links"`
	Operations []Operation `json:"operations"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// Step records one operation and the table it left behind.
type Step struct {
	Order       int    `json:"order"`
	Op          string `json:"op"`
	Destination string `json:"destination,omitempty"`
	// Link is the link allocated or released, absent when the operation was
	// refused before it reached a link.
	Link  *int     `json:"link,omitempty"`
	Table []string `json:"table"`
	Error string   `json:"error,omitempty"`
}

type Result struct {
	Name       string   `json:"name"`
	Links      int      `json:"links"`
	Steps      []Step   `json:"steps"`
	Allocated  int      `json:"allocated"`
	Released   int      `json:"released"`
	Refused    int      `json:"refused"`
	InUse      int      `json:"in_use"`
	FinalTable []string `json:"final_table"`
	Error      string   `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// allocate assigns the first free link to a destination. Preserved unchanged
// from the original lab.
func allocate(slots []string, destination string) (int, error) {
	if destination == "" {
		return -1, fmt.Errorf("empty destination")
	}
	for i, s := range slots {
		if s == "" {
			slots[i] = destination
			return i, nil
		}
	}
	return -1, fmt.Errorf("full")
}

// release frees one link so a later allocation can reuse it, the explicit
// release the original lab performed by clearing a slot directly.
func release(slots []string, link int) error {
	if link < 0 || link >= len(slots) {
		return fmt.Errorf("no link %d in a %d-link table", link, len(slots))
	}
	if slots[link] == "" {
		return fmt.Errorf("link %d is already free", link)
	}
	slots[link] = ""
	return nil
}

// validate checks one case's shape before any operation runs.
func validate(c Case) error {
	if c.Links < 1 || c.Links > maxLinks {
		return fmt.Errorf("link table must hold 1..%d links, got %d", maxLinks, c.Links)
	}
	if len(c.Operations) > 200 {
		return fmt.Errorf("maximum 200 operations, got %d", len(c.Operations))
	}
	for i, op := range c.Operations {
		switch op.Op {
		case "allocate":
			if len(op.Destination) > 100 {
				return fmt.Errorf("operation %d names a destination longer than 100 bytes", i+1)
			}
		case "release":
			if op.Link < 0 || op.Link >= c.Links {
				return fmt.Errorf("operation %d releases link %d, outside a %d-link table", i+1, op.Link, c.Links)
			}
		default:
			return fmt.Errorf("operation %d has unknown op %q, want allocate or release", i+1, op.Op)
		}
	}
	return nil
}

func tableText(slots []string) string {
	if len(slots) == 0 {
		return "no links"
	}
	out := make([]string, len(slots))
	for i, destination := range slots {
		if destination == "" {
			destination = "free"
		}
		out[i] = fmt.Sprintf("%d: %s", i, destination)
	}
	return strings.Join(out, ", ")
}

func (s Step) TableText() string   { return tableText(s.Table) }
func (r Result) TableText() string { return tableText(r.FinalTable) }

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
		row := Result{Name: c.Name, Links: c.Links, Steps: []Step{}, FinalTable: []string{}}
		// A case the validation refuses is reported in place rather than
		// failing the run, so the sample input can show what it refuses.
		if err := validate(c); err != nil {
			row.Error = err.Error()
			r.Results = append(r.Results, row)
			continue
		}
		slots := make([]string, c.Links)
		for j, op := range c.Operations {
			step := Step{Order: j + 1, Op: op.Op, Destination: op.Destination}
			switch op.Op {
			case "allocate":
				link, err := allocate(slots, op.Destination)
				if err != nil {
					step.Error = err.Error()
					row.Refused++
				} else {
					step.Link = &link
					row.Allocated++
				}
			case "release":
				link := op.Link
				step.Link = &link
				if err := release(slots, link); err != nil {
					step.Error = err.Error()
					row.Refused++
				} else {
					row.Released++
				}
			}
			step.Table = append([]string{}, slots...)
			row.Steps = append(row.Steps, step)
		}
		row.FinalTable = append([]string{}, slots...)
		for _, destination := range slots {
			if destination != "" {
				row.InUse++
			}
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 65 &middot; Bounded link table allocation</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 65 &middot; Bounded link table allocation</h1>
<p>RFC 65 is Dave Walden's page-by-page commentary, written on 29 August 1970, on Host-Host Protocol Document No. 1. His comment on page 6 is the one this lab models. Links, he writes, have no host-to-host purpose beyond identifying a connection so that socket numbers need not travel in every message; but with a 9-bit destination number there are possibly 512 links carrying the same number, so links do not aid table look-ups very much, and &ldquo;finding the next available link to a particular destination is very ugly&rdquo;. He suggests limiting the links to a total of n for all destinations, where n is 32, 64, 256 or some other good number, so that a particular link is in use to one destination at a time. That change, he argues, &ldquo;makes picking the next available link very simple&rdquo;.</p>
<p>This lab keeps one bounded table of links shared by every destination and shows how simple the picking becomes. An allocation scans from the start of the table and takes the first free link. A release puts a link back, and the next allocation reuses that link rather than running on to the end. When every link is in use the table is full and the allocation is refused. Each row below shows one operation and the whole table it left behind.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Links in table: {{.Links}} &middot; Allocated: {{.Allocated}} &middot; Released: {{.Released}} &middot; Refused: {{.Refused}} &middot; In use at end: {{.InUse}}</p>
{{if .Error}}<p><strong>Rejected:</strong> {{.Error}}</p>{{end}}
{{if .Steps}}<table>
<thead><tr><th scope="col">Step</th><th scope="col">Operation</th><th scope="col">Destination</th><th scope="col">Link</th><th scope="col">Table after</th><th scope="col">Outcome</th></tr></thead>
<tbody>
{{range .Steps}}<tr><td>{{.Order}}</td><td><code>{{.Op}}</code></td><td>{{if .Destination}}{{.Destination}}{{else}}&mdash;{{end}}</td><td>{{if .Link}}{{.Link}}{{else}}&mdash;{{end}}</td><td>{{.TableText}}</td><td>{{if .Error}}refused: {{.Error}}{{else}}ok{{end}}</td></tr>
{{end}}</tbody>
</table>
<p>Final table: {{.TableText}}</p>{{end}}
</article>
{{end}}
<p>A single bounded namespace makes the next free link trivial to find, but it caps the number of connections a host can hold open at once across all destinations, and the cap is shared: one busy destination can exhaust the table for every other. The model stops where the commentary's own scope does. It carries no pseudo-link field, no RFNM or acknowledgement protocol, no socket or host numbers, no wire format, and no concurrency or stale-handle protection. Destinations are opaque names, and a link's identity is only its index. This is an educational reading of a 1970 commentary, not a protocol implementation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source and run instructions</a></p>
`))
