package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

// Every instant comes from the input; nothing reads the system clock.
const (
	stampLayout = "2006-01-02T15:04"
	dateLayout  = "2006-01-02"
	maxNights   = 60
)

type Window struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type Session struct {
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type Attendee struct {
	Name        string   `json:"name"`
	Arrival     string   `json:"arrival"`
	Departure   string   `json:"departure"`
	Nights      int      `json:"nights"`
	CentralDesk bool     `json:"central_desk"`
	ExpectedAt  []string `json:"expected_at"`
}

type Scenario struct {
	Venue     string     `json:"venue"`
	Booking   Window     `json:"booking"`
	Sessions  []Session  `json:"sessions"`
	Attendees []Attendee `json:"attendees"`
}

type Fit struct {
	Name         string `json:"name"`
	Start        string `json:"start"`
	End          string `json:"end"`
	Minutes      int    `json:"minutes"`
	Inside       bool   `json:"inside_window"`
	MinutesEarly int    `json:"minutes_before_window"`
	MinutesOver  int    `json:"minutes_past_window"`
}

type Collision struct {
	First   string `json:"first"`
	Second  string `json:"second"`
	Minutes int    `json:"overlap_minutes"`
}

type Usage struct {
	WindowMinutes    int     `json:"window_minutes"`
	ScheduledMinutes int     `json:"scheduled_minutes"`
	IdleMinutes      int     `json:"idle_minutes"`
	RawPercent       float64 `json:"raw_percent"`
}

type Miss struct {
	Attendee string `json:"attendee"`
	Session  string `json:"session"`
	Reason   string `json:"reason"`
}

type Night struct {
	Date      string `json:"date"`
	Occupancy int    `json:"occupancy"`
	Busiest   bool   `json:"busiest"`
}

type Report struct {
	Venue         string      `json:"venue"`
	Booking       Window      `json:"booking"`
	Sessions      []Fit       `json:"sessions"`
	Outside       int         `json:"sessions_outside_window"`
	Collisions    []Collision `json:"collisions"`
	Usage         Usage       `json:"window_utilisation"`
	Misses        []Miss      `json:"uncovered_expectations"`
	Central       int         `json:"booked_centrally"`
	Independent   int         `json:"booked_independently"`
	Nights        []Night     `json:"nights"`
	PeakNight     string      `json:"busiest_night"`
	PeakOccupancy int         `json:"busiest_night_occupancy"`
}

func (u Usage) PercentText() string { return fmt.Sprintf("%.1f", u.RawPercent) }

func stamp(value, what string) (time.Time, error) {
	t, err := time.Parse(stampLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s %q is not a YYYY-MM-DDTHH:MM timestamp", what, value)
	}
	return t, nil
}

func day(value, what string) (time.Time, error) {
	t, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s %q is not a YYYY-MM-DD date", what, value)
	}
	return t, nil
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func minutes(d time.Duration) int { return int(d / time.Minute) }

type span struct {
	name  string
	start time.Time
	end   time.Time
}

func plan(s Scenario) (Report, error) {
	start, err := stamp(s.Booking.Start, "booking start")
	if err != nil {
		return Report{}, err
	}
	end, err := stamp(s.Booking.End, "booking end")
	if err != nil {
		return Report{}, err
	}
	if !end.After(start) {
		return Report{}, fmt.Errorf("booking end %s is not after its start %s", s.Booking.End, s.Booking.Start)
	}
	if len(s.Sessions) == 0 {
		return Report{}, fmt.Errorf("no sessions: give at least one session to place in the booked window")
	}
	if len(s.Sessions) > 50 {
		return Report{}, fmt.Errorf("%d sessions exceeds the limit of 50", len(s.Sessions))
	}
	if len(s.Attendees) > 200 {
		return Report{}, fmt.Errorf("%d attendees exceeds the limit of 200", len(s.Attendees))
	}

	r := Report{
		Venue:      s.Venue,
		Booking:    s.Booking,
		Sessions:   []Fit{},
		Collisions: []Collision{},
		Misses:     []Miss{},
		Nights:     []Night{},
	}
	spans := make([]span, 0, len(s.Sessions))
	byName := map[string]span{}
	for i, sess := range s.Sessions {
		if strings.TrimSpace(sess.Name) == "" {
			return Report{}, fmt.Errorf("session %d has a blank name", i+1)
		}
		if _, seen := byName[sess.Name]; seen {
			return Report{}, fmt.Errorf("session name %q appears twice; names identify sessions", sess.Name)
		}
		a, err := stamp(sess.Start, fmt.Sprintf("session %q start", sess.Name))
		if err != nil {
			return Report{}, err
		}
		b, err := stamp(sess.End, fmt.Sprintf("session %q end", sess.Name))
		if err != nil {
			return Report{}, err
		}
		if !b.After(a) {
			return Report{}, fmt.Errorf("session %q ends %s, which is not after its start %s", sess.Name, sess.End, sess.Start)
		}
		sp := span{sess.Name, a, b}
		spans = append(spans, sp)
		byName[sess.Name] = sp

		fit := Fit{Name: sess.Name, Start: sess.Start, End: sess.End, Minutes: minutes(b.Sub(a))}
		if a.Before(start) {
			fit.MinutesEarly = minutes(start.Sub(a))
		}
		if b.After(end) {
			fit.MinutesOver = minutes(b.Sub(end))
		}
		fit.Inside = fit.MinutesEarly == 0 && fit.MinutesOver == 0
		if !fit.Inside {
			r.Outside++
		}
		r.Sessions = append(r.Sessions, fit)
	}

	// Half-open intervals: sessions touching end-to-start do not collide.
	for i := 0; i < len(spans); i++ {
		for j := i + 1; j < len(spans); j++ {
			from, to := spans[i].start, spans[i].end
			if spans[j].start.After(from) {
				from = spans[j].start
			}
			if spans[j].end.Before(to) {
				to = spans[j].end
			}
			if to.After(from) {
				r.Collisions = append(r.Collisions, Collision{spans[i].name, spans[j].name, minutes(to.Sub(from))})
			}
		}
	}

	r.Usage = utilisation(spans, start, end)

	// Every night the window spans is listed, even one nobody books.
	nights := map[string]int{}
	for d := midnight(start); d.Before(midnight(end)); d = d.AddDate(0, 0, 1) {
		nights[d.Format(dateLayout)] = 0
	}
	for i, a := range s.Attendees {
		if strings.TrimSpace(a.Name) == "" {
			return Report{}, fmt.Errorf("attendee %d has a blank name", i+1)
		}
		arrival, err := day(a.Arrival, fmt.Sprintf("attendee %q arrival", a.Name))
		if err != nil {
			return Report{}, err
		}
		departure, err := day(a.Departure, fmt.Sprintf("attendee %q departure", a.Name))
		if err != nil {
			return Report{}, err
		}
		if departure.Before(arrival) {
			return Report{}, fmt.Errorf("attendee %q departs %s, before arriving %s", a.Name, a.Departure, a.Arrival)
		}
		stay := int(departure.Sub(arrival) / (24 * time.Hour))
		if stay != a.Nights {
			return Report{}, fmt.Errorf("attendee %q requests %d nights but %s to %s is %d", a.Name, a.Nights, a.Arrival, a.Departure, stay)
		}
		if stay > maxNights {
			return Report{}, fmt.Errorf("attendee %q stays %d nights, over the %d-night limit", a.Name, stay, maxNights)
		}
		if a.CentralDesk {
			r.Central++
		} else {
			r.Independent++
		}
		// Present from the start of the arrival date to the end of the departure date.
		from, to := arrival, departure.AddDate(0, 0, 1)
		for _, want := range a.ExpectedAt {
			sess, ok := byName[want]
			if !ok {
				return Report{}, fmt.Errorf("attendee %q is expected at %q, which is not a session in this scenario", a.Name, want)
			}
			var why []string
			if sess.start.Before(from) {
				why = append(why, fmt.Sprintf("arrives %s, after the session starts %s", a.Arrival, sess.start.Format(stampLayout)))
			}
			if sess.end.After(to) {
				why = append(why, fmt.Sprintf("departs %s, before the session ends %s", a.Departure, sess.end.Format(stampLayout)))
			}
			if why != nil {
				r.Misses = append(r.Misses, Miss{a.Name, want, strings.Join(why, "; ")})
			}
		}
		// The night of arrival counts; the departure night does not.
		for d := arrival; d.Before(departure); d = d.AddDate(0, 0, 1) {
			nights[d.Format(dateLayout)]++
		}
	}

	dates := make([]string, 0, len(nights))
	for d := range nights {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	for _, d := range dates {
		if nights[d] > r.PeakOccupancy {
			r.PeakOccupancy, r.PeakNight = nights[d], d
		}
	}
	for _, d := range dates {
		r.Nights = append(r.Nights, Night{Date: d, Occupancy: nights[d], Busiest: d == r.PeakNight})
	}
	return r, nil
}

// utilisation measures the union of the sessions clipped to the booked window, so
// overlapping sessions and time outside the window are never counted twice.
func utilisation(spans []span, start, end time.Time) Usage {
	clipped := make([][2]time.Time, 0, len(spans))
	for _, sp := range spans {
		a, b := sp.start, sp.end
		if a.Before(start) {
			a = start
		}
		if b.After(end) {
			b = end
		}
		if b.After(a) {
			clipped = append(clipped, [2]time.Time{a, b})
		}
	}
	sort.Slice(clipped, func(i, j int) bool { return clipped[i][0].Before(clipped[j][0]) })
	used := 0
	for i := 0; i < len(clipped); {
		a, b := clipped[i][0], clipped[i][1]
		i++
		for i < len(clipped) && !clipped[i][0].After(b) {
			if clipped[i][1].After(b) {
				b = clipped[i][1]
			}
			i++
		}
		used += minutes(b.Sub(a))
	}
	total := minutes(end.Sub(start))
	u := Usage{WindowMinutes: total, ScheduledMinutes: used, IdleMinutes: total - used}
	if total > 0 {
		u.RawPercent = float64(used) * 100 / float64(total)
	}
	return u
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 99 &middot; Network meeting room window and reservation planner</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{background:#fdecec}.peak{background:#eef7ec}</style>
<h1>RFC 99 &middot; Network meeting room window and reservation planner</h1>
<p>On 22 February 1971 P. Karp of MITRE announced the next Network Working Group meeting, in Atlantic City, New Jersey, coincident with the SJCC. The Wicker Room of the Dennis Hotel was reserved from Sunday 16 May at 8:00 pm through Thursday 20 May at 6:00 pm &mdash; one continuous booking, not a set of day bookings. A block of hotel rooms could not be reserved, so MITRE handled reservations centrally in order to place everyone in the same hotel, and prospective attendees were asked to contact Karp's secretary.</p>
<p>Two administrative facts fall out of that: one room is held for one continuous window, and one desk knows who is staying where. This planner checks both. It asks whether each session fits inside the held window, which sessions collide in the single room, how much of the window is actually scheduled, whether each attendee's hotel stay covers the sessions they are expected at, how many attendees came through the central desk rather than booking independently, and how many beds each night of the meeting needs.</p>
<p><strong>Only the window, the venue and the central-reservation arrangement come from RFC 99.</strong> The announcement lists no sessions and no attendees, so every session and every person below is illustrative, invented for this lab. <strong>RFC 99 is updated by RFC 116.</strong></p>

<h2>Booked window</h2>
<p>{{.Venue}}</p>
<p><code>{{.Booking.Start}}</code> through <code>{{.Booking.End}}</code>, read as plain UTC timestamps from the input. No system clock is consulted, so this page is the same every time it is generated.</p>

<h2>Session fit</h2>
<p>A session is held only if it falls entirely inside the booked window. {{if .Outside}}<strong>{{.Outside}} session(s) fall outside it &mdash; the room is simply not held then.</strong>{{else}}Every session falls inside the window.{{end}}</p>
<table><thead><tr><th scope="col">Session</th><th scope="col">Start</th><th scope="col">End</th><th scope="col">Minutes</th><th scope="col">Fit</th></tr></thead><tbody>
{{range .Sessions}}<tr{{if not .Inside}} class="bad"{{end}}><td>{{.Name}}</td><td>{{.Start}}</td><td>{{.End}}</td><td>{{.Minutes}}</td><td>{{if .Inside}}inside the window{{else}}{{if .MinutesEarly}}starts {{.MinutesEarly}} min before the window{{end}}{{if and .MinutesEarly .MinutesOver}}; {{end}}{{if .MinutesOver}}over-runs the window by {{.MinutesOver}} min{{end}}{{end}}</td></tr>
{{end}}</tbody></table>

<h2>Session overlaps</h2>
<p>One room cannot host two sessions at once. Boundaries are half-open: a session that ends exactly when the next begins is not a collision, and each colliding pair is listed once.</p>
{{if .Collisions}}<table><thead><tr><th scope="col">Session</th><th scope="col">Collides with</th><th scope="col">Overlap (min)</th></tr></thead><tbody>
{{range .Collisions}}<tr class="bad"><td>{{.First}}</td><td>{{.Second}}</td><td>{{.Minutes}}</td></tr>
{{end}}</tbody></table>{{else}}<p>No two sessions collide.</p>{{end}}

<h2>Window utilisation</h2>
<p>The window holds {{.Usage.WindowMinutes}} minutes. {{.Usage.ScheduledMinutes}} minutes are scheduled (sessions clipped to the window and merged, so overlaps are not double-counted), leaving {{.Usage.IdleMinutes}} minutes idle.</p>
<p>That is {{.Usage.PercentText}}% of the raw span, and <strong>the raw percentage is not a meaningful measure of how well the room is used</strong>: the window runs continuously from a Sunday evening to a Thursday evening, so it spans four nights during which nothing could plausibly be scheduled. Read the idle figure as mostly overnight and meal time, not as waste.</p>

<h2>Reservations</h2>
<p>{{.Central}} attendee(s) booked through the central desk; {{.Independent}} booked independently. Central handling is the whole point of the announcement &mdash; with no room block, it is the only thing keeping the group in one hotel, so every independent booking is a person who may end up elsewhere.</p>
<h3>Stays that do not cover an expected session</h3>
{{if .Misses}}<table><thead><tr><th scope="col">Attendee</th><th scope="col">Session</th><th scope="col">Why not covered</th></tr></thead><tbody>
{{range .Misses}}<tr class="bad"><td>{{.Attendee}}</td><td>{{.Session}}</td><td>{{.Reason}}</td></tr>
{{end}}</tbody></table>{{else}}<p>Every attendee's stay covers each session they are expected at.</p>{{end}}
<h3>Per-night occupancy</h3>
<p>A stay occupies the night of arrival and does not occupy the departure night, so a stay of <em>n</em> nights fills the nights dated arrival through departure minus one. Busiest night: {{if .PeakNight}}<strong>{{.PeakNight}}</strong> with {{.PeakOccupancy}} attendee(s).{{else}}none &mdash; no attendee stays overnight.{{end}}</p>
<table><thead><tr><th scope="col">Night of</th><th scope="col">Attendees</th></tr></thead><tbody>
{{range .Nights}}<tr{{if .Busiest}} class="peak"{{end}}><td>{{.Date}}</td><td>{{.Occupancy}}</td></tr>
{{end}}</tbody></table>

<p>All date and time arithmetic is pure: every timestamp is parsed from the input as UTC, nothing is read from the clock, and the same input always produces this same page. This is an educational administrative exercise built from a one-page meeting announcement, not a historical record of the May 1971 meeting and not a production booking system.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc99.txt">Official RFC 99</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p></html>
`))
