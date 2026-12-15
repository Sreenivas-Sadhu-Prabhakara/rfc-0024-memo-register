package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func lit(dataType, value string) Term {
	return Term{Type: dataType, Count: len(value), Literal: value}
}
func field(name, dataType string, count int) Term {
	return Term{Name: name, Type: dataType, Count: count}
}
func form(name, input string, outputSize int, rules ...Rule) Scenario {
	return Scenario{Forms: []Form{{Name: name, Input: input, OutputSize: outputSize, Rules: rules}}}
}
func only(t *testing.T, s Scenario) Result {
	t.Helper()
	report, err := plan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 1 {
		t.Fatal("expected one result")
	}
	return report.Results[0]
}

// tried lists the rule index each step attempted, 1-based.
func tried(r Result) []int {
	out := make([]int, len(r.Steps))
	for i, s := range r.Steps {
		out[i] = s.Rule
	}
	return out
}
func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Step 3b: a success makes the rule of HIGHEST priority current again, so R1 is
// retried after R2 succeeds rather than control continuing down the form.
func TestSuccessReturnsToHighestPriority(t *testing.T) {
	r := only(t, form("return", "FxFy", 16,
		Rule{Left: []Term{lit("X", "F")}, Right: []Term{lit("A", "!")}},
		Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a"}}},
	))
	want := []int{1, 1, 2, 1, 1, 2, 1, 2}
	if !sameInts(tried(r), want) {
		t.Fatalf("rule order %v, want %v", tried(r), want)
	}
	for i, verdict := range []string{"succeeded", "failed", "succeeded", "succeeded", "failed", "succeeded", "failed", "failed"} {
		if r.Steps[i].Verdict != verdict {
			t.Fatalf("step %d verdict %q, want %q", i+1, r.Steps[i].Verdict, verdict)
		}
	}
	if r.Output != "!x!y" || r.Consumed != 4 || r.Emitted != 4 || r.Applications != 4 || r.Failures != 4 {
		t.Fatalf("%+v", r)
	}
	if r.Termination != "the rule of lowest priority failed, so the form fails" {
		t.Fatalf("termination %q", r.Termination)
	}
}

// Step 3a: a failure drops exactly one priority level, never further.
func TestFailureDropsExactlyOneLevel(t *testing.T) {
	r := only(t, form("drop", "7", 8,
		Rule{Left: []Term{lit("B", "0")}, Right: []Term{lit("A", "a")}},
		Rule{Left: []Term{lit("B", "1")}, Right: []Term{lit("A", "b")}},
		Rule{Left: []Term{lit("O", "6")}, Right: []Term{lit("A", "c")}},
		Rule{Left: []Term{field("x", "O", 1)}, Right: []Term{{Copy: "x"}}},
	))
	if want := []int{1, 2, 3, 4, 1, 2, 3, 4}; !sameInts(tried(r), want) {
		t.Fatalf("rule order %v, want %v", tried(r), want)
	}
	if r.Steps[3].Verdict != "succeeded" || r.Steps[3].Consumed != 1 || r.Output != "7" {
		t.Fatalf("%+v", r)
	}
	if r.Steps[7].Verdict != "failed" || r.Termination != "the rule of lowest priority failed, so the form fails" {
		t.Fatalf("%+v", r)
	}
}

// Step 3c: a single-rule form terminates the moment that rule fails, and a form
// that fails is a normal reported outcome, not a plan() error.
func TestLowestPriorityFailureTerminates(t *testing.T) {
	r := only(t, form("stop", "ABCDEF", 20,
		Rule{Left: []Term{field("a", "A", 2)}, Right: []Term{{Copy: "a"}, lit("A", "-")}},
	))
	if len(r.Steps) != 4 || r.Output != "AB-CD-EF-" || r.Emitted != 9 || r.Consumed != 6 {
		t.Fatalf("%+v", r)
	}
	if r.Termination != "the rule of lowest priority failed, so the form fails" || r.InputRemaining != 0 || r.OutputRemaining != 11 {
		t.Fatalf("%+v", r)
	}
	// A form can also fail with input still unread.
	r = only(t, form("leftover", "1010FF", 12,
		Rule{Left: []Term{{Type: "B", Count: 3}, field("a", "X", 2)}, Right: []Term{{Copy: "a"}}},
	))
	if r.Output != "0F" || r.Consumed != 5 || r.InputRemaining != 1 || len(r.Steps) != 2 {
		t.Fatalf("%+v", r)
	}
}

// Insufficient remaining input fails the rule and emits no partial result, even
// though an earlier term of the same rule matched.
func TestInsufficientInputEmitsNothing(t *testing.T) {
	r := only(t, form("partial", "AB", 20,
		Rule{Left: []Term{field("a", "A", 2), field("b", "A", 2)}, Right: []Term{{Copy: "a"}, {Copy: "b"}}},
	))
	if r.Output != "" || r.Emitted != 0 || r.Consumed != 0 || len(r.Steps) != 1 {
		t.Fatalf("partial result leaked: %+v", r)
	}
	if r.Steps[0].Emitted != 0 || !strings.Contains(r.Steps[0].Reason, "only 0 remain") {
		t.Fatalf("%+v", r.Steps[0])
	}
	// Same check after a successful application has already written output.
	r = only(t, form("partial after success", "ABCDE", 20,
		Rule{Left: []Term{field("a", "A", 2)}, Right: []Term{{Copy: "a"}, lit("A", "/")}},
	))
	if r.Output != "AB/CD/" || r.Steps[2].Verdict != "failed" || r.Steps[2].Emitted != 0 || r.Steps[2].InputBefore != 4 {
		t.Fatalf("%+v", r)
	}
	// A type mismatch inside the rule fails it the same way, emitting nothing.
	r = only(t, form("mismatch", "19", 8,
		Rule{Left: []Term{field("a", "B", 2)}, Right: []Term{{Copy: "a"}}},
		Rule{Left: []Term{field("b", "A", 1)}, Right: []Term{{Copy: "b"}}},
	))
	if r.Steps[0].Emitted != 0 || !strings.Contains(r.Steps[0].Reason, `"19" is not valid B data`) {
		t.Fatalf("%+v", r.Steps[0])
	}
	if r.Output != "19" || len(r.Steps) != 6 || !sameInts(tried(r), []int{1, 2, 1, 2, 1, 2}) {
		t.Fatalf("%+v", r)
	}
}

// A rule that fills the output string terminates application of the form.
func TestOutputFillTerminates(t *testing.T) {
	r := only(t, form("fill", "abcd", 5,
		Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a"}, {Copy: "a"}}},
	))
	if r.Output != "aabbc" || r.Emitted != 5 || r.OutputRemaining != 0 || r.Consumed != 3 || r.InputRemaining != 1 {
		t.Fatalf("%+v", r)
	}
	if len(r.Steps) != 3 || !r.Steps[2].Truncated || r.Steps[2].Emitted != 1 {
		t.Fatalf("%+v", r.Steps)
	}
	if r.Termination != "a rule filled the output string, so application terminates" {
		t.Fatalf("termination %q", r.Termination)
	}
	// An exact fill terminates too, with no truncation.
	r = only(t, form("exact", "ab", 2,
		Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a"}}},
	))
	if r.Output != "ab" || len(r.Steps) != 2 || r.Steps[1].Truncated {
		t.Fatalf("%+v", r)
	}
}

// Our guard: a rule with an empty left-hand side succeeds forever without
// consuming input. RFC 83 defines no such limit.
func TestStepLimitGuard(t *testing.T) {
	r := only(t, form("loop", "", 4096,
		Rule{Left: []Term{}, Right: []Term{}},
	))
	if len(r.Steps) != stepLimit || r.Applications != stepLimit || r.Consumed != 0 || r.Emitted != 0 {
		t.Fatalf("steps %d applications %d", len(r.Steps), r.Applications)
	}
	if !strings.Contains(r.Termination, "step limit of 200") || !strings.Contains(r.Termination, "not RFC 83") {
		t.Fatalf("termination %q", r.Termination)
	}
	if r.StepLimit != stepLimit {
		t.Fatalf("step limit not reported: %+v", r)
	}
}

func TestRejections(t *testing.T) {
	good := Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a"}}}
	cases := []struct {
		why      string
		scenario Scenario
	}{
		{"no forms", Scenario{}},
		{"more than 20 forms", Scenario{Forms: make([]Form, 21)}},
		{"form with no rules", form("empty", "a", 8)},
		{"blank form name", form("", "a", 8, good)},
		{"whitespace form name", form("   ", "a", 8, good)},
		{"untrimmed form name", form(" x", "a", 8, good)},
		{"unknown data type", form("f", "a", 8, Rule{Left: []Term{field("a", "H", 1)}})},
		{"empty data type", form("f", "a", 8, Rule{Left: []Term{field("a", "", 1)}})},
		{"lower-case data type", form("f", "a", 8, Rule{Left: []Term{field("a", "x", 1)}})},
		{"zero replication count", form("f", "a", 8, Rule{Left: []Term{field("a", "A", 0)}})},
		{"negative replication count", form("f", "a", 8, Rule{Left: []Term{field("a", "A", -1)}})},
		{"replication count above bound", form("f", "a", 8, Rule{Left: []Term{field("a", "A", maxCount+1)}})},
		{"zero output area", form("f", "a", 0, good)},
		{"negative output area", form("f", "a", -1, good)},
		{"output area above bound", form("f", "a", maxOutput+1, good)},
		{"input invalid for declared types", form("f", "0129", 8, Rule{Left: []Term{field("a", "B", 1)}, Right: []Term{{Copy: "a"}}})},
		{"input invalid for hex form", form("f", "FFz", 8, Rule{Left: []Term{field("a", "X", 1)}, Right: []Term{{Copy: "a"}}})},
		{"label naming no left term", form("f", "a", 8, Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "z"}}})},
		{"label on the left-hand side", form("f", "a", 8, Rule{Left: []Term{{Copy: "a"}}})},
		{"right-hand term with no literal", form("f", "a", 8, Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Type: "A", Count: 1}}})},
		{"right-hand term named", form("f", "a", 8, Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Name: "b", Type: "A", Count: 1, Literal: "x"}}})},
		{"literal length disagrees with count", form("f", "a", 8, Rule{Left: []Term{{Type: "A", Count: 3, Literal: "ab"}}})},
		{"literal invalid for its type", form("f", "1", 8, Rule{Left: []Term{{Type: "B", Count: 1, Literal: "9"}}})},
		{"term name not a single letter", form("f", "a", 8, Rule{Left: []Term{field("ab", "A", 1)}})},
		{"term name not lower case", form("f", "a", 8, Rule{Left: []Term{field("A", "A", 1)}})},
		{"duplicate term name in a rule", form("f", "ab", 8, Rule{Left: []Term{field("a", "A", 1), field("a", "A", 1)}})},
		{"too many rules", Scenario{Forms: []Form{{Name: "f", Input: "a", OutputSize: 8, Rules: make([]Rule, maxRules+1)}}}},
		{"too many terms a side", form("f", "a", 8, Rule{Left: make([]Term, maxTerms+1)})},
		{"input too long", form("f", strings.Repeat("a", maxInputLen+1), 8, good)},
		{"label term carrying other fields", form("f", "a", 8, Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a", Type: "A", Count: 1}}})},
	}
	for _, c := range cases {
		if _, err := plan(c.scenario); err == nil {
			t.Fatalf("accepted %s", c.why)
		}
	}
	// Duplicate form names are rejected across forms.
	dup := form("same", "a", 8, good)
	dup.Forms = append(dup.Forms, dup.Forms[0])
	if _, err := plan(dup); err == nil {
		t.Fatal("accepted duplicate form name")
	}
	// Every data type in the set is accepted.
	for _, pair := range [][2]string{{"D", "9"}, {"O", "7"}, {"X", "F"}, {"A", "~"}, {"E", "~"}, {"B", "1"}} {
		r := only(t, form("t"+pair[0], pair[1], 4, Rule{Left: []Term{field("a", pair[0], 1)}, Right: []Term{{Copy: "a"}}}))
		if r.Output != pair[1] {
			t.Fatalf("type %s emitted %q", pair[0], r.Output)
		}
	}
	// Maximum configured sizes are accepted.
	big := form("big", strings.Repeat("a", maxCount), maxOutput, Rule{Left: []Term{field("a", "A", maxCount)}, Right: []Term{{Copy: "a"}}})
	if r := only(t, big); r.Emitted != maxCount || r.Applications != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestRuleText(t *testing.T) {
	got := ruleText(Rule{
		Left:  []Term{{Type: "B", Count: 7}, field("a", "A", 10)},
		Right: []Term{{Copy: "a"}, lit("E", "LIT")},
	})
	if want := "(B:7),a(A:10) -> (a),(E'LIT':3)"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
	if got := ruleText(Rule{}); got != "->" {
		t.Fatalf("empty rule rendered %q", got)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(nil, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 4 {
		t.Fatalf("expected 4 forms, got %d", len(report.Results))
	}
	for i, want := range []struct {
		output, termination string
		steps               int
	}{
		{"AB-CD-EF-", "the rule of lowest priority failed, so the form fails", 4},
		{"!x!y", "the rule of lowest priority failed, so the form fails", 8},
		{"aabbc", "a rule filled the output string, so application terminates", 3},
		{"0F", "the rule of lowest priority failed, so the form fails", 2},
	} {
		got := report.Results[i]
		if got.Output != want.output || got.Termination != want.termination || len(got.Steps) != want.steps {
			t.Fatalf("form %d: %+v", i, got)
		}
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<code>a(A:2) -&gt; (a),(A&#39;-&#39;:1)</code>", "emission truncated", "filled the output string"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("HTML missing %q", want)
		}
	}
	for _, bad := range []string{"null", string(data) + "{}", `{"unknown":1}`, strings.Repeat(" ", 65537), `{"forms":[{"name":"f","output_size":"x","rules":[]}]}`} {
		if err := run(nil, strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted invalid JSON")
		}
	}
	escape := form("<script>alert(1)</script>", "<", 8, Rule{Left: []Term{field("a", "A", 1)}, Right: []Term{{Copy: "a"}}})
	raw, err := json.Marshal(escape)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"-html"}, bytes.NewReader(raw), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>") || !strings.Contains(out.String(), "&lt;script&gt;") {
		t.Fatal("HTML escaping")
	}
	for _, args := range [][]string{nil, {"-html"}} {
		if err := run(args, bytes.NewReader(data), failWriter{}); err == nil {
			t.Fatal("lost output error")
		}
	}
	if err := run([]string{"unexpected"}, bytes.NewReader(data), &out); err == nil {
		t.Fatal("unexpected argument accepted")
	}
}
