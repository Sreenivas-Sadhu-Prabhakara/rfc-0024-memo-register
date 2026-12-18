# RFC 137: Telnet Protocol - a proposed document

## Purpose, history and relevance

The TELNET committee circulated a proposed common Network Virtual Terminal in April 1971. It used seven-bit ASCII in eight-bit bytes, CR LF line endings, initial no-echo behavior and high-bit control signals. It aimed to reduce per-host terminal knowledge. This preliminary design predates later TELNET specifications; its control byte assignments must not be treated as modern TELNET.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc137.txt) · [Current record](https://www.rfc-editor.org/info/rfc137/) · [Metadata](https://www.rfc-editor.org/rfc/rfc137.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: none listed
- updated by: RFC139
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Validate ASCII line framing in a terminal teaching lab.
2. Study chunk boundaries in a cloud console adapter.
3. Reject ambiguous newlines in an offline banking batch import.

## Selected Go exercise and tradeoffs

A bounded ASCII-only CR-LF validator. It counts lines, rejects lone CR or LF and all high-bit bytes, and accepts an unterminated final line. Maximum 4096 bytes is a modern safety bound. This deliberately excludes every TELNET control and negotiation signal, terminal operations and network connection. It validates one data subset, not RFC 137 or modern TELNET compliance; use secure modern remote access for real systems.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/nvt137
go test -race ./cmd/nvt137
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
{"complete_lines":1,"error":null}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc137/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 137; next numerical document: 138. Batch completion is tracked separately in research/series-progress.json.
