# RFC 192: Some factors which a Network Graphics Protocol must consider

Watson argued for graphics mechanisms that accommodate both simple terminals and richer interactive systems. Modular support levels, portability, attention handling and picture structure matter alongside drawing primitives. The paper is a design discussion, not a single complete wire protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc192.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc192/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Audit banking dashboard client requirements.
2. Select compatible cloud consoles.
3. Explore capability-based adapter design.

## Selected exercise and tradeoffs

Given explicit required capabilities, return eligible fictional terminals sorted by ID. Validate all terminal identities and capability names, rejecting duplicates. Selection is exact set inclusion, not a performance benchmark or an assertion that a simple device can emulate every advanced feature.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/capabilities192
go test -race ./cmd/capabilities192
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["fictional-console"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc192/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 192; next numerical RFC: 193. Completion: research/series-progress.json.
