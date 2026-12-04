# RFC 43 workshop pre-read checker

RFC 43, **Proposed Meeting**, is an administrative notice by A. G. Nemeth, dated 8 April 1970 in the text. It proposes an 8 May 1970 workshop at MIT Lincoln Laboratory on LIL (Local Interaction Language), the Terminal Support Processor, programmable I/O handlers, graphics tree structures and interactive programs over the ARPA network. It promises a working document about a week in advance. It does not specify a language grammar or network protocol.

Official text and current metadata read on 2026-12-04:
- https://www.rfc-editor.org/rfc/rfc43.txt
- https://www.rfc-editor.org/info/rfc43/
- https://www.rfc-editor.org/rfc/rfc43.json

Status/category **UNKNOWN**, Legacy stream; no updates, updated-by, obsoletes or obsoleted-by relationships are listed. The metadata gives April 1970 (the info page displays 1 April), while the text header says 8 April. We preserve that distinction. This notice predates the IETF. It is not a production protocol recommendation.

Three applications inspired by it:
1. Banking API integration workshop pre-read dispatch audits.
2. Cloud architecture review document-revision checks.
3. Distributed-systems incident-drill preparation packets.

Selected exercise: a deterministic, offline Go checker of recorded document dispatches. The transferable idea is preparing shared context before a technical working session. The exact lead-time hours, required revisions, participant roster and snapshot rules are modern educational policy choices, not requirements imposed by RFC 43. No LIL interpreter or TSP emulation is invented.

## Run

Go 1.22+; standard library only. From the repository root:

```sh
go run ./cmd/workshop43 < cmd/workshop43/workshop.json
go run ./cmd/workshop43 -html < cmd/workshop43/workshop.json > docs/rfc43/index.html
go test -race ./...
go vet ./...
go build ./...
```

[Hosted static example](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc43/). It has no live Go backend; custom inputs run through the CLI. MIT licensed under the repository LICENSE.

## Behavior and limits

Input is one JSON object with:
- title: a trimmed 1–100 byte label.
- meeting_at and as_of: dated RFC3339 timestamps with seconds, a known explicit offset (Z or numeric), and up to 9 fractional digits. Unknown offset -00:00, invalid dates, leap seconds and UTC years outside 1900..9999 are rejected. All output timestamps are UTC. The supplied snapshot makes results reproducible; the machine clock is never consulted.
- lead_hours: integer 1..8760. Deadline = meeting instant minus this many elapsed hours, not calendar days.
- documents: 1..20 unique IDs with required version labels.
- participants: 1..100 unique names, each requiring 1..20 distinct known document IDs.
- dispatches: 0..2000 entries naming a required participant/document pair, sent version and sent_at. At most one entry per pair; reconcile repeated attempts upstream. A dispatch after as_of is rejected, because it cannot be evidence at that snapshot.

Document IDs, version labels and participant names are trimmed 1–100 byte strings. Versions are opaque labels compared for equality, not ordered. The JSON reader rejects unknown fields, trailing values and input above 64 KiB. All collection bounds remain subject to that total limit.

Rows follow participant order and then each participant's document order:
- on time: required revision recorded at or before the inclusive deadline.
- late: required revision recorded after the deadline.
- outdated: recorded revision differs, regardless of dispatch timing.
- pending: no record and snapshot is before the deadline.
- missing: no record and snapshot is at or after the deadline.

The fixture includes five requirements: two on time (one exactly at the deadline in a different timezone), one late by a nanosecond, one outdated and one missing. Counts are mutually exclusive requirement counts, not participant-readiness scores.

Tradeoff: deterministic timestamps and explicit revisions make preparation gaps visible, but recorded dispatch proves neither receipt nor reading, attendance, understanding or approval. The tool performs no delivery tracking, sends no email, books no meetings, and makes no network requests. A report containing gaps still exits zero; invalid input exits nonzero. It is an educational administrative tool, not historical standards compliance or a production approval gate.

## Validation

Tests cover the inclusive deadline at ±1 nanosecond, equivalent timezone offsets, year rollover, pending/missing snapshot boundary, outdated priority, future-dispatch rejection, invalid and unknown-offset timestamps, duplicate/dangling requirements, stable row order and counts, strict CLI input, output errors and HTML escaping. GitHub Actions runs repository-wide race tests, vet, build, and generated-report consistency checks.

Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out. Actual source is checked into the existing public MIT repository.

Covered RFC 43; next RFC 44. RFC 26 was previously flagged Not Issued.

