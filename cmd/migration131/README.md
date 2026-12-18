# RFC 131: Response to RFC 116: May NWG meeting

## Purpose, history and relevance

Rand reported its 360/65 NCP changes, an experimental login checkout tool, conditional TELNET plans and migration to a PDP-10. It promised to maintain the old connection while another project depended on it. The memo also called for timely working-group reports and participation. This anticipates dependency-aware decommission planning.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc131.txt) · [Current record](https://www.rfc-editor.org/info/rfc131/) · [Metadata](https://www.rfc-editor.org/rfc/rfc131.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: RFC116
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Audit retirement of an old banking API.
2. Check cloud database migration readiness.
3. Separate experimental services from production inventory.

## Selected Go exercise and tradeoffs

A fictional decommission gate: retirement requires replacement readiness, maintenance coverage and zero remaining consumers. Consumers must have unique nonempty IDs. It reports all blocking reasons deterministically. These conservative modern policies are not requirements mandated by RFC 131 and do not prove a real migration is safe.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/migration131
go test -race ./cmd/migration131
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
["consumers remain"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc131/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 131; next numerical document: 132. Batch completion is tracked separately in research/series-progress.json.
