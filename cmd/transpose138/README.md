# RFC 138: Status report on proposed Data Reconfiguration Service

## Purpose, history and relevance

The Data Reconfiguration Service proposed named forms to adapt streams to existing applications, rather than forcing every application to change format. Its Form Machine included typed fields, lengths, replication, conditions, reordering and control flow; an appendix explicitly debated ambiguous semantics. The idea resembles an integration adapter or ETL stage today.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc138.txt) · [Current record](https://www.rfc-editor.org/info/rfc138/) · [Metadata](https://www.rfc-editor.org/rfc/rfc138.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Reorder a fictional fixed-width banking export.
2. Adapt cloud log record layouts.
3. Build format compatibility fixtures for distributed consumers.

## Selected Go exercise and tradeoffs

A strict fixed-width ASCII field transposition exercise inspired by the transposition example. Widths must be positive, sum to the input byte length and fit 4096 bytes. Output order must be a permutation of all field indices. Validation precedes output, preventing partial transformations. No padding or truncation, EBCDIC, Form Machine parser, loops, persistent forms or network service is implemented. Strict lossless permutation is simpler to audit but less expressive than DRS.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/transpose138
go test -race ./cmd/transpose138
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
"USDACCT0042000125"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc138/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 138; next numerical document: 139. Batch completion is tracked separately in research/series-progress.json.
