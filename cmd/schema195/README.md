# RFC 195: Data computers-data descriptions and access language

Mealy argued that heterogeneous data computers need stored descriptions of representation and structure, reconfiguration and an access language independent of physical organization. Partial-file access and conversion should use explicit metadata rather than hidden assumptions. It is a design discussion, not a settled data language.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc195.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc195/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Validate banking data adapter schemas.
2. Read heterogeneous cloud inventory records.
3. Teach explicit representation metadata.

## Selected exercise and tradeoffs

Read a named field from a fictional record using a supplied schema with text or decimal types. Decimal requires optional leading minus and ASCII digits, then checked int64 parsing. Missing fields, unknown types and invalid numeric representations fail. No database, storage compiler or complete representation-independent language.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/schema195
go test -race ./cmd/schema195
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
125
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc195/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 195; next numerical RFC: 196. Completion: research/series-progress.json.
