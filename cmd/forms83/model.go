package main

import (
	"fmt"
	"html/template"
	"strings"
)

// Bounds. stepLimit is ours: RFC 83 states no limit on rule applications, and a
// rule that succeeds without consuming input would otherwise never terminate.
const (
	maxForms    = 20
	maxRules    = 20
	maxTerms    = 10
	maxCount    = 64
	maxOutput   = 4096
	maxInputLen = 4096
	stepLimit   = 200
)

// Term is a scoped Form Machine term: a data type with a replication count,
// optionally pinned to a quoted literal and optionally named, or (right-hand
// side only) a label referring to a term named on the left-hand side.
type Term struct {
	Name    string `json:"name,omitempty"`
	Type    string `json:"type,omitempty"`
	Count   int    `json:"count,omitempty"`
	Literal string `json:"literal,omitempty"`
	Copy    string `json:"copy,omitempty"`
}

// Rule is left-hand-side -> right-hand-side; each side is zero or more terms.
type Rule struct {
	Left  []Term `json:"left"`
	Right []Term `json:"right"`
}

// Form is an ordered set of rules; Rules[0] is R1, the rule of highest priority.
type Form struct {
	Name       string `json:"name"`
	Input      string `json:"input"`
	OutputSize int    `json:"output_size"`
	Rules      []Rule `json:"rules"`
}

type Scenario struct {
	Forms []Form `json:"forms"`
}

type RuleLine struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

type Step struct {
	Step        int    `json:"step"`
	Rule        int    `json:"rule"`
	InputBefore int    `json:"input_position_before"`
	Verdict     string `json:"verdict"`
	Reason      string `json:"reason,omitempty"`
	Consumed    int    `json:"consumed"`
	Emitted     int    `json:"emitted"`
	Truncated   bool   `json:"truncated,omitempty"`
}

type Result struct {
	Name            string     `json:"name"`
	Input           string     `json:"input"`
	InputLength     int        `json:"input_length"`
	OutputSize      int        `json:"output_size"`
	StepLimit       int        `json:"step_limit"`
	Rules           []RuleLine `json:"rules"`
	Steps           []Step     `json:"steps"`
	Output          string     `json:"output"`
	Termination     string     `json:"termination"`
	Applications    int        `json:"successful_applications"`
	Failures        int        `json:"failed_applications"`
	Consumed        int        `json:"input_consumed"`
	Emitted         int        `json:"output_emitted"`
	InputRemaining  int        `json:"input_remaining"`
	OutputRemaining int        `json:"output_remaining"`
}

type Report struct {
	Results []Result `json:"results"`
}

// unitOK reports whether c is a legal single unit of the given data type. One
// character models one unit of that type, whatever its width in bits.
func unitOK(dataType string, c byte) bool {
	switch dataType {
	case "D":
		return c >= '0' && c <= '9'
	case "O":
		return c >= '0' && c <= '7'
	case "X":
		return c >= '0' && c <= '9' || c >= 'A' && c <= 'F'
	case "A", "E":
		return c >= 0x20 && c <= 0x7e
	case "B":
		return c == '0' || c == '1'
	}
	return false
}

func knownType(dataType string) bool {
	switch dataType {
	case "D", "O", "X", "A", "E", "B":
		return true
	}
	return false
}

func unitsOK(dataType, s string) bool {
	for i := 0; i < len(s); i++ {
		if !unitOK(dataType, s[i]) {
			return false
		}
	}
	return true
}

func termText(t Term) string {
	if t.Copy != "" {
		return "(" + t.Copy + ")"
	}
	body := t.Type
	if t.Literal != "" {
		body += "'" + t.Literal + "'"
	}
	return fmt.Sprintf("%s(%s:%d)", t.Name, body, t.Count)
}

func ruleText(r Rule) string {
	parts := func(terms []Term) string {
		texts := make([]string, len(terms))
		for i, t := range terms {
			texts[i] = termText(t)
		}
		return strings.Join(texts, ",")
	}
	return strings.TrimSpace(parts(r.Left) + " -> " + parts(r.Right))
}

// checkTerm validates one term. On the right-hand side a term must carry a
// literal value or a label; a bare field-advance term is out of scope.
func checkTerm(t Term, right bool, named map[string]bool) error {
	if t.Copy != "" {
		if !right {
			return fmt.Errorf("left-hand-side term %q cannot be a label reference", t.Copy)
		}
		if t.Type != "" || t.Count != 0 || t.Literal != "" || t.Name != "" {
			return fmt.Errorf("label term (%s) takes no other fields", t.Copy)
		}
		if !named[t.Copy] {
			return fmt.Errorf("label (%s) names no term on the left-hand side of its rule", t.Copy)
		}
		return nil
	}
	if !knownType(t.Type) {
		return fmt.Errorf("data type %q is outside {D,O,X,A,E,B}", t.Type)
	}
	if t.Count < 1 || t.Count > maxCount {
		return fmt.Errorf("replication count %d for type %s is outside 1..%d", t.Count, t.Type, maxCount)
	}
	if right && t.Literal == "" {
		return fmt.Errorf("right-hand-side term of type %s needs a literal value or a label", t.Type)
	}
	if t.Literal != "" {
		if len(t.Literal) != t.Count {
			return fmt.Errorf("literal %q is %d units but the replication count is %d", t.Literal, len(t.Literal), t.Count)
		}
		if !unitsOK(t.Type, t.Literal) {
			return fmt.Errorf("literal %q is not valid %s data", t.Literal, t.Type)
		}
	}
	if t.Name != "" {
		if right {
			return fmt.Errorf("right-hand-side term %q cannot be named", t.Name)
		}
		if len(t.Name) != 1 || t.Name[0] < 'a' || t.Name[0] > 'z' {
			return fmt.Errorf("term name %q must be a single lower-case letter", t.Name)
		}
	}
	return nil
}

func checkForm(f Form, seen map[string]bool) (map[string]bool, error) {
	if f.Name == "" || strings.TrimSpace(f.Name) != f.Name || len(f.Name) > 100 {
		return nil, fmt.Errorf("form name must be non-blank, trimmed and at most 100 bytes")
	}
	if seen[f.Name] {
		return nil, fmt.Errorf("duplicate form name %q", f.Name)
	}
	if len(f.Rules) < 1 || len(f.Rules) > maxRules {
		return nil, fmt.Errorf("form %q needs 1..%d rules", f.Name, maxRules)
	}
	if f.OutputSize < 1 || f.OutputSize > maxOutput {
		return nil, fmt.Errorf("form %q: output area size %d is outside 1..%d", f.Name, f.OutputSize, maxOutput)
	}
	if len(f.Input) > maxInputLen {
		return nil, fmt.Errorf("form %q: input exceeds %d units", f.Name, maxInputLen)
	}
	declared := map[string]bool{}
	for i, rule := range f.Rules {
		if len(rule.Left) > maxTerms || len(rule.Right) > maxTerms {
			return nil, fmt.Errorf("form %q rule R%d: at most %d terms a side", f.Name, i+1, maxTerms)
		}
		named := map[string]bool{}
		for _, t := range rule.Left {
			if err := checkTerm(t, false, nil); err != nil {
				return nil, fmt.Errorf("form %q rule R%d: %w", f.Name, i+1, err)
			}
			if t.Name != "" {
				if named[t.Name] {
					return nil, fmt.Errorf("form %q rule R%d: term name %q is not unique within the rule", f.Name, i+1, t.Name)
				}
				named[t.Name] = true
			}
			declared[t.Type] = true
		}
		for _, t := range rule.Right {
			if err := checkTerm(t, true, named); err != nil {
				return nil, fmt.Errorf("form %q rule R%d: %w", f.Name, i+1, err)
			}
		}
	}
	for i := 0; i < len(f.Input); i++ {
		ok := false
		for dataType := range declared {
			if unitOK(dataType, f.Input[i]) {
				ok = true
				break
			}
		}
		if !ok {
			return nil, fmt.Errorf("form %q: input unit %q at position %d is not valid for any data type the form matches", f.Name, string(f.Input[i]), i)
		}
	}
	return declared, nil
}

// apply pattern-matches a rule's left-hand side at the start of rest. It returns
// the units consumed and the bytes the right-hand side emits, or a failure
// reason. Nothing is emitted unless the whole left-hand side matched, so a rule
// that runs out of input emits no partial result.
func apply(r Rule, rest string) (int, []byte, string) {
	captures := map[string]string{}
	pos := 0
	for i, t := range r.Left {
		if len(rest)-pos < t.Count {
			return 0, nil, fmt.Sprintf("term %d needs %d %s unit(s), only %d remain", i+1, t.Count, t.Type, len(rest)-pos)
		}
		segment := rest[pos : pos+t.Count]
		if !unitsOK(t.Type, segment) {
			return 0, nil, fmt.Sprintf("term %d: %q is not valid %s data", i+1, segment, t.Type)
		}
		if t.Literal != "" && segment != t.Literal {
			return 0, nil, fmt.Sprintf("term %d: %q does not match literal %q", i+1, segment, t.Literal)
		}
		if t.Name != "" {
			captures[t.Name] = segment
		}
		pos += t.Count
	}
	var emit []byte
	for _, t := range r.Right {
		if t.Copy != "" {
			emit = append(emit, captures[t.Copy]...)
			continue
		}
		emit = append(emit, t.Literal...)
	}
	return pos, emit, ""
}

func plan(s Scenario) (Report, error) {
	report := Report{Results: []Result{}}
	if len(s.Forms) < 1 || len(s.Forms) > maxForms {
		return report, fmt.Errorf("expected 1..%d forms", maxForms)
	}
	seen := map[string]bool{}
	for _, f := range s.Forms {
		if _, err := checkForm(f, seen); err != nil {
			return Report{}, err
		}
		seen[f.Name] = true

		row := Result{
			Name: f.Name, Input: f.Input, InputLength: len(f.Input),
			OutputSize: f.OutputSize, StepLimit: stepLimit,
			Rules: []RuleLine{}, Steps: []Step{},
		}
		for i, rule := range f.Rules {
			row.Rules = append(row.Rules, RuleLine{Index: i + 1, Text: ruleText(rule)})
		}

		// Step 1: R1 is made the current rule.
		current := 0
		pos := 0
		out := make([]byte, 0, f.OutputSize)
		for step := 1; ; step++ {
			if step > stepLimit {
				row.Termination = fmt.Sprintf("step limit of %d applications reached (our guard, not RFC 83)", stepLimit)
				break
			}
			record := Step{Step: step, Rule: current + 1, InputBefore: pos}
			consumed, emit, reason := apply(f.Rules[current], f.Input[pos:]) // Step 2.
			if reason != "" {
				record.Verdict = "failed"
				record.Reason = reason
				row.Failures++
				row.Steps = append(row.Steps, record)
				if current == len(f.Rules)-1 { // Step 3c.
					row.Termination = "the rule of lowest priority failed, so the form fails"
					break
				}
				current++ // Step 3a: one priority level lower.
				continue
			}
			if room := f.OutputSize - len(out); len(emit) > room {
				emit = emit[:room] // Truncation, per the RFC's padding/truncation scheme.
				record.Truncated = true
			}
			record.Verdict = "succeeded"
			record.Consumed = consumed
			record.Emitted = len(emit)
			pos += consumed
			out = append(out, emit...)
			row.Applications++
			row.Consumed += consumed
			row.Emitted += len(emit)
			row.Steps = append(row.Steps, record)
			if len(out) == f.OutputSize {
				row.Termination = "a rule filled the output string, so application terminates"
				break
			}
			current = 0 // Step 3b: back to the rule of highest priority.
		}
		row.Output = string(out)
		row.InputRemaining = len(f.Input) - pos
		row.OutputRemaining = f.OutputSize - len(out)
		report.Results = append(report.Results, row)
	}
	return report, nil
}

var page = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>RFC 83 &middot; Form Machine priority algorithm</title>
<style>body{font:18px system-ui;max-width:1250px;margin:3rem auto;padding:0 1rem;background:#f4f7fb;color:#172d44}table{width:100%;border-collapse:collapse;background:white}th,td{text-align:left;padding:.6rem;border:1px solid #ccd6df}td{overflow-wrap:anywhere}a{color:#075fa3}article{margin:2rem 0}code,pre{font:16px ui-monospace,monospace}ol{line-height:1.5}</style>
<h1>RFC 83 &middot; Form Machine priority algorithm</h1>
<p>RFC 83 (Anderson, Harslem and Heafner, RAND, 18 December 1970) proposes a syntax-driven interpreter for reconfiguring data between consoles and remote machines. Its grammar is a <em>form</em>: an ordered set of replacement rules, R1 highest priority, Rn lowest. The interesting part is the control algorithm, which is not the usual &ldquo;try each rule in turn&rdquo;.</p>
<ol>
<li>R1 is made the current rule.</li>
<li>The current rule is applied to the input data.</li>
<li>If the rule <strong>fails</strong>, the rule of priority one lower becomes current. If the rule <strong>succeeds</strong>, the rule of <strong>highest</strong> priority becomes current again. When the rule of <strong>lowest</strong> priority fails, the form fails and application terminates.</li>
<li>Continue at step 2.</li>
</ol>
<p>So a success resets attention to the top of the form, and failure walks down one level at a time. A form stops in exactly one of three ways here: the lowest-priority rule fails, a rule fills the output area, or &mdash; our addition &mdash; the step guard fires. RFC 83 names the first two. It names no step limit, so the third is ours: a rule whose left-hand side is empty succeeds forever without consuming input, and something has to stop it.</p>
<p>A rule is <code>left-hand-side -&gt; right-hand-side</code>, each side zero or more comma-separated terms. The left side is a pattern match at the current input position; on an exact match the input pointer advances over what matched, the right side emits, and the output pointer advances. If the remaining input cannot satisfy a rule, that rule fails and <strong>no partial result is emitted</strong> &mdash; in this model that is structural, because emission is built only after the whole left-hand side has matched.</p>
<p>Terms carry a data type with an implied unit length: <code>D</code> decimal (1 bit), <code>O</code> octal (3 bits), <code>X</code> hexadecimal (4 bits), <code>A</code> ASCII (8 bits), <code>E</code> EBCDIC (8 bits), <code>B</code> binary (1 bit). This model works in units of one character each, not in bits, and writes a term as <code>name(TYPE:count)</code> or <code>(TYPE'literal':count)</code>, with <code>(name)</code> on the right meaning &ldquo;emit the term captured under that name&rdquo;.</p>
<p><strong>Only a subset of the term grammar is implemented.</strong> A term here is a data type plus a replication count, optionally pinned to a literal and optionally named. Left out: value expressions and the <code>v()</code> and <code>L()</code> operators, the <code>#</code> arbitrary-replication terminal, separate length expressions, programming variables with their connectives and inter-rule binding, arithmetic over any of those, bit-level packing, and type conversion on emission (an <code>A</code> copied to an <code>E</code> field is carried through unchanged). The control loop, not the term language, is the exercise.</p>
{{range .Results}}<article><h2>{{.Name}}</h2>
<p>Input ({{.InputLength}} units): <code>{{if .Input}}{{.Input}}{{else}}(empty){{end}}</code> &middot; Output area: {{.OutputSize}} units &middot; Step guard: {{.StepLimit}}</p>
<table><thead><tr><th>Priority</th><th>Rule</th></tr></thead><tbody>
{{range .Rules}}<tr><td>R{{.Index}}</td><td><code>{{.Text}}</code></td></tr>{{end}}</tbody></table>
<p>Steps: {{len .Steps}} &middot; Succeeded: {{.Applications}} &middot; Failed: {{.Failures}} &middot; Input consumed: {{.Consumed}} of {{.InputLength}} &middot; Output emitted: {{.Emitted}} of {{.OutputSize}}</p>
<table><thead><tr><th>Step</th><th>Rule tried</th><th>Input position before</th><th>Verdict</th><th>Consumed</th><th>Emitted</th><th>Why it failed</th></tr></thead><tbody>
{{range .Steps}}<tr><td>{{.Step}}</td><td>R{{.Rule}}</td><td>{{.InputBefore}}</td><td>{{.Verdict}}{{if .Truncated}} (emission truncated){{end}}</td><td>{{.Consumed}}</td><td>{{.Emitted}}</td><td>{{if .Reason}}{{.Reason}}{{else}}&mdash;{{end}}</td></tr>{{end}}</tbody></table>
<p>Output: <code>{{if .Output}}{{.Output}}{{else}}(empty){{end}}</code></p>
<p>Termination: {{.Termination}} &middot; Input left unconsumed: {{.InputRemaining}} &middot; Output area left unfilled: {{.OutputRemaining}}</p></article>{{end}}
<p>A form that fails is not an error. RFC 83 defines form failure as a normal outcome &mdash; the Protocol Manager example relies on it, where a close arriving with no preceding regular message satisfies no rule and the form fails to signal a refused call. Failure appears in these reports as a termination reason, not as a nonzero exit.</p>
<p>This is an educational model of one algorithm from a 1970 design note, not historical compliance and not a production data-conversion engine. Unit widths, truncation, the input alphabet check and the step guard are conventions of this model. RFC 83 follows on from RFC 80 and its status is UNKNOWN; it was never a standard.</p>
<p>Static Go-generated report; no live backend. Run the CLI for custom input.</p>
<p><a href="https://www.rfc-editor.org/rfc/rfc83.txt">Official RFC 83</a> &middot; <a href="https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register">Source, tests and instructions</a></p></html>
`))
