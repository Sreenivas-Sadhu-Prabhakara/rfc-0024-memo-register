# RFC 133: File Transfer and Error Recovery

## Purpose, history and relevance

Sunberg argued that transactions should receive responses and that the server should terminate exchanges. He suggested recovery at transaction level when boundaries survive, link clearing and resynchronization when they do not, and socket closure as a fallback. He also proposed record access and NCP version discovery. Modern systems likewise need explicit recovery scopes.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc133.txt) · [Current record](https://www.rfc-editor.org/info/rfc133/) · [Metadata](https://www.rfc-editor.org/rfc/rfc133.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: RFC114
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Classify recovery scope in a banking batch transfer.
2. Design cloud stream failure injection.
3. Audit distributed worker retry policy.

## Selected Go exercise and tradeoffs

Pure decision table selecting none, transaction-abort, resynchronize or reconnect from observed error conditions. Boundary-preserving recovery requires a duplex exchange and one affected side. Resynchronization requires flush support; otherwise reconnect. These are conservative educational choices inspired by section 2, not implementation of its proposed interrupt extension. No payment retry, exactly-once guarantee or network action occurs.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/recovery133
go test -race ./cmd/recovery133
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
["transaction-abort","resynchronize","reconnect"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc133/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 133; next numerical document: 134. Batch completion is tracked separately in research/series-progress.json.
