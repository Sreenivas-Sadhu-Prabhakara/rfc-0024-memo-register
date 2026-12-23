# RFC 175: Comments on "Socket Conventions Reconsidered"

Rand agreed that socket conventions needed broader reconsideration but chose zero high-order sixteen bits to accommodate TIP storage. The lower sixteen bits used a fixed program field, a dynamic seven-bit field and direction bit. These were local conventions, not a network-wide mandate.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc175.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc175/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Practice bounded binary layout decoding.
2. Compare local naming conventions.
3. Create networking accounting fixtures.

## Selected exercise and tradeoffs

A codec for that historical local layout: program 0–255, dynamic tag 0–127, polarity 0–1. Reject nonzero upper sixteen bits on decode. Initial contact uses dynamic tag zero in the demo. No endpoint reservation, authentication, NCP or modern port semantics.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/layout175
go test -race ./cmd/layout175
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
10753
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc175/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 175; next numerical RFC: 176. Completion: research/series-progress.json.
