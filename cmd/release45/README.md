# RFC 45 release-plan date checker

RFC 45, **New Protocol is Coming**, is an administrative announcement by J. Postel and S. Crocker (S.D. Crocker in metadata), dated 14 April 1970 in the text. It announces forthcoming Network protocol specifications and a 7 May afternoon discussion in Atlantic City alongside the SJCC, for clarification, feedback and implementation schedules. It contains no protocol encoding or behavior to implement.

Official text and metadata read on 2026-12-06:
- https://www.rfc-editor.org/rfc/rfc45.txt
- https://www.rfc-editor.org/info/rfc45/
- https://www.rfc-editor.org/rfc/rfc45.json

Status/category **UNKNOWN**, Legacy source/stream; no updates, updated-by, obsoletes or obsoleted-by relationships are listed. JSON publication month is April 1970; the info page displays 1 April, whereas the text header says 14 April. These are preserved as separate observations.

The text mentions sending specifications on April 28, then refers to an April 29 document. We do not silently correct either reference or assert they necessarily denote the same artifact. The fixture deliberately groups them under one possible milestone as a teaching hypothesis, so a human must clarify the relationship. The historic lesson is communicating a release and providing a forum to resolve uncertainty before independent implementations proceed.

Three applications inspired by that idea:
1. Banking API version-launch plan consistency checks across team notes.
2. Cloud migration runbook milestone reconciliation.
3. Cross-team distributed-system specification/review timelines.

Selected exercise: a small Go audit tool for structured milestone date claims and pairwise minimum-day policies. It preserves claim provenance and refuses to choose a date when claims differ. Tradeoff: conservative reporting avoids hidden assumptions but leaves ambiguity for people to resolve; it does not extract facts from prose, judge which source is authoritative or prove the plan is complete.

## Run

Requires Go 1.22+; standard library only. From repository root:

```sh
go run ./cmd/release45 < cmd/release45/plan.json
go run ./cmd/release45 -html < cmd/release45/plan.json > docs/rfc45/index.html
go test -race ./...
go vet ./...
go build ./...
```

[Hosted static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc45/). Custom inputs run through the CLI; there is no live Go backend. MIT licensed under the repository LICENSE.

## Behavior

Each milestone has an ID and one or more labeled claims. Dates are strict YYYY-MM-DD values in years 1900..9999:
- One distinct date: consistent; selected_date is that date.
- More than one distinct date: conflicting; selected_date is absent.
- All claims remain in input order; distinct dates are sorted. Repeated agreement from multiple sources does not outvote a conflicting claim.
- Consistent means supplied claims agree, not that they are accurate, current or complete.

Each dependency names distinct known before/after milestone IDs and min_days 0..365:
- A conflicting endpoint makes the check unresolved, with no gap_days.
- Otherwise gap_days is after minus before in calendar days. The minimum is inclusive.
- A gap below the minimum is too soon, including negative gaps when ordering is reversed.
- A gap meeting the minimum is meets policy. This is only that pairwise check, not implementation readiness or release approval.

Dates have day precision without timezones, times of day or business-day adjustments. Arithmetic uses Unix-day integers, avoiding time.Duration saturation on spans above roughly 290 years. No wall clock is consulted.

This is a pairwise audit, not a graph scheduler: it does not require acyclicity, infer missing dependencies, allocate resources, calculate a critical path, select dates or book meetings. The exact policy fields and diagnostics are modern educational choices, not requirements from RFC 45.

The example contains five milestones and four checks. The possible RFC date ambiguity yields unresolved. Fictional API rollout checks show a two-day gap failing a three-day policy, a reversed order with -1 days, and an exactly sufficient one-day gap.

## Input bounds and errors

One JSON object:
- 1..20 milestones, each with a unique trimmed 1..100-byte ID.
- 1..20 claims per milestone; source labels are trimmed 1..100 bytes and unique within that milestone.
- 0..100 dependency checks; directed before/after pairs must be unique. Missing min_days defaults to zero.
- Overall CLI input is limited to 64 KiB.

Unknown fields, trailing JSON values, invalid dates, duplicate/dangling IDs, duplicate sources/pairs, self-dependencies and invalid bounds return nonzero exit. Valid input with conflicts or failed policy checks still emits a report and exits zero, so callers must inspect report statuses. No network requests, messages or automatic schedule changes occur.

## Validation

Tests cover inclusive and zero minimum gaps, reversed ordering, leap years, century rules, year rollover, a 300-year span, all six claim-order permutations without majority voting, conflict on either dependency endpoint, claim provenance, invalid configuration/input, output errors and HTML escaping. A zero-day HTML result must display zero rather than unresolved. Repository CI checks race tests, vet, build and generated-report consistency.

This is an educational administrative tool, not historical protocol compliance or a production release approval system. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out. Actual source is preserved in the existing public MIT repository.

Covered RFC 45; next RFC 46. RFC 26 was previously flagged Not Issued.

