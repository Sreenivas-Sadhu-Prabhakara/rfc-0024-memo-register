package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 67 carries Dave Walden's observation that separating the leader from the
// text of regular messages, and sending them as consecutive messages instead of
// one packed message, would eliminate all "marking" problems: the text then
// starts on a word boundary no matter what the word lengths of the machines
// involved. Crowther records that BBN tentatively plans to implement it, that
// the change "will involve Host program changes, and that the new release must
// be scheduled to coincide with those changes", and that BBN proposes
// "providing modified Host spec text along with a one week notice of the new
// release".
//
// This lab computes that release gate. Given the day the notice went out, the
// day the new IMP release is scheduled for, and the readiness of every Host on
// the roster, may the release go ahead?
//
// Days are plain integers on a logical calendar supplied entirely by the input.
// Nothing here reads the system clock, so every run is reproducible.

// noticeDays is the one week notice RFC 67 proposes, in logical days.
const noticeDays = 7

// ready is the preserved gate: a full week of elapsed notice and every listed
// Host ready. An empty roster is not ready, because no Host program change has
// been confirmed. Dates that run backwards are an error, not a false answer.
func ready(notice, release int, hostReady []bool) (bool, error) {
	if notice < 0 || release < notice {
		return false, fmt.Errorf("invalid dates")
	}
	if release-notice < noticeDays || len(hostReady) == 0 {
		return false, nil
	}
	for _, v := range hostReady {
		if !v {
			return false, nil
		}
	}
	return true, nil
}

// Host is one Host on the roster and whether its program change is done.
type Host struct {
	Name  string `json:"host"`
	Ready bool   `json:"ready"`
}

// Case is one proposed IMP release: when the notice went out, when the release
// is scheduled, and the Hosts whose programs must change with it.
type Case struct {
	Name       string `json:"name"`
	NoticeDay  int    `json:"notice_day"`
	ReleaseDay int    `json:"release_day"`
	Hosts      []Host `json:"hosts"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

type Result struct {
	Name         string `json:"name"`
	NoticeDay    int    `json:"notice_day"`
	ReleaseDay   int    `json:"release_day"`
	NoticeGiven  int    `json:"notice_days_given"`
	NoticeEnough bool   `json:"notice_sufficient"`
	Hosts        []Host `json:"hosts"`
	HostsTotal   int    `json:"hosts_total"`
	HostsReady   int    `json:"hosts_ready"`
	// Release is the preserved gate's answer.
	Release bool   `json:"release_may_proceed"`
	Reason  string `json:"reason"`
	Error   string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// checkHosts rejects a roster the gate cannot read sensibly.
func checkHosts(hosts []Host) error {
	if len(hosts) > 100 {
		return fmt.Errorf("maximum 100 Hosts")
	}
	seen := map[string]bool{}
	for i, h := range hosts {
		if h.Name == "" || strings.TrimSpace(h.Name) != h.Name || len(h.Name) > 100 {
			return fmt.Errorf("Host %d has a blank, untrimmed or over-long name", i+1)
		}
		if seen[h.Name] {
			return fmt.Errorf("Host %d repeats the name %q", i+1, h.Name)
		}
		seen[h.Name] = true
	}
	return nil
}

// reason names, in RFC 67's own terms, what the gate decided on.
func reason(c Case) string {
	var held []string
	if given := c.ReleaseDay - c.NoticeDay; given < noticeDays {
		held = append(held, fmt.Sprintf("the notice ran %d day(s), short of the one week notice RFC 67 proposes", given))
	}
	if len(c.Hosts) == 0 {
		held = append(held, "no Host is listed, so no Host program change has been confirmed")
	}
	var late []string
	for _, h := range c.Hosts {
		if !h.Ready {
			late = append(late, h.Name)
		}
	}
	if len(late) > 0 {
		held = append(held, "Host program changes are still outstanding at "+strings.Join(late, ", "))
	}
	if len(held) == 0 {
		return "a full week of notice and every listed Host ready, so the release can be scheduled to coincide with the Host changes"
	}
	return strings.Join(held, "; ") + ", so the release is held"
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if c.Name == "" || strings.TrimSpace(c.Name) != c.Name || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true

		row := Result{Name: c.Name, NoticeDay: c.NoticeDay, ReleaseDay: c.ReleaseDay, Hosts: c.Hosts, HostsTotal: len(c.Hosts)}
		if row.Hosts == nil {
			row.Hosts = []Host{}
		}
		for _, h := range c.Hosts {
			if h.Ready {
				row.HostsReady++
			}
		}
		// A rejected case is reported in place rather than failing the run, so
		// the committed sample can show what the validation refuses.
		flags := make([]bool, len(c.Hosts))
		for j, h := range c.Hosts {
			flags[j] = h.Ready
		}
		if err := checkHosts(c.Hosts); err != nil {
			row.Error = err.Error()
			row.Reason = "rejected before the gate was evaluated"
		} else if ok, err := ready(c.NoticeDay, c.ReleaseDay, flags); err != nil {
			row.Error = fmt.Sprintf("notice day %d and release day %d: %v", c.NoticeDay, c.ReleaseDay, err)
			row.Reason = "rejected before the gate was evaluated"
		} else {
			row.NoticeGiven = c.ReleaseDay - c.NoticeDay
			row.NoticeEnough = row.NoticeGiven >= noticeDays
			row.Release = ok
			row.Reason = reason(c)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 67 &middot; One week notice and the Host readiness gate</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 67 &middot; One week notice and the Host readiness gate</h1>
<p>RFC 67 carries an observation Dave Walden made before he left for Norway: a simple change to the Host/IMP specifications would eliminate all &ldquo;marking&rdquo; problems. Separate the leader from the text of a regular message and send them as two consecutive messages instead of one packed message, in both directions, and the text then starts on a word boundary no matter what the word lengths of the machines involved. Crowther reports that BBN could see no disadvantages, that Host reactions ranged from neutral to wildly enthusiastic, and that BBN tentatively planned to implement it.</p>
<p>The note also states the coordination problem that comes with it. The change &ldquo;will involve Host program changes, and &hellip; the new release must be scheduled to coincide with those changes&rdquo;, so BBN proposed sending modified Host spec text &ldquo;along with a one week notice of the new release&rdquo;. This lab computes that release gate. Each case below gives the day the notice went out, the day the new IMP release is scheduled for, and every Host whose program must change with it. The release may proceed only when a full week of notice has elapsed and every listed Host is ready. Days are plain integers on a logical calendar taken from the input; nothing reads a system clock, so the figures below are reproducible.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Notice day {{.NoticeDay}} &middot; release day {{.ReleaseDay}} &middot; {{if .Error}}notice elapsed: &mdash;{{else}}notice elapsed: {{.NoticeGiven}} day(s), {{if .NoticeEnough}}a full week{{else}}short of a week{{end}}{{end}} &middot; Hosts ready: {{.HostsReady}} of {{.HostsTotal}}</p>
<p><strong>{{if .Error}}Rejected: {{.Error}}{{else if .Release}}Release may proceed{{else}}Release held{{end}}</strong></p>
<p>{{.Reason}}</p>
{{if .Hosts}}<table>
<thead><tr><th scope="col">Host</th><th scope="col">Host program change</th></tr></thead>
<tbody>
{{range .Hosts}}<tr><td><code>{{.Name}}</code></td><td>{{if .Ready}}ready{{else}}outstanding{{end}}</td></tr>
{{end}}</tbody>
</table>{{else}}<p>No Host is listed on this roster.</p>{{end}}
</article>
{{end}}
<p>An all-Hosts-ready rule is deliberately strict: one unready Host holds the whole release, because the leader-and-text split is not backwards compatible with a Host that still expects one packed message. A roster with no Hosts on it is treated as not ready rather than as trivially ready, since nothing has been confirmed. Neither rule appears in the note; both are modelling choices.</p>
<p>This is a release-coordination exercise inspired by a 1970 design note, not a protocol. It does not implement the leader-and-text split itself, carries no Host/IMP message format, no word-boundary arithmetic and no deployment machinery, and its logical day counter is not a calendar: there are no weekends, time zones or notice-delivery delays. An educational model of a historical document, not standards compliance or a production release-policy recommendation.</p>
<p>Static saved Go output, not a live backend. <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
