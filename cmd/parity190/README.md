# RFC 190: DEC PDP-10-IMLAC communications system

Deutsch described an operational TENEX–IMLAC display interface with textual display areas, cursor handling and teletype simulation. Its serial messages use seven information bits and a high-order even-parity bit. This is a machine-specific historical interface, not a modern network standard.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc190.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc190/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Practice legacy terminal adapter correctness.
2. Teach serial parity in networking.
3. Build cloud console protocol fixtures.

## Selected exercise and tradeoffs

Encode seven-bit values with even parity and decode only valid eight-bit characters. Exhaustive tests cover all 128 values and every single-bit corruption. No serial connection, JSYS calls, display command execution or hardware emulation. Parity detects some corruption but supplies no authentication or comprehensive integrity guarantee.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/parity190
go test -race ./cmd/parity190
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"encoded":65,"input":65}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc190/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 190; next numerical RFC: 191. Completion: research/series-progress.json.
