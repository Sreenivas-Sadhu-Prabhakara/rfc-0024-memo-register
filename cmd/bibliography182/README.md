# RFC 182: Compilation of list of relevant site reports

North requested site bibliographies and future-report distribution to build a centralized NIC reference collection. Requests from outside the network could receive ordering information or referral rather than copies. This administrative memo highlights provenance and availability as separate catalog concerns.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc182.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc182/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Collect banking architecture references.
2. Build cloud engineering report catalogs.
3. Audit open-source document provenance.

## Selected exercise and tradeoffs

Merge a fictional bibliography by (site, report ID). Identical duplicate entries collapse; conflicting titles for the same identity fail atomically. Sort by site then report ID and preserve the input. No report retrieval or redistribution occurs.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/bibliography182
go test -race ./cmd/bibliography182
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Site":"fictional-site","ID":"R1","Title":"Integration study"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc182/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 182; next numerical RFC: 183. Completion: research/series-progress.json.
