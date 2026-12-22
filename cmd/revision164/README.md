# RFC 164: Minutes of Network Working Group meeting, 5/16 through 5/19/71

The May NWG meeting minutes gathered site reports and technical discussions. Their preface says later chronological statements supersede earlier schedules and tasks, and warns that the notes are not a complete standalone account. This is useful provenance guidance, not a new protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc164.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc164/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Track banking platform decision revisions.
2. Audit cloud cutover schedule changes.
3. Summarize engineering action logs.

## Selected exercise and tradeoffs

Fold fictional task revisions by explicit increasing sequence per task. Return the latest value sorted by task ID; reject duplicate or regressing sequence values and missing identities. Input order is assumed chronological; the sequence is a modern explicit ordering aid. The tool does not infer historical dates or resolve contradictory evidence automatically.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/revision164
go test -race ./cmd/revision164
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Task":"launch","Sequence":2,"Value":"July"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc164/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 164; next numerical RFC: 165. Canonical completion: research/series-progress.json.
