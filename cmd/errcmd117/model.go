package main

import (
	"fmt"
	"html/template"
	"strings"
)

// RFC 117, J. Wong, UCLA, 7 April 1971. Document No. 1 and RFC 107 describe
// connection establishment, termination and flow control in detail, but Wong
// found the handling of ERR control commands under-specified. Document No. 1
// asked each site to document the information carried in its own ERR command;
// by April 1971 no site had, the stated reason being that nobody was sure
// which information mattered. RFC 117 lists the seven error conditions already
// in Document No. 1, proposes six more, and suggests the arguments each ERR
// ought to carry so that the report says what actually went wrong.
//
// RFC 107 fixed the text portion of an ERR at 80 bits "because 80 bits is long
// enough to hold the longest non-ERR command". That fixed 80 bits is the
// budget this lab checks RFC 117's suggested arguments against.
const (
	// budgetBits is the fixed length of an ERR command's text portion.
	budgetBits = 80
	// fragmentCap is RFC 117's "a maximum of 72 bits" on a message fragment.
	fragmentCap = 72
	// opCodeBits is an op code's field width. The shortest conceivable
	// command is therefore its op code alone, which is the floor this lab
	// uses when asking whether a condition could ever fit its arguments.
	opCodeBits = 8

	maxReports   = 20
	maxNameBytes = 100
	maxOpCode    = 255
	// maxBits bounds any supplied bit length. RFC 117 states no such bound;
	// it is here so absurd input is rejected rather than computed on.
	maxBits = 4096
)

// Where an argument's width comes from.
const (
	fixedWidth    = iota // the width in the table below
	commandWidth         // the length of the offending command, from the input
	fragmentWidth        // a supplied message fragment, capped at 72 bits
)

type argSpec struct {
	Name  string
	Kind  int
	Width int // fixedWidth only
}

// RFC 117 states only three widths: an 8 bit error code, an 80 bit field for
// the command in error, and "a maximum of 72 bits" for a message fragment. The
// widths of the other suggested arguments are this lab's conventions, read off
// the field widths Document No. 1 uses: a link number is an 8 bit field, a
// socket 32 bits so a connection's pair is 64, a connection status 8 bits, a
// bit count 32 bits and a message count 16 bits. Where RFC 117 is silent this
// lab says so rather than claiming the note supplied a number.
var (
	argOpCode            = argSpec{"op code in error", fixedWidth, opCodeBits}
	argFollowing         = argSpec{"part of message following op code", fragmentWidth, 0}
	argCommand           = argSpec{"the command in error", commandWidth, 0}
	argLink              = argSpec{"link number", fixedWidth, 8}
	argBeginning         = argSpec{"beginning of message", fragmentWidth, 0}
	argSockets           = argSpec{"socket numbers for the connection", fixedWidth, 64}
	argStatus            = argSpec{"status of the connection", fixedWidth, 8}
	argBitsSent          = argSpec{"number of bits sent", fixedWidth, 32}
	argBitsAllocated     = argSpec{"number of bits allocated", fixedWidth, 32}
	argMessagesAllocated = argSpec{"number of messages allocated", fixedWidth, 16}
)

const (
	fromDocument = "Document No. 1"
	fromProposal = "RFC 117 proposal"
)

type conditionSpec struct {
	Letter      string
	Description string
	Official    bool
	Args        []argSpec
}

// The thirteen conditions. (a) to (g) are the ones Document No. 1 already
// describes; (h) to (m) are RFC 117's additions and are not in the official
// document. Note that (f) names ALL, GVB, RET, INR and INS while (h) names
// only GVB, RET, INR and INS: the difference is the note's, not a typo here.
var conditions = []conditionSpec{
	{"a", "Illegal op code.", true,
		[]argSpec{argOpCode, argFollowing}},
	{"b", "End of message encountered before all expected parameters.", true,
		[]argSpec{argCommand}},
	{"c", "Bad socket polarity within commands.", true,
		[]argSpec{argCommand}},
	{"d", "Link number not in the range of 0 <= L < 32.", true,
		[]argSpec{argCommand}},
	{"e", "A request (other than RTS/STR) on a non-existent socket.", true,
		[]argSpec{argCommand}},
	{"f", "A request (ALL, GVB, RET, INR, INS) on a non-existent link number.", true,
		[]argSpec{argCommand}},
	{"g", "Transmit over non-existent link number.", true,
		[]argSpec{argLink, argBeginning}},
	{"h", "A request (GVB, RET, INR, INS) on an existent link, but connection is not established.", false,
		[]argSpec{argCommand, argSockets, argStatus}},
	{"i", "Transmit over an existent link, but connection is not established.", false,
		[]argSpec{argLink, argBeginning, argSockets, argStatus}},
	{"j", "ALL or GVB on a send connection.", false,
		[]argSpec{argCommand, argSockets}},
	{"k", "RET on a receive connection.", false,
		[]argSpec{argCommand, argSockets}},
	{"l", "An attempt to send more than the allocated number of bits or messages.", false,
		[]argSpec{argLink, argBeginning, argBitsSent, argBitsAllocated, argMessagesAllocated}},
	{"m", "ECO, ERP, ERR commands do not have the defined number of bits of data.", false,
		[]argSpec{argCommand}},
}

func lookup(letter string) (conditionSpec, bool) {
	for _, c := range conditions {
		if c.Letter == letter {
			return c, true
		}
	}
	return conditionSpec{}, false
}

func (c conditionSpec) provenance() string {
	if c.Official {
		return fromDocument
	}
	return fromProposal
}

// minimumBits is the smallest total the condition's suggested arguments can
// occupy: fixed widths as they stand, a message fragment reduced to nothing,
// and the offending command reduced to its op code alone. If that already
// exceeds the 80 bit budget, no input can make the condition fit.
func (c conditionSpec) minimumBits() int {
	total := 0
	for _, a := range c.Args {
		switch a.Kind {
		case fixedWidth:
			total += a.Width
		case commandWidth:
			total += opCodeBits
		}
	}
	return total
}

func (a argSpec) widthText() string {
	switch a.Kind {
	case commandWidth:
		return "the length of the offending command"
	case fragmentWidth:
		return fmt.Sprintf("a maximum of %d bits", fragmentCap)
	default:
		return fmt.Sprintf("%d bits", a.Width)
	}
}

// Argument is one argument the sender wishes to include. Bits applies only to
// the message-fragment arguments, whose length the sender chooses; every other
// argument takes its width from the table or from the offending command.
type Argument struct {
	Name string `json:"name"`
	Bits int    `json:"bits,omitempty"`
}

// ErrorReport is one ERR command a site wishes to send.
type ErrorReport struct {
	Name string `json:"name"`
	// Condition is the condition letter, "a" to "m".
	Condition string `json:"condition"`
	// OpCode is the offending command's op code.
	OpCode int `json:"op_code"`
	// CommandBits is the offending command's length in bits.
	CommandBits int        `json:"command_bits"`
	Arguments   []Argument `json:"arguments"`
}

type Scenario struct {
	Reports []ErrorReport `json:"reports"`
}

// ConditionArgument describes one suggested argument in the published table.
type ConditionArgument struct {
	Name  string `json:"name"`
	Width string `json:"width"`
}

// Condition is one of the thirteen, as published in the report.
type Condition struct {
	Letter      string              `json:"letter"`
	Description string              `json:"description"`
	Provenance  string              `json:"provenance"`
	Official    bool                `json:"from_document_no_1"`
	Arguments   []ConditionArgument `json:"suggested_arguments"`
	MinimumBits int                 `json:"minimum_argument_bits"`
	Impossible  bool                `json:"structurally_unable_to_fit"`
}

// ArgumentResult is one argument as it would actually be packed.
type ArgumentResult struct {
	Name  string `json:"name"`
	Width string `json:"width_source"`
	// Supplied is the fragment length the sender offered, for the capped
	// arguments only.
	Supplied int `json:"supplied_bits,omitempty"`
	// Bits is what the argument actually occupies after any truncation.
	Bits        int  `json:"bits"`
	Cap         int  `json:"maximum_bits,omitempty"`
	Truncated   bool `json:"truncated,omitempty"`
	TruncatedBy int  `json:"truncated_by_bits,omitempty"`
}

// Result is one ERR command measured against the 80 bit text portion.
type Result struct {
	Name        string `json:"name"`
	Condition   string `json:"condition"`
	Description string `json:"description"`
	Provenance  string `json:"provenance"`
	Official    bool   `json:"from_document_no_1"`
	OpCode      int    `json:"op_code"`
	CommandBits int    `json:"command_bits"`
	// Suggested lists the arguments RFC 117 suggests for this condition;
	// Omitted lists those the sender left out.
	Suggested  []string         `json:"suggested_arguments"`
	Omitted    []string         `json:"omitted_arguments,omitempty"`
	Arguments  []ArgumentResult `json:"arguments"`
	TotalBits  int              `json:"total_argument_bits"`
	BudgetBits int              `json:"budget_bits"`
	Fits       bool             `json:"fits_budget"`
	Overflow   int              `json:"overflow_bits,omitempty"`
	Truncated  int              `json:"truncated_arguments"`
	Impossible bool             `json:"structurally_unable_to_fit"`
	Notes      []string         `json:"notes,omitempty"`
}

type Report struct {
	BudgetBits  int `json:"budget_bits"`
	FragmentCap int `json:"fragment_cap_bits"`
	// ConditionsOfficial and ConditionsProposed count the taxonomy itself:
	// seven conditions from Document No. 1 and six RFC 117 proposes.
	ConditionsOfficial int         `json:"conditions_from_document_no_1"`
	ConditionsProposed int         `json:"conditions_proposed_by_rfc_117"`
	Conditions         []Condition `json:"conditions"`
	Results            []Result    `json:"results"`
	// ReportsOfficial and ReportsProposed count the submitted reports by the
	// provenance of the condition each one names.
	ReportsOfficial int      `json:"reports_on_document_no_1_conditions"`
	ReportsProposed int      `json:"reports_on_proposed_conditions"`
	Overflowing     int      `json:"reports_overflowing_budget"`
	WithTruncation  int      `json:"reports_with_a_truncated_fragment"`
	Impossible      []string `json:"conditions_unable_to_fit"`
}

func published() []Condition {
	out := make([]Condition, 0, len(conditions))
	for _, c := range conditions {
		pub := Condition{
			Letter:      c.Letter,
			Description: c.Description,
			Provenance:  c.provenance(),
			Official:    c.Official,
			Arguments:   []ConditionArgument{},
			MinimumBits: c.minimumBits(),
			Impossible:  c.minimumBits() > budgetBits,
		}
		for _, a := range c.Args {
			pub.Arguments = append(pub.Arguments, ConditionArgument{a.Name, a.widthText()})
		}
		out = append(out, pub)
	}
	return out
}

func plan(s Scenario) (Report, error) {
	r := Report{
		BudgetBits:  budgetBits,
		FragmentCap: fragmentCap,
		Conditions:  published(),
		Results:     []Result{},
		Impossible:  []string{},
	}
	for _, c := range r.Conditions {
		if c.Official {
			r.ConditionsOfficial++
		} else {
			r.ConditionsProposed++
		}
		if c.Impossible {
			r.Impossible = append(r.Impossible, c.Letter)
		}
	}
	if len(s.Reports) == 0 {
		return Report{}, fmt.Errorf("provide at least one error report")
	}
	if len(s.Reports) > maxReports {
		return Report{}, fmt.Errorf("provide at most %d error reports, got %d", maxReports, len(s.Reports))
	}
	for i, rep := range s.Reports {
		if strings.TrimSpace(rep.Name) == "" || len(rep.Name) > maxNameBytes {
			return Report{}, fmt.Errorf("error report %d needs a name of 1..%d bytes", i+1, maxNameBytes)
		}
		spec, ok := lookup(rep.Condition)
		if !ok {
			return Report{}, fmt.Errorf("error report %q: condition %q is not one of RFC 117's a..m", rep.Name, rep.Condition)
		}
		if rep.OpCode < 0 || rep.OpCode > maxOpCode {
			return Report{}, fmt.Errorf("error report %q: op code %d is outside 0..%d, and an op code is an 8 bit field", rep.Name, rep.OpCode, maxOpCode)
		}
		if rep.CommandBits < 0 || rep.CommandBits > maxBits {
			return Report{}, fmt.Errorf("error report %q: command length %d bits is outside this lab's 0..%d", rep.Name, rep.CommandBits, maxBits)
		}
		row, err := evaluate(rep, spec)
		if err != nil {
			return Report{}, err
		}
		if row.Official {
			r.ReportsOfficial++
		} else {
			r.ReportsProposed++
		}
		if !row.Fits {
			r.Overflowing++
		}
		if row.Truncated > 0 {
			r.WithTruncation++
		}
		r.Results = append(r.Results, row)
	}
	return r, nil
}

// evaluate packs one error report's arguments and measures them against the
// 80 bit text portion. An overflow, a truncation and a condition from the
// unofficial set are all findings; only malformed input is an error.
func evaluate(rep ErrorReport, spec conditionSpec) (Result, error) {
	row := Result{
		Name:        rep.Name,
		Condition:   spec.Letter,
		Description: spec.Description,
		Provenance:  spec.provenance(),
		Official:    spec.Official,
		OpCode:      rep.OpCode,
		CommandBits: rep.CommandBits,
		Suggested:   []string{},
		Arguments:   []ArgumentResult{},
		BudgetBits:  budgetBits,
		Impossible:  spec.minimumBits() > budgetBits,
	}
	for _, a := range spec.Args {
		row.Suggested = append(row.Suggested, a.Name)
	}

	seen := map[string]bool{}
	for _, supplied := range rep.Arguments {
		var a argSpec
		found := false
		for _, candidate := range spec.Args {
			if candidate.Name == supplied.Name {
				a, found = candidate, true
				break
			}
		}
		if !found {
			return Result{}, fmt.Errorf("error report %q: condition (%s) defines no argument %q; it defines %s", rep.Name, spec.Letter, supplied.Name, strings.Join(row.Suggested, ", "))
		}
		if seen[a.Name] {
			return Result{}, fmt.Errorf("error report %q: argument %q given twice", rep.Name, a.Name)
		}
		seen[a.Name] = true
		if a.Kind != fragmentWidth && supplied.Bits != 0 {
			return Result{}, fmt.Errorf("error report %q: argument %q takes its width from %s, so it must not carry a bit length", rep.Name, a.Name, a.widthText())
		}
		if supplied.Bits < 0 || supplied.Bits > maxBits {
			return Result{}, fmt.Errorf("error report %q: argument %q supplies %d bits, outside this lab's 0..%d", rep.Name, a.Name, supplied.Bits, maxBits)
		}

		out := ArgumentResult{Name: a.Name, Width: a.widthText()}
		switch a.Kind {
		case fixedWidth:
			out.Bits = a.Width
		case commandWidth:
			out.Bits = rep.CommandBits
		case fragmentWidth:
			out.Cap = fragmentCap
			out.Supplied = supplied.Bits
			out.Bits = supplied.Bits
			if out.Bits > fragmentCap {
				out.Truncated = true
				out.TruncatedBy = out.Bits - fragmentCap
				out.Bits = fragmentCap
				row.Truncated++
				row.Notes = append(row.Notes, fmt.Sprintf("%q was truncated from %d bits to the %d bit maximum RFC 117 states, losing %d bits of the message", a.Name, out.Supplied, fragmentCap, out.TruncatedBy))
			}
		}
		row.TotalBits += out.Bits
		row.Arguments = append(row.Arguments, out)
	}
	for _, a := range spec.Args {
		if !seen[a.Name] {
			row.Omitted = append(row.Omitted, a.Name)
		}
	}

	row.Fits = row.TotalBits <= budgetBits
	if !row.Fits {
		row.Overflow = row.TotalBits - budgetBits
		row.Notes = append(row.Notes, fmt.Sprintf("the arguments total %d bits and overflow the %d bit ERR text portion by %d", row.TotalBits, budgetBits, row.Overflow))
	}
	if row.Impossible {
		row.Notes = append(row.Notes, fmt.Sprintf("condition (%s) cannot fit whatever is supplied: its fixed arguments alone need %d bits against a budget of %d, even with no message fragment and a command of nothing but its op code", spec.Letter, spec.minimumBits(), budgetBits))
	}
	if !spec.Official {
		row.Notes = append(row.Notes, fmt.Sprintf("condition (%s) is one of the six RFC 117 proposes; it is not in Document No. 1, so no site was obliged to report it", spec.Letter))
	}
	if rep.CommandBits > budgetBits {
		row.Notes = append(row.Notes, fmt.Sprintf("the offending command is %d bits, longer than the %d bit field RFC 107 sized to hold the longest non-ERR command", rep.CommandBits, budgetBits))
	}
	if len(row.Omitted) > 0 {
		row.Notes = append(row.Notes, fmt.Sprintf("left out of the report: %s", strings.Join(row.Omitted, ", ")))
	}
	return row, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 117 &middot; ERR command budget checker</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white;margin:1rem 0}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code{background:#e8eef5;padding:0 .2rem}.bad{color:#8b1a1a}.ok{color:#145c2e}ul{margin:.4rem 0}</style>
<h1>RFC 117 &middot; ERR command budget checker</h1>
<p>J. Wong of UCLA wrote this note on 7 April 1971, after implementing an NCP against Document No.&nbsp;1 and <a href="https://www.rfc-editor.org/rfc/rfc107.txt">RFC 107</a>. Both documents describe connection establishment, termination and flow control in great detail. Neither, Wong argued, says enough about what an NCP should do when something goes wrong: the handling of ERR control commands, of IMP messages of types other than 0, 4 and 5, and of messages with the From-imp bit on. This lab covers the first of those three, the ERR commands.</p>
<h2>Why an error report needs a budget</h2>
<p>Document No.&nbsp;1 asked every site to document the information its ERR command carries. By April 1971 <strong>no site had done so</strong>, and the reason Wong gives is the interesting one: nobody was sure which information was important. RFC 107 had meanwhile settled the size of the thing before anyone had settled its contents. The text portion of an ERR is a <strong>fixed {{.BudgetBits}} bits</strong>, chosen because {{.BudgetBits}} bits is long enough to hold the longest non-ERR command.</p>
<p>So an error report is not free. It travels in a box of a known size, and anything the sender wants to say has to fit. A report that says only "that was wrong" fits easily and tells the receiving NCP nothing it can act on; a report that carries the command, both socket numbers, the connection's status and the first part of the message says exactly what happened and may not fit at all. <strong>A silent error is worse than a verbose one</strong>: these conditions, as Wong says, arise constantly while an NCP is being written, and if every NCP were working properly none of them would ever occur. An ERR that carries real arguments is the best debugging tool the protocol has. An ERR that carries nothing leaves the other end guessing, and a guess at the far end of a network is how a wrong implementation stays wrong for weeks. The budget is the reason this has to be decided deliberately rather than per site: you cannot discover at packing time that the useful half of your diagnosis does not fit.</p>
<p>This page takes some error reports a site wishes to send, looks up the arguments RFC 117 suggests for each condition, adds up what they occupy, and says whether they fit the {{.BudgetBits}} bits available &mdash; and where RFC 117 caps a message fragment at <strong>{{.FragmentCap}} bits</strong>, how much of the message was cut off to respect that cap.</p>
<h2>The thirteen conditions</h2>
<p>Seven ({{.ConditionsOfficial}}) come from <strong>Document No.&nbsp;1</strong> and were already official. Six ({{.ConditionsProposed}}) are <strong>RFC 117's own proposals</strong> and were not in the official document at all &mdash; that is the whole point of the note, so this page keeps the two apart everywhere. Conditions unable to fit their suggested arguments under any input: {{if .Impossible}}{{range .Impossible}}<strong class="bad">({{.}})</strong> {{end}}{{else}}none{{end}}.</p>
<table><thead><tr><th scope="col">Condition</th><th scope="col">Description</th><th scope="col">Provenance</th><th scope="col">Suggested arguments</th><th scope="col">Smallest possible total</th></tr></thead><tbody>
{{range .Conditions}}<tr><td>({{.Letter}})</td><td>{{.Description}}</td><td>{{if .Official}}Document No.&nbsp;1{{else}}<em>RFC 117 proposal</em>{{end}}</td><td><ul>{{range .Arguments}}<li>{{.Name}} &mdash; {{.Width}}</li>{{end}}</ul></td><td>{{.MinimumBits}} bits{{if .Impossible}} <span class="bad">(cannot fit)</span>{{end}}</td></tr>
{{end}}</tbody></table>
<p>RFC 117 states three widths and no more: an 8 bit error code to tell the error type, an {{.BudgetBits}} bit field for the command in error, and "a maximum of {{.FragmentCap}} bits" of message. The remaining widths above are this lab's reading of the field widths Document No.&nbsp;1 uses &mdash; a link number of 8 bits, a socket of 32 so a connection's pair is 64, a status of 8, a bit count of 32, a message count of 16. Where the note is silent, that silence is marked rather than filled in.</p>
<h2>Results</h2>
<p>Reports: <strong>{{len .Results}}</strong> &middot; on Document No.&nbsp;1 conditions: <strong>{{.ReportsOfficial}}</strong> &middot; on RFC 117's proposed conditions: <strong>{{.ReportsProposed}}</strong> &middot; overflowing the budget: <strong>{{.Overflowing}}</strong> &middot; with a truncated fragment: <strong>{{.WithTruncation}}</strong></p>
{{range .Results}}<article><h3>{{.Name}}</h3>
<p>Condition <strong>({{.Condition}})</strong> {{.Description}}<br>
Provenance: {{if .Official}}<strong>Document No.&nbsp;1</strong>{{else}}<strong class="bad">RFC 117 proposal &mdash; not in the official document</strong>{{end}} &middot; op code {{.OpCode}} &middot; offending command {{.CommandBits}} bits</p>
<p>Total {{.TotalBits}} bits against a budget of {{.BudgetBits}} &mdash; {{if .Fits}}<strong class="ok">fits</strong>{{else}}<strong class="bad">overflows by {{.Overflow}} bits</strong>{{end}}{{if .Truncated}} &middot; <strong class="bad">{{.Truncated}} argument(s) truncated</strong>{{end}}{{if .Impossible}} &middot; <strong class="bad">structurally unable to fit</strong>{{end}}</p>
<table><thead><tr><th scope="col">Argument</th><th scope="col">Width</th><th scope="col">Supplied</th><th scope="col">Counted</th><th scope="col">Truncated by</th></tr></thead><tbody>
{{range .Arguments}}<tr><td>{{.Name}}</td><td>{{.Width}}</td><td>{{if .Cap}}{{.Supplied}} bits{{else}}&mdash;{{end}}</td><td>{{.Bits}} bits</td><td>{{if .Truncated}}<span class="bad">{{.TruncatedBy}} bits</span>{{else}}&mdash;{{end}}</td></tr>
{{end}}</tbody></table>
{{if .Notes}}<ul>{{range .Notes}}<li>{{.}}</li>{{end}}</ul>{{end}}</article>
{{end}}
<p>There is no NCP here. No ERR command is built, sent or received; nothing is encoded. This lab adds up what RFC 117 says an error report ought to carry and compares the total with the space RFC 107 left for it. Six of the thirteen conditions are RFC 117's proposals rather than official rules, and most of the argument widths are this lab's reading rather than the note's words &mdash; both are marked wherever they appear.</p>
<p>Static saved Go output, not a live backend. Run the CLI for your own input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc117.txt">Official RFC 117</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Go source, tests and run instructions</a></p>
`))
