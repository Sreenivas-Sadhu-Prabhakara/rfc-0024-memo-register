# RFC 160: RFC brief list

The NIC published a brief numbered RFC list, including explicit gaps and items not yet available in that historical snapshot. RFCs 200 and 999 obsolete this index. A 1971 publication forecast is not authoritative evidence of present availability.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc160.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc160/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC200, RFC999

## Applications

1. Audit an API specification catalog.
2. Check a cloud migration document register.
3. Track numbered learning exercises without silent gaps.

## Selected exercise and tradeoffs

Audit a declared consecutive catalog range, returning missing numbers while preserving explicitly marked not-issued entries. Unique numbers, nonempty titles for issued entries and no title for not-issued entries are required. Maximum range is 1000 numbers. This works on supplied catalog facts, not live publication discovery.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/catalog160
go test -race ./cmd/catalog160
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[161]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc160/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 160; next numerical RFC: 161. Canonical completion: research/series-progress.json.
