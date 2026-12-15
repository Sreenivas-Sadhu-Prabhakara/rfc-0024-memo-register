package main

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

// RFC 101 records the Urbana Network Working Group meeting of 17-19 February
// 1971, where every site in turn reported whether its IMP was connected,
// whether its NCP ran, and when it expected to be usable. This lab turns that
// round of reports into a readiness register: per-site readiness, per-milestone
// blockers, and the reporting discrepancies the raw claims contain.
//
// All date arithmetic is relative to the scenario's "as_of" field. The register
// never reads the system clock, so a given input always yields the same report.

const dateLayout = "2006-01-02"

// The state vocabularies. An IMP is not connected, being brought up, or
// connected; an NCP is absent, in debug, or working.
var impStates = map[string]bool{"none": true, "in progress": true, "connected": true}
var ncpStates = map[string]bool{"none": true, "in progress": true, "working": true}

// What a milestone can require of a site.
var capabilities = map[string]bool{"imp connected": true, "ncp working": true}

type Site struct {
	Name string `json:"name"`
	IMP  string `json:"imp"`
	NCP  string `json:"ncp"`
	// Estimate is a plain YYYY-MM-DD date, or empty when the site gave none.
	Estimate string `json:"estimate,omitempty"`
	// Exchanged lists the sites this one claims to have passed traffic with.
	Exchanged []string `json:"exchanged_with,omitempty"`
	Blocking  string   `json:"blocking_note,omitempty"`
	// Transcribed marks a row read off the RFC 101 status section, as opposed
	// to one constructed to exercise the register.
	Transcribed bool `json:"transcribed"`
}

type Milestone struct {
	Name     string   `json:"name"`
	Requires string   `json:"requires"`
	Sites    []string `json:"sites"`
}

type Scenario struct {
	AsOf       string      `json:"as_of"`
	Sites      []Site      `json:"sites"`
	Milestones []Milestone `json:"milestones"`
}

type SiteReport struct {
	Name          string `json:"name"`
	IMP           string `json:"imp"`
	NCP           string `json:"ncp"`
	Level         string `json:"readiness"`
	Contradiction string `json:"contradiction,omitempty"`
	Estimate      string `json:"estimate,omitempty"`
	// Days is the signed day count from the as-of date to the estimate.
	Days        *int   `json:"days_from_as_of,omitempty"`
	Overdue     bool   `json:"estimate_overdue,omitempty"`
	Blocking    string `json:"blocking_note,omitempty"`
	Transcribed bool   `json:"transcribed_from_rfc101"`
}

type Blocker struct {
	Site     string `json:"site"`
	Reason   string `json:"reason"`
	Estimate string `json:"estimate,omitempty"`
}

type MilestoneReport struct {
	Name     string    `json:"name"`
	Requires string    `json:"requires"`
	Sites    []string  `json:"sites"`
	Met      bool      `json:"met"`
	Blockers []Blocker `json:"blockers"`
	// Earliest is the latest estimate among the blockers: the soonest this
	// milestone could be met. Empty when any blocker gave no estimate.
	Earliest     string `json:"earliest_possible,omitempty"`
	EarliestNote string `json:"earliest_possible_note"`
}

type Pair struct {
	A string `json:"a"`
	B string `json:"b"`
}

type Report struct {
	AsOf           string            `json:"as_of"`
	Sites          []SiteReport      `json:"sites"`
	Milestones     []MilestoneReport `json:"milestones"`
	OneSided       []Pair            `json:"one_sided_exchange_claims"`
	Mutual         []Pair            `json:"mutual_exchange_claims"`
	NoEstimate     []string          `json:"sites_without_an_estimate"`
	Ready          int               `json:"ready_sites"`
	Contradictions int               `json:"contradictions"`
	Unmet          int               `json:"unmet_milestones"`
}

// parseDay reads a plain YYYY-MM-DD date in UTC. It rejects anything that does
// not round-trip, so "1971-2-19" and "1971-02-30" are both errors.
func parseDay(what, s string) (time.Time, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %q is not a YYYY-MM-DD date: %w", what, s, err)
	}
	if t.Format(dateLayout) != s {
		return time.Time{}, fmt.Errorf("%s: %q is not a YYYY-MM-DD date", what, s)
	}
	return t, nil
}

// readiness names a site's level and, when its claims contradict each other,
// says how. An NCP cannot be working with no IMP connection under it.
func readiness(imp, ncp string) (string, string) {
	if ncp == "working" && imp != "connected" {
		return "contradictory", fmt.Sprintf("NCP reported working while the IMP is %q", imp)
	}
	switch {
	case imp != "connected":
		return "imp not connected", ""
	case ncp == "working":
		return "ready", ""
	case ncp == "in progress":
		return "ncp in debug", ""
	default:
		return "imp connected, no ncp", ""
	}
}

// blocks reports why a site fails a required capability, or "" when it passes.
func blocks(s Site, capability string) string {
	if s.NCP == "working" && s.IMP != "connected" {
		return fmt.Sprintf("NCP reported working while the IMP is %q, so the claim is not accepted", s.IMP)
	}
	if s.IMP != "connected" {
		return fmt.Sprintf("IMP %s", s.IMP)
	}
	if capability == "ncp working" && s.NCP != "working" {
		return fmt.Sprintf("NCP %s", s.NCP)
	}
	return ""
}

func plan(s Scenario) (Report, error) {
	r := Report{Sites: []SiteReport{}, Milestones: []MilestoneReport{}, OneSided: []Pair{}, Mutual: []Pair{}, NoEstimate: []string{}}
	if strings.TrimSpace(s.AsOf) == "" {
		return Report{}, fmt.Errorf(`the scenario needs an "as_of" date; the register never reads the system clock`)
	}
	asOf, err := parseDay("as_of", s.AsOf)
	if err != nil {
		return Report{}, err
	}
	r.AsOf = s.AsOf
	if len(s.Sites) == 0 {
		return Report{}, fmt.Errorf("the register needs at least one site")
	}
	if len(s.Sites) > 50 {
		return Report{}, fmt.Errorf("the register holds at most 50 sites, got %d", len(s.Sites))
	}
	if len(s.Milestones) == 0 {
		return Report{}, fmt.Errorf("the register needs at least one milestone")
	}
	if len(s.Milestones) > 20 {
		return Report{}, fmt.Errorf("the register holds at most 20 milestones, got %d", len(s.Milestones))
	}

	byName := make(map[string]Site, len(s.Sites))
	for _, site := range s.Sites {
		if strings.TrimSpace(site.Name) == "" {
			return Report{}, fmt.Errorf("a site has a blank name")
		}
		if _, dup := byName[site.Name]; dup {
			return Report{}, fmt.Errorf("site %q is listed twice", site.Name)
		}
		if !impStates[site.IMP] {
			return Report{}, fmt.Errorf("site %q: IMP state %q is not none, in progress or connected", site.Name, site.IMP)
		}
		if !ncpStates[site.NCP] {
			return Report{}, fmt.Errorf("site %q: NCP state %q is not none, in progress or working", site.Name, site.NCP)
		}
		byName[site.Name] = site
	}
	for _, site := range s.Sites {
		for _, other := range site.Exchanged {
			if other == site.Name {
				return Report{}, fmt.Errorf("site %q claims to have exchanged traffic with itself", site.Name)
			}
			if _, ok := byName[other]; !ok {
				return Report{}, fmt.Errorf("site %q claims an exchange with unknown site %q", site.Name, other)
			}
		}
	}

	estimates := make(map[string]time.Time, len(s.Sites))
	for _, site := range s.Sites {
		row := SiteReport{Name: site.Name, IMP: site.IMP, NCP: site.NCP, Estimate: site.Estimate, Blocking: site.Blocking, Transcribed: site.Transcribed}
		row.Level, row.Contradiction = readiness(site.IMP, site.NCP)
		if row.Contradiction != "" {
			r.Contradictions++
		}
		if row.Level == "ready" {
			r.Ready++
		}
		if site.Estimate == "" {
			r.NoEstimate = append(r.NoEstimate, site.Name)
		} else {
			est, err := parseDay(fmt.Sprintf("site %q estimate", site.Name), site.Estimate)
			if err != nil {
				return Report{}, err
			}
			estimates[site.Name] = est
			days := int(est.Sub(asOf) / (24 * time.Hour))
			row.Days = &days
			row.Overdue = days < 0 && row.Level != "ready"
		}
		r.Sites = append(r.Sites, row)
	}

	for _, m := range s.Milestones {
		if strings.TrimSpace(m.Name) == "" {
			return Report{}, fmt.Errorf("a milestone has a blank name")
		}
		if !capabilities[m.Requires] {
			return Report{}, fmt.Errorf("milestone %q requires %q, which is not imp connected or ncp working", m.Name, m.Requires)
		}
		if len(m.Sites) == 0 {
			return Report{}, fmt.Errorf("milestone %q requires no sites", m.Name)
		}
		row := MilestoneReport{Name: m.Name, Requires: m.Requires, Sites: m.Sites, Blockers: []Blocker{}}
		var latest time.Time
		unknown := false
		for _, name := range m.Sites {
			site, ok := byName[name]
			if !ok {
				return Report{}, fmt.Errorf("milestone %q requires unknown site %q", m.Name, name)
			}
			reason := blocks(site, m.Requires)
			if reason == "" {
				continue
			}
			if site.Blocking != "" {
				reason += " (" + site.Blocking + ")"
			}
			row.Blockers = append(row.Blockers, Blocker{Site: name, Reason: reason, Estimate: site.Estimate})
			if est, ok := estimates[name]; ok {
				if est.After(latest) {
					latest = est
				}
			} else {
				unknown = true
			}
		}
		row.Met = len(row.Blockers) == 0
		switch {
		case row.Met:
			row.EarliestNote = "met as of " + s.AsOf
		case unknown:
			r.Unmet++
			row.EarliestNote = "no earliest date: at least one blocker gave no estimate"
		default:
			r.Unmet++
			row.Earliest = latest.Format(dateLayout)
			row.EarliestNote = "the latest estimate among the blockers"
		}
		r.Milestones = append(r.Milestones, row)
	}

	// A successful exchange is symmetric, so a claim only one side makes is a
	// reporting discrepancy rather than a fact about the network.
	claimed := map[Pair]bool{}
	for _, site := range s.Sites {
		for _, other := range site.Exchanged {
			claimed[Pair{site.Name, other}] = true
		}
	}
	seen := map[Pair]bool{}
	for _, site := range s.Sites {
		for _, other := range site.Exchanged {
			key := Pair{site.Name, other}
			if other < site.Name {
				key = Pair{other, site.Name}
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			if claimed[Pair{other, site.Name}] {
				r.Mutual = append(r.Mutual, key)
			} else {
				r.OneSided = append(r.OneSided, Pair{site.Name, other})
			}
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 101 &middot; Network readiness register</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 101 &middot; Network readiness register</h1>
<p>At Urbana, Illinois on 17-19 February 1971 the Network Working Group went round the table and each site said the same three things: whether its IMP was connected, whether its NCP ran, and when it expected to be usable. Fifteen IMPs were connected; far fewer hosts could actually talk. RFC 101 is Richard Watson's record of that meeting, including the experience reports from SRI, Utah, UCSB and RAND, and the committees formed for the logger, typewriter and host-host protocol work. The attendance list for the same meeting is a separate document, <a href="https://www.rfc-editor.org/rfc/rfc108.txt">RFC 108</a>.</p>
<p>This register takes that round of reports as input and computes what the meeting kept asking: who is actually ready, and who is holding up each milestone. For every site it gives a readiness level and checks the claims against each other &mdash; <strong>an NCP reported working while the IMP is not connected is a contradiction</strong>, flagged rather than accepted. For every milestone it names the blocking sites and why. It compares the traffic-exchange claims in both directions, because a successful exchange should be symmetric and a one-sided claim is a reporting discrepancy. Finally it lists the sites that gave no date at all, and for each unmet milestone the latest estimate among its blockers, which is the earliest that milestone could possibly be met.</p>
<p>Every date is measured from the scenario's <code>as_of</code> field, never from the clock, so this page is stable. <strong>RFC 101 is updated by RFC 108 and RFC 123.</strong> Rows marked &ldquo;RFC 101&rdquo; are transcribed from the status section of the meeting notes; rows marked &ldquo;constructed&rdquo; were invented to exercise the register and are not history.</p>
<p>As of <strong>{{.AsOf}}</strong>: {{.Ready}} ready {{if eq .Ready 1}}site{{else}}sites{{end}} &middot; {{.Contradictions}} contradiction{{if ne .Contradictions 1}}s{{end}} &middot; {{.Unmet}} unmet milestone{{if ne .Unmet 1}}s{{end}} &middot; {{len .OneSided}} one-sided exchange claim{{if ne (len .OneSided) 1}}s{{end}}.</p>

<article><h2>Sites</h2>
<table><thead><tr><th scope="col">Site</th><th scope="col">IMP</th><th scope="col">NCP</th><th scope="col">Readiness</th><th scope="col">Estimate</th><th scope="col">Days from as-of</th><th scope="col">Source</th></tr></thead><tbody>
{{range .Sites}}<tr><td>{{.Name}}{{if .Contradiction}}<br><strong>Contradiction:</strong> {{.Contradiction}}{{end}}{{if .Blocking}}<br>{{.Blocking}}{{end}}</td><td>{{.IMP}}</td><td>{{.NCP}}</td><td>{{.Level}}</td><td>{{if .Estimate}}{{.Estimate}}{{if .Overdue}} (overdue){{end}}{{else}}&mdash; none given{{end}}</td><td>{{if .Days}}{{.Days}}{{else}}&mdash;{{end}}</td><td>{{if .Transcribed}}RFC 101{{else}}constructed{{end}}</td></tr>
{{end}}</tbody></table></article>

<article><h2>Milestones</h2>
<table><thead><tr><th scope="col">Milestone</th><th scope="col">Requires</th><th scope="col">Met</th><th scope="col">Blockers</th><th scope="col">Earliest possible</th></tr></thead><tbody>
{{range .Milestones}}<tr><td>{{.Name}}<br><small>{{range $i, $s := .Sites}}{{if $i}}, {{end}}{{$s}}{{end}}</small></td><td>{{.Requires}}</td><td>{{if .Met}}yes{{else}}no{{end}}</td><td>{{range .Blockers}}<strong>{{.Site}}</strong>: {{.Reason}}{{if .Estimate}} &mdash; estimate {{.Estimate}}{{else}} &mdash; no estimate{{end}}<br>{{else}}&mdash;{{end}}</td><td>{{if .Earliest}}{{.Earliest}}<br>{{end}}<small>{{.EarliestNote}}</small></td></tr>
{{end}}</tbody></table></article>

<article><h2>Pairwise interoperation</h2>
<p>One-sided claims, where only one site reports the exchange:</p>
<ul>{{range .OneSided}}<li><strong>{{.A}}</strong> claims an exchange with <strong>{{.B}}</strong>, which does not claim it back</li>{{else}}<li>None.</li>{{end}}</ul>
<p>Claims both sides make:</p>
<ul>{{range .Mutual}}<li>{{.A}} &harr; {{.B}}</li>{{else}}<li>None.</li>{{end}}</ul></article>

<article><h2>Schedule</h2>
<p>Sites with no estimate at all:</p>
<ul>{{range .NoEstimate}}<li>{{.}}</li>{{else}}<li>None.</li>{{end}}</ul>
<p>A milestone whose blockers include a site with no estimate has no earliest-possible date at all: one unknown is enough to make the whole milestone unschedulable, which is the register's point.</p></article>

<p>The register takes every claim at face value and verifies nothing: it cannot tell a working NCP from a reported one. It only cross-checks claims against each other. RFC 101 and RFC 108 are historical records, not production protocol recommendations.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc101.txt">Official RFC 101</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
