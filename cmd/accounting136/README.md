# RFC 136: Host accounting and administrative procedures

## Purpose, history and relevance

Kahn offered a working discussion of Host accounting and administration, explicitly not a settled position. It separated subnet and host cost responsibilities, asked about charging and access, and suggested duplication or verification of accounting information. It deferred standard automated procedures until manual practices stabilized. These issues remain relevant to cloud usage reconciliation.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc136.txt) · [Current record](https://www.rfc-editor.org/info/rfc136/) · [Metadata](https://www.rfc-editor.org/rfc/rfc136.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Reconcile cloud usage snapshots.
2. Detect duplicated banking API metering events.
3. Audit ownership of shared network cost records.

## Selected Go exercise and tradeoffs

Offline usage ledger reconciliation by host. Unique event IDs, nonempty host names and nonnegative integer units are required; additions check int64 overflow. Compare summed events to declared host totals and report mismatches sorted by host, including missing totals. Units are fictional usage units, not currency. No tariffs, billing, authentication, taxes or financial settlement are implemented.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/accounting136
go test -race ./cmd/accounting136
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
[{"Host":"cloud-b","Recorded":5,"Declared":4,"HasDeclaration":true}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc136/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 136; next numerical document: 137. Batch completion is tracked separately in research/series-progress.json.
