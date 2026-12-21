# RFC 155: ARPA Network mailing lists

North published updated ARPA Network distribution lists, replacing RFC 95; RFC 168 later replaced this list. Mailing rosters were operational infrastructure for sharing specifications. Historical names and addresses should not be treated as current contact information.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc155.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc155/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: RFC95
- obsoleted by: RFC168

## Applications

1. Audit banking platform notification rosters.
2. Review cloud on-call distribution changes.
3. Track open-source maintainer roles.

## Selected exercise and tradeoffs

A fictional role-based distribution diff. Nonempty unique IDs and nonempty roles are required; produce sorted additions, removals and changed-role IDs. It sends no messages, stores no real contact data and does not reproduce the historic address list. Exact IDs simplify auditing but require stable identity conventions.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/roster155
go test -race ./cmd/roster155
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Added":["site-b"],"Removed":[],"Changed":["site-a"]}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc155/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 155; next numerical RFC: 156. Completion is tracked in research/series-progress.json.
