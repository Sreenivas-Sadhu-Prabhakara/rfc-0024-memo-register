# RFC 149: Best Laid Plans

Crocker revised the May NWG meeting agenda when Roberts could no longer attend the originally planned session. He also corrected a reading reference from 113 to 131. Administrative changes need explicit scope and protection against applying a revision to the wrong version.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc149.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc149/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC140
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Revise a banking architecture review agenda.
2. Track cloud cutover workshop changes.
3. Practice optimistic concurrency on documents.

## Selected exercise and tradeoffs

A guarded agenda move: relocate one uniquely named topic only when its current session matches the expected session. Returns a copy and rejects missing, duplicated or stale targets. This is a useful administrative tool inspired by the memo, not a protocol or a recreation of the whole meeting.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/agenda149
go test -race ./cmd/agenda149
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Topic":"Network Planning","Session":"Tuesday evening"}]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc149/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 149; next numerical RFC: 150. Completion is tracked in research/series-progress.json.
