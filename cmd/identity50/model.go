package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Endpoint struct {
	User     string `json:"user"`
	Instance string `json:"instance"`
}
type Case struct {
	Name   string   `json:"name"`
	A      Endpoint `json:"a"`
	B      Endpoint `json:"b"`
	Scopes []string `json:"scopes"`
}
type Scenario struct {
	Cases []Case `json:"cases"`
}
type Verdict struct {
	Scope string `json:"scope"`
	Match bool   `json:"match"`
}
type Result struct {
	Name     string    `json:"name"`
	A        Endpoint  `json:"a"`
	B        Endpoint  `json:"b"`
	Verdicts []Verdict `json:"verdicts"`
	Error    string    `json:"error,omitempty"`
}
type Report struct {
	Results []Result `json:"results"`
}

// Preserved from the original lab: user scope ignores the instance tag, instance
// scope requires both sub-fields to agree.
func match(a, b Endpoint, scope string) (bool, error) {
	if a.User == "" || b.User == "" {
		return false, fmt.Errorf("user required")
	}
	switch scope {
	case "user":
		return a.User == b.User, nil
	case "instance":
		if a.Instance == "" || b.Instance == "" {
			return false, fmt.Errorf("instance required")
		}
		return a.User == b.User && a.Instance == b.Instance, nil
	}
	return false, fmt.Errorf("scope must be user or instance")
}

func (e Endpoint) Text() string {
	if e.Instance == "" {
		return e.User + " (no instance tag)"
	}
	return e.User + " / " + e.Instance
}
func (v Verdict) Text() string {
	if v.Match {
		return "same"
	}
	return "different"
}
func plan(s Scenario) (Report, error) {
	r := Report{Results: []Result{}}
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return r, fmt.Errorf("expected 1..20 cases")
	}
	names := map[string]bool{}
	for _, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 || names[c.Name] {
			return Report{}, fmt.Errorf("invalid or duplicate case name")
		}
		names[c.Name] = true
		if len(c.Scopes) < 1 || len(c.Scopes) > 2 {
			return Report{}, fmt.Errorf("case %q: expected 1..2 scopes", c.Name)
		}
		if len(c.A.User) > 100 || len(c.A.Instance) > 100 || len(c.B.User) > 100 || len(c.B.Instance) > 100 {
			return Report{}, fmt.Errorf("case %q: user and instance sub-fields are limited to 100 bytes", c.Name)
		}
		seen := map[string]bool{}
		row := Result{Name: c.Name, A: c.A, B: c.B, Verdicts: []Verdict{}}
		for _, scope := range c.Scopes {
			if seen[scope] {
				return Report{}, fmt.Errorf("case %q: duplicate scope %q", c.Name, scope)
			}
			seen[scope] = true
			ok, err := match(c.A, c.B, scope)
			if err != nil {
				row.Error = fmt.Sprintf("scope %q: %v", scope, err)
				break
			}
			row.Verdicts = append(row.Verdicts, Verdict{scope, ok})
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 50 &middot; User scope versus instance scope</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}p.bad{color:#8a1c1c}</style>
<h1>RFC 50 &middot; User scope versus instance scope</h1>
<p>In RFC 50, dated 30 April 1970, Harslem and Heafner back Ed Meyer's proposal (Note 46) as the simplest thing that suffices, and answer the seven issues raised in Note 47. Their item 3 is what this lab models: they favour keeping a separate sub-field for an <em>instance tag identifier</em>, because the network needs both cases &mdash; one where several processes of a user should look indistinguishable, and one where a user owning several processes must tell them apart. Program parts that should not distinguish among processes, they write, should simply ignore the instance tag. They reject Tom's alternative of carving the tag out of the user-number sub-field, since that only shrinks the combined sub-fields from 32 bits to 24 and leaves the problem standing.</p>
<p>This lab takes that one idea literally. Each case names two endpoints, each an abstract user number plus an optional instance tag, and asks whether they are the same identity under each requested scope. Under <strong>user</strong> scope the instance tag is ignored, so cooperating processes of one user compare equal. Under <strong>instance</strong> scope both sub-fields must agree, and an endpoint with no instance tag cannot be compared at all &mdash; it is rejected rather than guessed.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Endpoint A: {{.A.Text}} &middot; Endpoint B: {{.B.Text}}</p>
{{if .Error}}<p class="bad">Rejected &mdash; {{.Error}}</p>{{else}}<table><thead><tr><th>Scope</th><th>Instance tag</th><th>Verdict</th></tr></thead><tbody>
{{range .Verdicts}}<tr><td>{{.Scope}}</td><td>{{if eq .Scope "user"}}ignored{{else}}must agree{{end}}</td><td>{{.Text}} identity</td></tr>{{end}}</tbody></table>{{end}}</article>{{end}}
<p>User scope lets cooperating instances share one identity; instance scope isolates them but makes somebody responsible for the lifecycle of each tag. The comparison authenticates neither endpoint: it decides only whether two already-trusted identifiers denote the same thing, and a missing instance tag is reported as a rejection instead of being treated as a wildcard or an empty match.</p>
<p>RFC 50 is a comment letter on an early connection-protocol proposal. This deterministic string comparison is an educational analogy to its instance-tag argument, not the NCP sub-field layout, a socket-numbering scheme, or a production identity or authorization recommendation. Status UNKNOWN; Legacy source.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc50.txt">Official RFC 50</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
