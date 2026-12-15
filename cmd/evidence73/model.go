package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 73 is Steve Crocker's one-page response, dated 25 September 1970, to
// Bill Crowther's suggestion in NWG/RFC #67. Crocker calls the suggestion a
// good one but declines to act on it yet:
//
//	"my current policy is to encourage the most rapid implementation of the
//	protocol in document #1, and his suggested modification should be
//	delayed. It seems to me most important to gain experience using the
//	network before making changes to the protocol which are not dictated by
//	necessity."
//
// He adds that changes in general are necessary to improve efficiency,
// provide greater flexibility and guarantee reliability, but that "clearer
// ideas will emerge from usage".
//
// This lab reads that policy as a triage rule over proposed changes: a change
// dictated by necessity is reviewed on necessity, and a change that is not is
// delayed until usage has produced observations to review it against.
const (
	decisionNecessity = "review-necessity"
	decisionGather    = "gather-operational-evidence"
	decisionEvidence  = "review-with-evidence"
)

// Case is one proposed protocol change presented to the triage rule.
type Case struct {
	Name string `json:"name"`
	// Necessary records that the change is dictated by necessity, the one
	// ground on which RFC 73 does not delay a change.
	Necessary bool `json:"necessary"`
	// Samples counts the operational observations gathered from using the
	// network so far. It is a count of observations, not a measure of their
	// quality.
	Samples int `json:"samples"`
}

type Scenario struct {
	Cases []Case `json:"cases"`
}

// decision is the preserved triage rule: what RFC 73's policy does with one
// proposed change.
func decision(necessary bool, samples int) (string, error) {
	if samples < 0 {
		return "", fmt.Errorf("negative sample count")
	}
	if necessary {
		return decisionNecessity, nil
	}
	if samples == 0 {
		return decisionGather, nil
	}
	return decisionEvidence, nil
}

type Result struct {
	Name      string `json:"name"`
	Necessary bool   `json:"necessary"`
	Samples   int    `json:"samples"`
	Decision  string `json:"decision,omitempty"`
	// Delayed is true when RFC 73's policy holds the change back until usage
	// has supplied observations.
	Delayed bool   `json:"delayed"`
	Reason  string `json:"reason"`
	Error   string `json:"error,omitempty"`
}

type Report struct {
	Results []Result `json:"results"`
}

// reason names the ground the decision rests on, in RFC 73's own terms.
func reason(necessary bool, samples int) string {
	switch {
	case necessary:
		return "the change is dictated by necessity, so it is reviewed on that ground rather than delayed for usage"
	case samples == 0:
		return "no necessity is claimed and no operational observations exist yet, so the change is delayed until experience using the network supplies them"
	default:
		return fmt.Sprintf("no necessity is claimed, but %d operational observation(s) have emerged from usage, so the change can be reviewed against them", samples)
	}
}

func plan(s Scenario) (Report, error) {
	if len(s.Cases) < 1 || len(s.Cases) > 20 {
		return Report{}, fmt.Errorf("provide between 1 and 20 cases, got %d", len(s.Cases))
	}
	r := Report{Results: []Result{}}
	names := map[string]bool{}
	for i, c := range s.Cases {
		if strings.TrimSpace(c.Name) != c.Name || c.Name == "" || len(c.Name) > 100 {
			return Report{}, fmt.Errorf("case %d has a blank, untrimmed or over-long name", i+1)
		}
		if names[c.Name] {
			return Report{}, fmt.Errorf("case %d repeats the name %q", i+1, c.Name)
		}
		names[c.Name] = true
		row := Result{Name: c.Name, Necessary: c.Necessary, Samples: c.Samples}
		// A case the rule refuses is reported in place rather than failing the
		// whole run, so the committed sample can show a rejection.
		verdict, err := decision(c.Necessary, c.Samples)
		if err != nil {
			row.Error = fmt.Sprintf("a change cannot have %d operational observations: %v", c.Samples, err)
			row.Reason = "rejected before the policy was applied"
		} else {
			row.Decision = verdict
			row.Delayed = verdict == decisionGather
			row.Reason = reason(c.Necessary, c.Samples)
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 73 &middot; Change necessity and operational evidence</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}</style>
<h1>RFC 73 &middot; Change necessity and operational evidence</h1>
<p>RFC 73 is a single page written by Steve Crocker on 25 September 1970, answering Bill Crowther's suggestion in NWG/RFC #67. Crocker calls the suggestion a good one and then declines to act on it: his current policy is to encourage the most rapid implementation of the protocol in document #1, and the suggested modification should be delayed. It seems to him most important, he writes, to gain experience using the network before making changes to the protocol which are not dictated by necessity. He had polled several sites, and reports that sites with NCP implementations under way tended to agree with this policy, while sites further behind tended to want the change.</p>
<p>On changes in general he is not opposed: he believes changes are necessary to improve the efficiency, provide greater flexibility and guarantee reliability. Many people could suggest changes already, but he suspects clearer ideas will emerge from usage.</p>
<p>This lab reads that one-page policy as a triage rule and applies it to named proposed changes. A change said to be dictated by necessity is reviewed on that ground, <code>review-necessity</code>. A change that is not, and for which usage has so far produced no operational observations, is delayed: <code>gather-operational-evidence</code>. A change that is not dictated by necessity but does have observations from usage behind it can be reviewed against them, <code>review-with-evidence</code>. Each row below is one proposed change from the committed sample input.</p>
<table><thead><tr><th scope="col">Proposed change</th><th scope="col">Dictated by necessity</th><th scope="col">Operational observations</th><th scope="col">Decision</th><th scope="col">Delayed for usage</th><th scope="col">Why</th></tr></thead><tbody>
{{range .Results}}<tr><td>{{.Name}}</td><td>{{if .Necessary}}yes{{else}}no{{end}}</td><td>{{.Samples}}</td><td>{{if .Error}}&mdash;{{else}}<code>{{.Decision}}</code>{{end}}</td><td>{{if .Error}}&mdash;{{else if .Delayed}}yes{{else}}no{{end}}</td><td>{{if .Error}}<strong>Rejected:</strong> {{.Error}}{{else}}{{.Reason}}{{end}}</td></tr>
{{end}}</tbody></table>
<p>The observation count is a modern teaching input, not something RFC 73 defines. Crocker never quantifies experience; he polls sites and judges. Counting observations here only separates "usage has told us something" from "usage has told us nothing yet", and a count is not a measure of the observations' quality or a statistical argument. No decision here authorizes a change: every path ends in a review by people, which is what the note itself describes.</p>
<p>This models the triage only. It does not model the protocol in document #1, Crowther's actual suggestion in NWG/RFC #67, the poll of sites or the split Crocker found between sites that were implementing and sites that were behind. RFC 73 is an administrative policy note rather than a protocol specification, so this lab is an administrative decision tool, not a protocol implementation or standards compliance.</p>
<p>Static saved Go output; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc73.txt">Official RFC 73</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
