package main

import (
	"fmt"
	"html/template"
	"strings"
)

type Site struct {
	Name     string `json:"name"`
	Liaison  string `json:"appointed_liaison"`
	Receiver string `json:"note_receiver"`
	Distance int    `json:"distance_miles"`
}
type Person struct {
	Name   string `json:"name"`
	AtSite bool   `json:"at_site"`
	Site   string `json:"site"`
}
type Group struct {
	Number string   `json:"number"`
	Sites  []string `json:"sites"`
}
type Scenario struct {
	Sites       []Site   `json:"sites"`
	MailingList []Person `json:"mailing_list"`
	Groups      []Group  `json:"dialling_groups"`
	Threshold   int      `json:"airmail_threshold_miles"`
}

type SiteReport struct {
	Name      string `json:"name"`
	Contact   string `json:"contact,omitempty"`
	Source    string `json:"contact_source"`
	Group     string `json:"dialling_group,omitempty"`
	InGroup   bool   `json:"in_dialling_group"`
	Distance  int    `json:"distance_miles"`
	MailClass string `json:"mail_class"`
}
type Recipient struct {
	Name   string   `json:"name"`
	Reason string   `json:"reason"`
	Sites  []string `json:"sites,omitempty"`
}
type Dropped struct {
	Name    string `json:"name"`
	Site    string `json:"site"`
	Contact string `json:"site_contact,omitempty"`
}
type GroupCount struct {
	Number string `json:"number"`
	Sites  int    `json:"sites"`
}
type Report struct {
	Threshold  int          `json:"airmail_threshold_miles"`
	Sites      []SiteReport `json:"sites"`
	Recipients []Recipient  `json:"recipients"`
	Dropped    []Dropped    `json:"dropped"`
	Missing    []string     `json:"sites_without_any_contact"`
	DualRole   []Recipient  `json:"liaison_for_multiple_sites"`
	NoGroup    []string     `json:"sites_in_no_dialling_group"`
	Groups     []GroupCount `json:"dialling_group_site_counts"`
	Airmail    int          `json:"airmail_mailings"`
	FirstClass int          `json:"first_class_mailings"`
}

func (s SiteReport) SourceText() string {
	switch s.Source {
	case "appointed":
		return "appointed Technical Liaison Contact"
	case "inherited":
		return "inherited from the current note receiver (rule 1)"
	}
	return "no contact at all - needs action"
}
func (s SiteReport) GroupText() string {
	if s.InGroup {
		return s.Group
	}
	return "in no dialling group"
}
func (r Recipient) SiteList() string {
	if len(r.Sites) == 0 {
		return "-"
	}
	return strings.Join(r.Sites, ", ")
}
func (d Dropped) ContactText() string {
	if d.Contact == "" {
		return "that site has no contact at all"
	}
	return d.Contact
}

// name reports whether an optional person/site label is usable: trimmed, bounded,
// and non-blank. An omitted (empty) optional field is handled by the caller.
func name(s string) bool { return s != "" && strings.TrimSpace(s) == s && len(s) <= 100 }

func plan(s Scenario) (Report, error) {
	r := Report{
		Threshold:  s.Threshold,
		Sites:      []SiteReport{},
		Recipients: []Recipient{},
		Dropped:    []Dropped{},
		Missing:    []string{},
		DualRole:   []Recipient{},
		NoGroup:    []string{},
		Groups:     []GroupCount{},
	}
	if len(s.Sites) < 1 || len(s.Sites) > 100 {
		return Report{}, fmt.Errorf("expected 1..100 sites")
	}
	if s.Threshold < 0 {
		return Report{}, fmt.Errorf("distances and the airmail threshold must not be negative")
	}
	people := len(s.MailingList)
	index := map[string]int{}
	for i, site := range s.Sites {
		if !name(site.Name) {
			return Report{}, fmt.Errorf("site names must be trimmed, non-blank and at most 100 bytes")
		}
		if _, dup := index[site.Name]; dup {
			return Report{}, fmt.Errorf("duplicate site name %q", site.Name)
		}
		index[site.Name] = i
		if site.Distance < 0 {
			return Report{}, fmt.Errorf("distances and the airmail threshold must not be negative")
		}
		for _, who := range [2]string{site.Liaison, site.Receiver} {
			if who == "" {
				continue // No liaison appointed, or no current receiver.
			}
			if !name(who) {
				return Report{}, fmt.Errorf("person names must be trimmed, non-blank and at most 100 bytes")
			}
			people++
		}
	}
	for _, p := range s.MailingList {
		if !name(p.Name) {
			return Report{}, fmt.Errorf("person names must be trimmed, non-blank and at most 100 bytes")
		}
		if p.AtSite {
			if _, ok := index[p.Site]; !ok {
				return Report{}, fmt.Errorf("mailing-list entry %q is at unknown site %q", p.Name, p.Site)
			}
		} else if p.Site != "" {
			return Report{}, fmt.Errorf("mailing-list entry %q is not at a site but names site %q", p.Name, p.Site)
		}
	}
	if people > 300 {
		return Report{}, fmt.Errorf("expected at most 300 people in total")
	}
	group := map[string]string{}
	for _, g := range s.Groups {
		if !name(g.Number) {
			return Report{}, fmt.Errorf("dialling group numbers must be trimmed, non-blank and at most 100 bytes")
		}
		if len(g.Sites) == 0 {
			return Report{}, fmt.Errorf("dialling group %q lists no sites", g.Number)
		}
		for _, at := range g.Sites {
			if _, ok := index[at]; !ok {
				return Report{}, fmt.Errorf("dialling group %q lists unknown site %q", g.Number, at)
			}
			if prior, ok := group[at]; ok {
				if prior == g.Number {
					return Report{}, fmt.Errorf("site %q is listed twice in dialling group %q", at, g.Number)
				}
				return Report{}, fmt.Errorf("site %q is listed in dialling groups %q and %q", at, prior, g.Number)
			}
			group[at] = g.Number
		}
		r.Groups = append(r.Groups, GroupCount{Number: g.Number, Sites: len(g.Sites)})
	}
	contact := make([]string, len(s.Sites))
	for i, site := range s.Sites {
		row := SiteReport{Name: site.Name, Distance: site.Distance}
		switch {
		case site.Liaison != "":
			row.Contact, row.Source = site.Liaison, "appointed"
		case site.Receiver != "":
			row.Contact, row.Source = site.Receiver, "inherited"
		default:
			row.Source = "missing"
			r.Missing = append(r.Missing, site.Name)
		}
		contact[i] = row.Contact
		if number, ok := group[site.Name]; ok {
			row.Group, row.InGroup = number, true
		} else {
			r.NoGroup = append(r.NoGroup, site.Name)
		}
		switch {
		case row.Contact == "":
			row.MailClass = "none"
		case site.Distance >= s.Threshold:
			row.MailClass = "airmail"
			r.Airmail++
		default:
			row.MailClass = "first class"
			r.FirstClass++
		}
		r.Sites = append(r.Sites, row)
	}
	seen := map[string]int{}
	for i, site := range s.Sites {
		if contact[i] == "" {
			continue
		}
		if j, ok := seen[contact[i]]; ok {
			r.Recipients[j].Sites = append(r.Recipients[j].Sites, site.Name)
			continue
		}
		seen[contact[i]] = len(r.Recipients)
		r.Recipients = append(r.Recipients, Recipient{Name: contact[i], Reason: "technical liaison contact", Sites: []string{site.Name}})
	}
	for _, rec := range r.Recipients {
		if len(rec.Sites) > 1 {
			r.DualRole = append(r.DualRole, rec)
		}
	}
	for _, p := range s.MailingList {
		if p.AtSite {
			if held := contact[index[p.Site]]; held != p.Name {
				r.Dropped = append(r.Dropped, Dropped{Name: p.Name, Site: p.Site, Contact: held})
			}
			continue
		}
		if _, ok := seen[p.Name]; ok {
			continue
		}
		seen[p.Name] = len(r.Recipients)
		r.Recipients = append(r.Recipients, Recipient{Name: p.Name, Reason: "not at a site"})
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 95 · Distribution list resolver</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}ol{background:white;padding:1rem 1rem 1rem 2.5rem;border:1px solid #ccd6df}</style>
<h1>RFC 95 · Distribution list resolver</h1>
<p>In February 1971 Steve Crocker found the Network Working Group mailing list largely duplicated the Network Information Center's own distribution, and replaced it with four rules. This page resolves a distribution list by applying those rules to a site table. RFC 95 was <strong>obsoleted by RFC 155</strong>.</p>
<h2>The four rules in plain language</h2>
<ol>
<li>Every site is presumed to have a Technical Liaison Contact. If a site never appointed one, whoever currently receives its NWG notes is treated as the contact.</li>
<li>Notes go only to Technical Liaison Contacts, plus the people on the old mailing list who are not at a site at all. Everyone else on the old list stops receiving notes.</li>
<li>RFC and NIC numbers stay with Jeanne North at SRI, reached on a shared Enterprise or Zenith number that depends on which group of sites you are calling from.</li>
<li>A note may go to the NIC for distribution or be distributed by its author, who must then tell Mrs. North and collect any mailing-list changes. All mailing is airmail or first class, depending upon distance.</li>
</ol>
<article><h2>Sites, contacts and mail class</h2>
<p>Airmail threshold: {{.Threshold}} miles or more. Mailings by class: {{.Airmail}} airmail · {{.FirstClass}} first class.</p>
<table><thead><tr><th>Site</th><th>Technical Liaison Contact</th><th>Rule 1 source</th><th>Rule 3 dialling group</th><th>Distance (miles)</th><th>Rule 4 mail class</th></tr></thead><tbody>
{{range .Sites}}<tr><td>{{.Name}}</td><td>{{if .Contact}}{{.Contact}}{{else}}&mdash;{{end}}</td><td>{{.SourceText}}</td><td>{{.GroupText}}</td><td>{{.Distance}}</td><td>{{.MailClass}}</td></tr>{{end}}</tbody></table></article>
<article><h2>Rule 2 recipients ({{len .Recipients}})</h2>
<table><thead><tr><th>Recipient</th><th>Why included</th><th>Sites covered</th></tr></thead><tbody>
{{range .Recipients}}<tr><td>{{.Name}}</td><td>{{.Reason}}</td><td>{{.SiteList}}</td></tr>{{end}}</tbody></table></article>
<article><h2>Dropped from the old mailing list ({{len .Dropped}})</h2>
{{if .Dropped}}<p>These people are at a site and are not that site's Technical Liaison Contact, so rule 2 stops their copy. The site's contact receives it instead.</p>
<table><thead><tr><th>Dropped</th><th>Site</th><th>Receives instead</th></tr></thead><tbody>
{{range .Dropped}}<tr><td>{{.Name}}</td><td>{{.Site}}</td><td>{{.ContactText}}</td></tr>{{end}}</tbody></table>{{else}}<p>Nobody on the old mailing list is dropped.</p>{{end}}</article>
<article><h2>Findings needing action</h2>
<p>Sites with no contact at all (neither appointed nor a current receiver): {{if .Missing}}{{range $i, $n := .Missing}}{{if $i}}, {{end}}{{$n}}{{end}}{{else}}none{{end}}.</p>
<p>Sites in no dialling group, so rule 3 gives them no number to call: {{if .NoGroup}}{{range $i, $n := .NoGroup}}{{if $i}}, {{end}}{{$n}}{{end}}{{else}}none{{end}}.</p>
<p>People serving as Technical Liaison Contact for more than one site: {{if .DualRole}}{{range $i, $p := .DualRole}}{{if $i}}; {{end}}{{$p.Name}} ({{$p.SiteList}}){{end}}{{else}}none{{end}}.</p></article>
<article><h2>Rule 3 dialling groups</h2>
<table><thead><tr><th>Number</th><th>Sites</th></tr></thead><tbody>
{{range .Groups}}<tr><td>{{.Number}}</td><td>{{.Sites}}</td></tr>{{end}}</tbody></table>
<p>Transcribed from the note for study. These 1971 Enterprise and Zenith numbers are historical record and are never dialled by this tool.</p></article>
<p>A site with no contact, a dropped recipient, one person covering two sites and a site in no dialling group are findings, not errors: the tool reports them and still produces a list.</p>
<p>Distances and the airmail threshold are inputs, because RFC 95 says only &ldquo;depending upon distance&rdquo; and names no boundary. At exactly the threshold the mailing falls to airmail. This is an educational administrative model, not historical compliance, and it is not a wire protocol.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc95.txt">Official RFC 95</a> · <a href="https://www.rfc-editor.org/rfc/rfc155.txt">RFC 155, which obsoletes it</a> · <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
