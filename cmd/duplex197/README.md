# RFC 197: Initial Connection Protocol - Reviewed

Shoshani and Harslem reconsidered ICP and proposed explicit accept/refuse commands for simplex and duplex requests. Atomic duplex acceptance avoids one half succeeding while the other fails. These were proposed changes, not the existing Host-Host protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc197.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc197/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Model paired cloud channel admission.
2. Teach atomic banking workflow prerequisites.
3. Test resource reservation failure paths.

## Selected exercise and tradeoffs

Reserve two distinct local endpoint IDs atomically in an in-memory registry. If either is occupied or empty, neither is added. This models one all-or-nothing principle, without historical command encoding, socket gender, byte sizes, authentication or actual connections.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/duplex197
go test -race ./cmd/duplex197
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"receive-channel":true,"send-channel":true}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc197/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 197; next numerical RFC: 198. Completion: research/series-progress.json.
