# RFC 161: Solution to the race condition in the ICP

Shoshani proposed avoiding ICP socket-reuse races by using U+2 and U+3 for subsequent connections, rather than relying on host-specific queuing or close notification. This separates bootstrap and data endpoints while preserving the lower-level protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc161.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc161/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Model separate bootstrap and data channels.
2. Test endpoint arithmetic in networking lessons.
3. Explore lifecycle isolation in cloud agents.

## Selected exercise and tradeoffs

Compute distinct bootstrap and data socket numbers from an even 32-bit user socket, rejecting overflow and wrong parity. Checks cover boundary values. This isolates the arithmetic idea; it does not establish connections, implement an NCP or prove all handshake races absent.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/sockets161
go test -race ./cmd/sockets161
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Bootstrap":100,"Receive":102,"Send":103}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc161/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 161; next numerical RFC: 162. Canonical completion: research/series-progress.json.
