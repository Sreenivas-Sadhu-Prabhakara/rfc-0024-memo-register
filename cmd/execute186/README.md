# RFC 186: Network graphics loader

Michener described a graphics loader that accepts display programs, supports updates and repeated execution, and stops repeated execution at the first error to preserve state and avoid floods of errors. It is specific to the PDP-10 and LDS-1 environment.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc186.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc186/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test fail-fast batch orchestration.
2. Model cloud render job retries without side effects.
3. Teach preservation of first failure evidence.

## Selected exercise and tradeoffs

A pure execution-loop simulator consuming predeclared outcomes. Zero or negative repeat count means one attempt; positive count is bounded to 1000. Stop at the first failure and retain its index; reject insufficient supplied outcomes before running. This does not execute user code, emulate hardware, implement the loader protocol or claim a real two-second timeout.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/execute186
go test -race ./cmd/execute186
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Attempts":2,"FailedAt":1}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc186/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 186; next numerical RFC: 187. Completion: research/series-progress.json.
