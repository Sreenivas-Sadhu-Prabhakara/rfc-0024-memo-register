# RFC 179: Link Number Assignments

McKenzie announced the June 1971 link assignments: control at 0, connections at 2–71, measurement at 191, private experiments at 192–255 and reserved ranges elsewhere. It updates RFC 107. These historical NCP links are not TCP ports or present-day network allocation guidance.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc179.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc179/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC107
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Teach reserved namespace boundaries.
2. Test networking configuration validators.
3. Compare control and data identifiers in cloud architecture.

## Selected exercise and tradeoffs

Classify all 256 link values without performing network operations. Exhaustive tests verify exact category counts and boundaries. This is a historical table inspector, not NCP compliance or a production allocator.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/links179
go test -race ./cmd/links179
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["control","connection","reserved","measurement","private experimental"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc179/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 179; next numerical RFC: 180. Completion: research/series-progress.json.
