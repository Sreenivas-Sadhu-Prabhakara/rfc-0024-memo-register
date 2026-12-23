# RFC 171: The Data Transfer Protocol

The DTP proposal separated transfer framing from application semantics, offering indefinite, transparent and counted modes plus capability exchange. The transparent mode doubles the historical DLE byte 0x90 and terminates with DLE ETX. It updates 114, is updated by 238 and obsoleted by 264.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc171.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc171/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC114
- updated by: RFC238
- obsoletes: none listed
- obsoleted by: RFC264

## Applications

1. Test escaping in binary adapter lessons.
2. Explore cloud stream record boundaries.
3. Build fictional banking batch framing fixtures.

## Selected exercise and tradeoffs

Encode/decode one bounded transparent data transaction: B1, escaped payload, 0x90 0x03. Maximum payload 4096 bytes is a modern bound. Reject malformed escapes, truncation and trailing bytes. Only this framing subset is modeled; no handshake, counted mode, recovery or full DTP compliance. The prose’s B0 reference for transparent control conflicts with its table B9; this lab implements B1 only.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/transparent171
go test -race ./cmd/transparent171
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"frame":"b1419090039003","payload":"419003"}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc171/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 171; next numerical RFC: 172. Completion: research/series-progress.json.
