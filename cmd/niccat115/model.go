package main

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"
)

// The one policy sentence this lab exists to record, from RFC 115.
const policyOutcome = "presumed not to apply to NIC handling"

const policyNote = "RFC 115: any statement carried by a submitted document that seems to imply a limitation on distribution, quotation or citation is presumed not to apply to its handling by the Network Information Center. The register records the notice verbatim and records that outcome. It enforces nothing."

const orderNote = "Expected, not a defect. RFC 115: the serial number has no intrinsic meaning, not even necessarily an indication of sequence of issue. These pairs are excluded from the register defect count."

const gapNote = "Unassigned or unknown, not missing documents. A NIC number this register does not hold may never have been assigned, or may belong to an item outside this catalogue; the numbers carry no meaning."

var kinds = map[string]bool{"rfc": true, "report": true, "memo": true, "article": true, "letter": true}

type Item struct {
	ID     string `json:"id"`
	NIC    *int   `json:"nic"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	RFC    *int   `json:"rfc"`
	Issued string `json:"issued"`
	Notice string `json:"notice"`
}

type Scenario struct {
	AsOf  string `json:"as_of"`
	Items []Item `json:"items"`
}

type Row struct {
	NIC     *int   `json:"nic"`
	NICText string `json:"nic_text"`
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	RFC     *int   `json:"rfc,omitempty"`
	Issued  string `json:"issued"`
	Notice  string `json:"notice,omitempty"`
	Outcome string `json:"policy_outcome,omitempty"`
}

type Duplicate struct {
	NIC    int      `json:"nic"`
	IDs    []string `json:"ids"`
	Titles []string `json:"titles"`
}

type Clash struct {
	RFC    int      `json:"rfc"`
	IDs    []string `json:"ids"`
	Titles []string `json:"titles"`
}

type Limited struct {
	NICText string `json:"nic"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Notice  string `json:"notice"`
	Outcome string `json:"policy_outcome"`
}

type Pair struct {
	LowerNIC     int    `json:"lower_nic"`
	LowerTitle   string `json:"lower_title"`
	LowerIssued  string `json:"lower_issued"`
	HigherNIC    int    `json:"higher_nic"`
	HigherTitle  string `json:"higher_title"`
	HigherIssued string `json:"higher_issued"`
}

type Gap struct {
	From  int `json:"from"`
	To    int `json:"to"`
	Count int `json:"count"`
}

type KindCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type Report struct {
	AsOf            string      `json:"as_of,omitempty"`
	Items           int         `json:"items"`
	Register        []Row       `json:"register"`
	DuplicateNIC    []Duplicate `json:"duplicate_nic_numbers"`
	Unnumbered      []Row       `json:"items_without_a_nic_number"`
	RFCClashes      []Clash     `json:"rfc_number_clashes"`
	Defects         int         `json:"register_defects"`
	Limitations     []Limited   `json:"limitation_notices"`
	PolicyNote      string      `json:"policy_note"`
	OutOfOrder      []Pair      `json:"out_of_issue_order"`
	OutOfOrderCount int         `json:"out_of_issue_order_count"`
	OutOfOrderNote  string      `json:"out_of_issue_order_note"`
	ByKind          []KindCount `json:"items_by_kind"`
	LowNIC          *int        `json:"lowest_nic,omitempty"`
	HighNIC         *int        `json:"highest_nic,omitempty"`
	Gaps            []Gap       `json:"nic_number_gaps"`
	GapCount        int         `json:"nic_numbers_unassigned_or_unknown"`
	GapNote         string      `json:"nic_number_gap_note"`
}

func plan(s Scenario) (Report, error) {
	if len(s.Items) < 1 {
		return Report{}, fmt.Errorf("expected at least one catalogued item")
	}
	if len(s.Items) > 500 {
		return Report{}, fmt.Errorf("expected at most 500 catalogued items, got %d", len(s.Items))
	}
	asOf := ""
	if strings.TrimSpace(s.AsOf) != "" {
		if _, err := time.Parse("2006-01-02", s.AsOf); err != nil {
			return Report{}, fmt.Errorf("as_of %q is not a YYYY-MM-DD date", s.AsOf)
		}
		asOf = s.AsOf
	}

	rows := make([]Row, 0, len(s.Items))
	issued := make([]time.Time, 0, len(s.Items))
	seen := map[string]bool{}
	for _, it := range s.Items {
		if strings.TrimSpace(it.ID) == "" {
			return Report{}, fmt.Errorf("every item needs a non-blank identifier")
		}
		if seen[it.ID] {
			return Report{}, fmt.Errorf("duplicate item identifier %q", it.ID)
		}
		seen[it.ID] = true
		if strings.TrimSpace(it.Title) == "" {
			return Report{}, fmt.Errorf("item %q has a blank title", it.ID)
		}
		if !kinds[it.Kind] {
			return Report{}, fmt.Errorf("item %q has kind %q, not one of rfc, report, memo, article, letter", it.ID, it.Kind)
		}
		if it.NIC != nil && *it.NIC <= 0 {
			return Report{}, fmt.Errorf("item %q has NIC number %d; a NIC number must be positive (omit it when none is assigned)", it.ID, *it.NIC)
		}
		if it.RFC != nil && *it.RFC <= 0 {
			return Report{}, fmt.Errorf("item %q has RFC number %d; an RFC number must be positive where given", it.ID, *it.RFC)
		}
		when, err := time.Parse("2006-01-02", it.Issued)
		if err != nil {
			return Report{}, fmt.Errorf("item %q has issue date %q, not a YYYY-MM-DD date", it.ID, it.Issued)
		}
		row := Row{NIC: it.NIC, NICText: "unassigned", ID: it.ID, Kind: it.Kind, Title: it.Title, RFC: it.RFC, Issued: it.Issued}
		if it.NIC != nil {
			row.NICText = fmt.Sprint(*it.NIC)
		}
		if strings.TrimSpace(it.Notice) != "" {
			row.Notice = it.Notice
			row.Outcome = policyOutcome
		}
		rows = append(rows, row)
		issued = append(issued, when)
	}

	// Numeric filing order, RFC 115's stated use for the number; unassigned last.
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		x, y := rows[order[a]], rows[order[b]]
		switch {
		case x.NIC == nil && y.NIC == nil:
			return x.ID < y.ID
		case x.NIC == nil:
			return false
		case y.NIC == nil:
			return true
		case *x.NIC != *y.NIC:
			return *x.NIC < *y.NIC
		}
		return x.ID < y.ID
	})

	r := Report{
		AsOf:           asOf,
		Items:          len(rows),
		Register:       []Row{},
		DuplicateNIC:   []Duplicate{},
		Unnumbered:     []Row{},
		RFCClashes:     []Clash{},
		Limitations:    []Limited{},
		PolicyNote:     policyNote,
		OutOfOrder:     []Pair{},
		OutOfOrderNote: orderNote,
		ByKind:         []KindCount{},
		Gaps:           []Gap{},
		GapNote:        gapNote,
	}
	byKind := map[string]int{}
	byNIC := map[int][]Row{}
	byRFC := map[int][]Row{}
	var numbered []Row
	var numberedIssued []time.Time
	for _, i := range order {
		row := rows[i]
		r.Register = append(r.Register, row)
		byKind[row.Kind]++
		if row.Notice != "" {
			r.Limitations = append(r.Limitations, Limited{NICText: row.NICText, ID: row.ID, Title: row.Title, Notice: row.Notice, Outcome: row.Outcome})
		}
		if row.RFC != nil {
			byRFC[*row.RFC] = append(byRFC[*row.RFC], row)
		}
		if row.NIC == nil {
			r.Unnumbered = append(r.Unnumbered, row)
			continue
		}
		byNIC[*row.NIC] = append(byNIC[*row.NIC], row)
		numbered = append(numbered, row)
		numberedIssued = append(numberedIssued, issued[i])
	}

	for nic, group := range byNIC {
		if len(group) < 2 {
			continue
		}
		d := Duplicate{NIC: nic}
		for _, row := range group {
			d.IDs = append(d.IDs, row.ID)
			d.Titles = append(d.Titles, row.Title)
		}
		r.DuplicateNIC = append(r.DuplicateNIC, d)
	}
	sort.Slice(r.DuplicateNIC, func(a, b int) bool { return r.DuplicateNIC[a].NIC < r.DuplicateNIC[b].NIC })

	for rfc, group := range byRFC {
		if len(group) < 2 {
			continue
		}
		c := Clash{RFC: rfc}
		for _, row := range group {
			c.IDs = append(c.IDs, row.ID)
			c.Titles = append(c.Titles, row.Title)
		}
		r.RFCClashes = append(r.RFCClashes, c)
	}
	sort.Slice(r.RFCClashes, func(a, b int) bool { return r.RFCClashes[a].RFC < r.RFCClashes[b].RFC })

	r.Defects = len(r.DuplicateNIC) + len(r.Unnumbered) + len(r.RFCClashes)

	for i := 1; i < len(numbered); i++ {
		if numberedIssued[i].Before(numberedIssued[i-1]) {
			r.OutOfOrder = append(r.OutOfOrder, Pair{
				LowerNIC: *numbered[i-1].NIC, LowerTitle: numbered[i-1].Title, LowerIssued: numbered[i-1].Issued,
				HigherNIC: *numbered[i].NIC, HigherTitle: numbered[i].Title, HigherIssued: numbered[i].Issued,
			})
		}
	}
	r.OutOfOrderCount = len(r.OutOfOrder)

	for kind, n := range byKind {
		r.ByKind = append(r.ByKind, KindCount{Kind: kind, Count: n})
	}
	sort.Slice(r.ByKind, func(a, b int) bool { return r.ByKind[a].Kind < r.ByKind[b].Kind })

	if len(numbered) > 0 {
		low, high := *numbered[0].NIC, *numbered[len(numbered)-1].NIC
		r.LowNIC, r.HighNIC = &low, &high
		held := map[int]bool{}
		for n := range byNIC {
			held[n] = true
		}
		for n := low; n <= high; n++ {
			if held[n] {
				continue
			}
			end := n
			for end+1 <= high && !held[end+1] {
				end++
			}
			r.Gaps = append(r.Gaps, Gap{From: n, To: end, Count: end - n + 1})
			r.GapCount += end - n + 1
			n = end
		}
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 115 &middot; NIC document register and policy checker</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}blockquote{background:white;border-left:4px solid #075fa3;margin:.5rem 0;padding:.6rem 1rem}</style>
<h1>RFC 115 &middot; NIC document register and policy checker</h1>
<p>Watson and North, Stanford Research Institute, 16 April 1971 (NIC 5822). The Network Information Center recorded the existence of RFCs, manuals, reports, network memos, journal articles and letters, and tagged each with a serial <strong>NIC number</strong>.</p>
<p><strong>What a NIC number is.</strong> RFC 115 states that the serial number &ldquo;has no intrinsic meaning, not even necessarily an indication of sequence of issue&rdquo;. It is a unique identifier, used to refer to an item in later communication, to index it, and to file documents numerically. Two consequences run through this report. A number that is not unique is the one fatal defect, because uniqueness is the whole of the number's job. A number that is out of issue order, or a number nobody has used, is not a defect at all, because order and continuity were never promised.</p>
<p><strong>The distribution-limitation policy.</strong> All information handled by the NIC was available to any Network participant, and everything the NIC generated was unclassified and without distribution limitation except as dictated by staff and budget size. Anything sent to the NIC was presumed unclassified and without distribution limitation too, and &mdash; the sentence this lab records &mdash; any statement carried by a submitted document that seems to imply a limitation on distribution, quotation or citation is presumed not to apply to its handling by the NIC. The register below shows such a notice verbatim and shows the policy outcome beside it. It records; it enforces nothing.</p>
<p>Items: {{.Items}} &middot; Register defects: {{.Defects}}{{if .AsOf}} &middot; As of: {{.AsOf}}{{end}}{{if .LowNIC}} &middot; NIC numbers in use: {{.LowNIC}}&ndash;{{.HighNIC}}{{end}}</p>

<article><h2>Register, in numeric filing order</h2>
<table><thead><tr><th>NIC</th><th>Kind</th><th>RFC</th><th>Issued</th><th>Title</th><th>Identifier</th></tr></thead><tbody>
{{range .Register}}<tr><td>{{.NICText}}</td><td>{{.Kind}}</td><td>{{if .RFC}}{{.RFC}}{{else}}&mdash;{{end}}</td><td>{{.Issued}}</td><td>{{.Title}}{{if .Notice}} <em>(carries a limitation notice)</em>{{end}}</td><td>{{.ID}}</td></tr>{{end}}</tbody></table></article>

<article><h2>Distribution-limitation notices</h2>
{{if .Limitations}}{{range .Limitations}}<p>NIC {{.NICText}} &middot; {{.Title}} ({{.ID}})</p>
<blockquote>{{.Notice}}</blockquote>
<p>Policy outcome: <strong>{{.Outcome}}</strong>.</p>{{end}}{{else}}<p>No catalogued item carries a limitation notice.</p>{{end}}
<p>{{.PolicyNote}}</p></article>

<article><h2>Register integrity</h2>
<p>Duplicate NIC numbers: {{len .DuplicateNIC}} &middot; Items with no NIC number: {{len .Unnumbered}} &middot; RFC numbers claimed twice: {{len .RFCClashes}} &middot; Total register defects: {{.Defects}}</p>
{{if .DuplicateNIC}}<table><thead><tr><th>NIC</th><th>Items sharing it</th></tr></thead><tbody>
{{range .DuplicateNIC}}<tr><td>{{.NIC}}</td><td>{{range $i, $t := .Titles}}{{if $i}}; {{end}}{{$t}}{{end}}</td></tr>{{end}}</tbody></table>
<p>A unique identifier that is not unique is the one fatal defect in this register: every later reference to that number is ambiguous.</p>{{else}}<p>Every NIC number in the register identifies exactly one item.</p>{{end}}
{{if .Unnumbered}}<p>Awaiting a NIC number: {{range $i, $row := .Unnumbered}}{{if $i}}; {{end}}{{$row.Title}} ({{$row.ID}}){{end}}. RFC 115 notes that a preassigned NIC number is desirable and could be obtained by calling the NIC.</p>{{end}}
{{if .RFCClashes}}<table><thead><tr><th>RFC</th><th>Items claiming it</th></tr></thead><tbody>
{{range .RFCClashes}}<tr><td>{{.RFC}}</td><td>{{range $i, $t := .Titles}}{{if $i}}; {{end}}{{$t}}{{end}}</td></tr>{{end}}</tbody></table>{{end}}</article>

<article><h2>Sequence independence</h2>
<p>Adjacent pairs out of issue order by NIC number: {{.OutOfOrderCount}}.</p>
{{if .OutOfOrder}}<table><thead><tr><th>Lower NIC</th><th>Issued</th><th>Higher NIC</th><th>Issued</th></tr></thead><tbody>
{{range .OutOfOrder}}<tr><td>{{.LowerNIC}} &middot; {{.LowerTitle}}</td><td>{{.LowerIssued}}</td><td>{{.HigherNIC}} &middot; {{.HigherTitle}}</td><td>{{.HigherIssued}}</td></tr>{{end}}</tbody></table>{{end}}
<p>{{.OutOfOrderNote}}</p></article>

<article><h2>Coverage</h2>
<table><thead><tr><th>Kind</th><th>Items</th></tr></thead><tbody>
{{range .ByKind}}<tr><td>{{.Kind}}</td><td>{{.Count}}</td></tr>{{end}}</tbody></table>
{{if .LowNIC}}<p>NIC numbers in use: {{.LowNIC}}&ndash;{{.HighNIC}}. Numbers in that range the register does not hold: {{.GapCount}}, in {{len .Gaps}} run{{if ne (len .Gaps) 1}}s{{end}}.</p>
{{if .Gaps}}<table><thead><tr><th>Unassigned or unknown run</th><th>Numbers</th></tr></thead><tbody>
{{range .Gaps}}<tr><td>{{if eq .From .To}}{{.From}}{{else}}{{.From}}&ndash;{{.To}}{{end}}</td><td>{{.Count}}</td></tr>{{end}}</tbody></table>{{end}}{{else}}<p>No item in the register carries a NIC number.</p>{{end}}
<p>{{.GapNote}}</p></article>

<p>Dates come from the input only; the tool never reads a system clock, so the same register always produces the same report. The sample register mixes entries transcribed from 1971 document headers with entries constructed to exercise the checks; the README marks which is which.</p>
<p>RFC 115 describes no wire format, no octet layout and no state machine. It inspires an administrative tool, not a protocol implementation. This lab is an educational model, not historical compliance, and these are historical documents rather than production protocol recommendations.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc115.txt">Official RFC 115</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
