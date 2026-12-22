# RFC 163: Data transfer protocols

Cerf separated moving a data stream from interpreting its content and discussed ordered packaging and explicit end-of-file indications. The memo left actual format protocols for further work. Connection closure need not be the only possible file boundary.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc163.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc163/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test framed banking batch imports.
2. Explore cloud stream termination.
3. Separate transport framing from application interpretation.

## Selected exercise and tradeoffs

A modern teaching frame with a two-byte big-endian length, up to 4096 payload bytes and an explicit zero-length terminal frame. Decode requires one terminal frame and no trailing bytes, rejecting truncation. Zero-length data records are unavailable by this choice. This format is invented for the exercise, not specified by RFC 163 or compatible with historical DTP.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/framing163
go test -race ./cmd/framing163
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
"fictional-record"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc163/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 163; next numerical RFC: 164. Canonical completion: research/series-progress.json.
