package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

// RFC 111, "Pressure from the Chairman" (S. Crocker, UCLA, 31 March 1971),
// tells every Network Liaison Contact to prepare an implementation schedule
// and inform John Heafner of RAND, who is made responsible for prodding sites
// for schedules, software and documentation, for testing the advertised
// implementations, and for understanding unseemly delays. This lab turns that
// demand into a schedule tracker: per-site filings against the seven named
// deliverables, per-deliverable coverage, and a chase list for the monitor.
//
// A sibling lab, cmd/readiness101, works the RFC 101 readiness register: who
// has an IMP and an NCP as of a meeting. This one is a different question and
// shares none of that logic: it is about filed dates against seven named
// deliverables and the one person made responsible for collecting them.
//
// All date arithmetic is relative to the scenario's "as_of" and "target"
// fields. The tracker never reads the system clock, so a given input always
// yields the same report.

const dateLayout = "2006-01-02"

// quirk records a transcription quirk of the published list, reproduced on the
// report rather than silently corrected.
const quirk = `RFC 111 letters its final item "(e)" a second time rather than "(g)", so two of the seven items carry the label (e). The letters are reproduced as published; each deliverable also carries a stable key, and the tracker keys every filing by that, never by letter.`

// deliverable is one of the seven dated items RFC 111 demands. Key is this
// lab's own stable identifier; Label is the letter as published, which is not
// unique; Text paraphrases the note.
type deliverable struct {
	Key   string `json:"key"`
	Label string `json:"source_label"`
	Text  string `json:"text"`
}

// The seven items, in the order the note prints them. Only the letters are the
// note's; the keys are this lab's.
var deliverables = []deliverable{
	{"ncp", "(a)", "implementation of an NCP according to Document #1 as modified by RFC 107"},
	{"user_telnet", "(b)", "implementation of a user-Telnet enabling local users to login to foreign Hosts"},
	{"server_telnet", "(c)", "implementation of a server-Telnet enabling foreign users to login on your Host"},
	{"connecting_doc", "(d)", "documentation of the mechanism for connecting to and logging in to your Host"},
	{"accounts_doc", "(e)", "documentation of the mechanism for obtaining job numbers, passwords, etc. to your Host"},
	{"services_doc", "(f)", "documentation of the services available on your Host"},
	{"regular_operation", "(e) as published, the seventh item", "regular operation at advertised hours"},
}

var byKey = func() map[string]deliverable {
	m := make(map[string]deliverable, len(deliverables))
	for _, d := range deliverables {
		m[d.Key] = d
	}
	return m
}()

type Site struct {
	Name string `json:"name"`
	// Liaison is the Network Liaison Contact RFC 111 makes responsible.
	Liaison string `json:"liaison"`
	// Filed maps a deliverable key to a plain YYYY-MM-DD date. A key absent
	// from the map is a deliverable the site has not filed a date for at all.
	Filed map[string]string `json:"filed,omitempty"`
	// Transcribed would mark a row read off RFC 111; none can be, because the
	// note publishes no schedules. Every row here is constructed.
	Transcribed bool `json:"transcribed"`
}

type Scenario struct {
	AsOf   string `json:"as_of"`
	Target string `json:"target,omitempty"`
	// Deliverables lists the seven keys. It must be exactly the seven, so a
	// scenario cannot quietly track a shorter list than the note demands.
	Deliverables []string `json:"deliverables"`
	Sites        []Site   `json:"sites"`
}

// Filing is one filed date, carried with the deliverable key it belongs to.
// The published letter for a key is in the report's deliverables section.
type Filing struct {
	Key  string `json:"key"`
	Date string `json:"date"`
}

type SiteReport struct {
	Name    string `json:"name"`
	Liaison string `json:"liaison"`
	// Filed and Missing are in the note's printed order; Missing holds the
	// deliverable keys with no filed date at all.
	Filed    []Filing `json:"filed"`
	Missing  []string `json:"missing"`
	Complete bool     `json:"complete"`
	// NothingFiled marks a site that has filed no schedule at all: the sites
	// RFC 111 exists to extract one from.
	NothingFiled bool   `json:"nothing_filed"`
	Latest       string `json:"latest_filed_date,omitempty"`
	// Missed are filed dates strictly before the as-of date: a commitment
	// already past, not a plan.
	Missed []Filing `json:"missed_commitments"`
	// BeyondTarget are filed dates after the chairman's target date.
	BeyondTarget []Filing `json:"beyond_target"`
	// Ordering holds questionable orderings, not errors. See plan.
	Ordering    []string `json:"questionable_ordering"`
	Transcribed bool     `json:"transcribed_from_rfc111"`
}

type DeliverableReport struct {
	deliverable
	FiledCount int      `json:"sites_filed"`
	SiteCount  int      `json:"sites_total"`
	Earliest   string   `json:"earliest_filed,omitempty"`
	Latest     string   `json:"latest_filed,omitempty"`
	Pending    []string `json:"sites_yet_to_file"`
}

// Chase is one line of the monitor's work: who to prod and why.
type Chase struct {
	Site    string   `json:"site"`
	Liaison string   `json:"liaison"`
	Reasons []string `json:"reasons"`
}

type Report struct {
	AsOf         string              `json:"as_of"`
	Target       string              `json:"target,omitempty"`
	SourceQuirk  string              `json:"source_quirk"`
	Sites        []SiteReport        `json:"sites"`
	Deliverables []DeliverableReport `json:"deliverables"`
	Chase        []Chase             `json:"chase_list"`
	Complete     int                 `json:"complete_sites"`
	Unfiled      int                 `json:"sites_with_nothing_filed"`
	Missed       int                 `json:"missed_commitments"`
	Questionable int                 `json:"sites_with_questionable_ordering"`
}

// parseDay reads a plain YYYY-MM-DD date in UTC. It rejects anything that does
// not round-trip, so "1971-6-1" and "1971-02-30" are both errors, while a real
// leap day such as "1972-02-29" is accepted.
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

func plan(s Scenario) (Report, error) {
	r := Report{SourceQuirk: quirk, Sites: []SiteReport{}, Deliverables: []DeliverableReport{}, Chase: []Chase{}}
	if strings.TrimSpace(s.AsOf) == "" {
		return Report{}, fmt.Errorf(`the scenario needs an "as_of" date; the tracker never reads the system clock`)
	}
	asOf, err := parseDay("as_of", s.AsOf)
	if err != nil {
		return Report{}, err
	}
	r.AsOf = s.AsOf
	var target time.Time
	if s.Target != "" {
		if target, err = parseDay("target", s.Target); err != nil {
			return Report{}, err
		}
		r.Target = s.Target
	}
	if len(s.Deliverables) == 0 {
		return Report{}, fmt.Errorf("the tracker needs the seven RFC 111 deliverables, got none")
	}
	if len(s.Deliverables) != len(deliverables) {
		return Report{}, fmt.Errorf("RFC 111 names %d deliverables, got %d", len(deliverables), len(s.Deliverables))
	}
	seen := map[string]bool{}
	for _, key := range s.Deliverables {
		if _, ok := byKey[key]; !ok {
			return Report{}, fmt.Errorf("deliverable %q is not one of the seven RFC 111 items", key)
		}
		if seen[key] {
			return Report{}, fmt.Errorf("deliverable %q is listed twice", key)
		}
		seen[key] = true
	}
	if len(s.Sites) == 0 {
		return Report{}, fmt.Errorf("the tracker needs at least one site")
	}
	if len(s.Sites) > 50 {
		return Report{}, fmt.Errorf("the tracker holds at most 50 sites, got %d", len(s.Sites))
	}

	names := map[string]bool{}
	for _, site := range s.Sites {
		if strings.TrimSpace(site.Name) == "" {
			return Report{}, fmt.Errorf("a site has a blank name")
		}
		if names[site.Name] {
			return Report{}, fmt.Errorf("site %q is listed twice", site.Name)
		}
		names[site.Name] = true
		if strings.TrimSpace(site.Liaison) == "" {
			return Report{}, fmt.Errorf("site %q has a blank liaison contact; RFC 111 makes the liaison responsible for filing", site.Name)
		}
		for key := range site.Filed {
			if _, ok := byKey[key]; !ok {
				return Report{}, fmt.Errorf("site %q filed a date for %q, which is not one of the seven RFC 111 items", site.Name, key)
			}
		}
	}

	// Per-deliverable accumulators, indexed as deliverables is ordered.
	filedPer := make([][]string, len(deliverables))
	pendingPer := make([][]string, len(deliverables))

	for _, site := range s.Sites {
		row := SiteReport{Name: site.Name, Liaison: site.Liaison, Filed: []Filing{}, Missing: []string{},
			Missed: []Filing{}, BeyondTarget: []Filing{}, Ordering: []string{}, Transcribed: site.Transcribed}
		dates := make(map[string]time.Time, len(site.Filed))
		var latest time.Time
		// Iterate the note's printed order, never the map, so output is stable.
		for i, d := range deliverables {
			raw, ok := site.Filed[d.Key]
			if !ok {
				row.Missing = append(row.Missing, d.Key)
				pendingPer[i] = append(pendingPer[i], site.Name)
				continue
			}
			when, err := parseDay(fmt.Sprintf("site %q, deliverable %q", site.Name, d.Key), raw)
			if err != nil {
				return Report{}, err
			}
			dates[d.Key] = when
			filing := Filing{Key: d.Key, Date: raw}
			row.Filed = append(row.Filed, filing)
			filedPer[i] = append(filedPer[i], raw)
			if when.After(latest) {
				latest = when
			}
			// A date equal to the as-of date is due today, not yet missed.
			if when.Before(asOf) {
				row.Missed = append(row.Missed, filing)
			}
			if !target.IsZero() && when.After(target) {
				row.BeyondTarget = append(row.BeyondTarget, filing)
			}
		}
		if !latest.IsZero() {
			row.Latest = latest.Format(dateLayout)
		}
		row.Complete = len(row.Missing) == 0
		row.NothingFiled = len(row.Filed) == 0
		// Both Telnets depend on the NCP of item (a). RFC 111 states no
		// ordering requirement; this check is the lab's inference, so an
		// out-of-order pair is reported as questionable, never as an error.
		if ncp, ok := dates["ncp"]; ok {
			for _, key := range []string{"user_telnet", "server_telnet"} {
				if when, ok := dates[key]; ok && when.Before(ncp) {
					row.Ordering = append(row.Ordering, fmt.Sprintf("%s is dated %s, before the NCP date %s, though %s depends on the NCP",
						byKey[key].Key, when.Format(dateLayout), ncp.Format(dateLayout), byKey[key].Key))
				}
			}
		}

		if row.Complete {
			r.Complete++
		}
		if row.NothingFiled {
			r.Unfiled++
		}
		r.Missed += len(row.Missed)
		if len(row.Ordering) > 0 {
			r.Questionable++
		}

		// RFC 111 makes prodding someone's job: the chase list is that job.
		// Missing filings and already-past commitments put a site on it.
		var reasons []string
		if row.NothingFiled {
			reasons = append(reasons, "has filed no schedule at all")
		} else if len(row.Missing) > 0 {
			reasons = append(reasons, fmt.Sprintf("%d deliverable(s) unfiled: %s", len(row.Missing), strings.Join(row.Missing, ", ")))
		}
		if len(row.Missed) > 0 {
			keys := make([]string, 0, len(row.Missed))
			for _, m := range row.Missed {
				keys = append(keys, m.Key+" "+m.Date)
			}
			reasons = append(reasons, fmt.Sprintf("%d commitment(s) already past as of %s: %s", len(keys), s.AsOf, strings.Join(keys, ", ")))
		}
		if len(reasons) > 0 {
			// Ordering alone does not chase a site, but it is worth saying
			// once the site is already on the list.
			reasons = append(reasons, row.Ordering...)
			r.Chase = append(r.Chase, Chase{Site: site.Name, Liaison: site.Liaison, Reasons: reasons})
		}
		r.Sites = append(r.Sites, row)
	}

	for i, d := range deliverables {
		row := DeliverableReport{deliverable: d, FiledCount: len(filedPer[i]), SiteCount: len(s.Sites), Pending: []string{}}
		row.Pending = append(row.Pending, pendingPer[i]...)
		if len(filedPer[i]) > 0 {
			sorted := append([]string{}, filedPer[i]...)
			sort.Strings(sorted) // YYYY-MM-DD sorts lexically as it sorts by date.
			row.Earliest, row.Latest = sorted[0], sorted[len(sorted)-1]
		}
		r.Deliverables = append(r.Deliverables, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 111 &middot; Implementation schedule tracker</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 111 &middot; Implementation schedule tracker</h1>
<p>On 31 March 1971 Steve Crocker of UCLA wrote two pages headed <em>Pressure from the Chairman</em>. It is time, he said, to set serious schedules for the implementation of NCPs and Telnets. Every Network Liaison Contact was made responsible for preparing a schedule and informing <strong>John Heafner of Rand</strong>, who had agreed to monitor each site's progress and test its implementation &mdash; and who was thereby made responsible for prodding Host teams for the requisite schedule, software and documentation, for testing the advertised implementations, and for probing the reasons for unseemly delays. The note demands dates for seven things: an NCP per Document #1 as modified by RFC 107, a user-Telnet, a server-Telnet, documentation of how to connect and log in, documentation of how to get job numbers and passwords, documentation of the services on offer, and regular operation at advertised hours.</p>
<p>This tracker is the register the monitor would have kept. For each site it shows which of the seven have filed dates, <strong>which are missing entirely</strong> &mdash; the headline, since the note exists to extract schedules from sites that have not filed one &mdash; the latest date filed, and any date already behind the as-of date, which is a <strong>missed commitment rather than a plan</strong>. For each deliverable it shows how many sites have filed, the earliest and latest dates, and who has yet to file. It ends with a <strong>chase list</strong>: who to prod, and why, with the liaison to prod.</p>
<p><strong>A quirk of the published list:</strong> {{.SourceQuirk}}</p>
<p>Every date comes from the scenario's <code>as_of</code> and <code>target</code> fields, never from the clock, so this page is stable. <strong>The dates below are illustrative.</strong> RFC 111 asks for schedules and publishes none, so every row here is constructed to exercise the tracker; none of it is history.</p>
<p>As of <strong>{{.AsOf}}</strong>{{if .Target}}, against the chairman's target of <strong>{{.Target}}</strong>{{end}}: {{.Complete}} of {{len .Sites}} {{if eq (len .Sites) 1}}site{{else}}sites{{end}} complete &middot; {{.Unfiled}} with nothing filed &middot; {{.Missed}} missed commitment{{if ne .Missed 1}}s{{end}} &middot; {{.Questionable}} site{{if ne .Questionable 1}}s{{end}} with questionable ordering &middot; {{len .Chase}} on the chase list.</p>

<article><h2>The seven deliverables</h2>
<table><thead><tr><th scope="col">Key</th><th scope="col">Letter as published</th><th scope="col">Item</th><th scope="col">Filed</th><th scope="col">Earliest</th><th scope="col">Latest</th><th scope="col">Yet to file</th></tr></thead><tbody>
{{range .Deliverables}}<tr><td><code>{{.Key}}</code></td><td>{{.Label}}</td><td>{{.Text}}</td><td>{{.FiledCount}} of {{.SiteCount}}</td><td>{{if .Earliest}}{{.Earliest}}{{else}}&mdash;{{end}}</td><td>{{if .Latest}}{{.Latest}}{{else}}&mdash;{{end}}</td><td>{{range $i, $s := .Pending}}{{if $i}}, {{end}}{{$s}}{{else}}&mdash; none{{end}}</td></tr>
{{end}}</tbody></table></article>

<article><h2>Sites</h2>
<table><thead><tr><th scope="col">Site</th><th scope="col">Liaison</th><th scope="col">Filed</th><th scope="col">Missing</th><th scope="col">Latest filed</th><th scope="col">Findings</th></tr></thead><tbody>
{{range .Sites}}<tr><td>{{.Name}}</td><td>{{.Liaison}}</td><td>{{len .Filed}} of 7{{if .Complete}} &mdash; complete{{end}}{{if .NothingFiled}} &mdash; no schedule filed{{end}}</td><td>{{range $i, $m := .Missing}}{{if $i}}, {{end}}{{$m}}{{else}}&mdash; none{{end}}</td><td>{{if .Latest}}{{.Latest}}{{else}}&mdash;{{end}}</td><td>{{range .Missed}}<strong>Missed:</strong> {{.Key}} dated {{.Date}}<br>{{end}}{{range .BeyondTarget}}Beyond target: {{.Key}} dated {{.Date}}<br>{{end}}{{range .Ordering}}Questionable ordering: {{.}}<br>{{end}}{{if and (not .Missed) (not .BeyondTarget) (not .Ordering)}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
<p>A filed date equal to the as-of date counts as due that day, not missed. A date strictly before it is a missed commitment.</p></article>

<article><h2>Chase list for the monitor</h2>
<p>RFC 111 makes prodding Host teams somebody's job. These are the sites with unfiled deliverables or commitments already past, with the liaison to contact.</p>
<table><thead><tr><th scope="col">Site</th><th scope="col">Liaison</th><th scope="col">Why</th></tr></thead><tbody>
{{range .Chase}}<tr><td>{{.Site}}</td><td>{{.Liaison}}</td><td>{{range .Reasons}}{{.}}<br>{{end}}</td></tr>
{{else}}<tr><td colspan="3">Nothing to chase.</td></tr>{{end}}</tbody></table></article>

<article><h2>Questionable ordering</h2>
<p>A user-Telnet or server-Telnet dated before the NCP it runs over is reported as questionable, never as an error. <strong>RFC 111 states no ordering requirement at all</strong>; the dependency is this lab's inference from item (a) being the NCP both Telnets need, and a site may have good reasons for the dates it filed. Questionable ordering alone does not put a site on the chase list.</p></article>

<p>The tracker verifies nothing: it cannot tell a filed date from a met one, and RFC 111's own answer to that was to have John Heafner test the advertised implementations. RFC 111 updates RFC 107 and is updated by RFC 130. A sibling lab, <code>cmd/readiness101</code>, keeps the RFC 101 readiness register, a different question about the same sites. These are historical documents, not production protocol recommendations.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc111.txt">Official RFC 111</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
