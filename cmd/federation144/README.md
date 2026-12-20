# RFC 144: Data sharing on computer networks

Shoshani compared centralized, standardized, integrated and unified data management approaches. The paper discusses retaining local systems, common languages, failure isolation, translation costs and contradictory data, including examples involving bank branches. These are architecture tradeoffs rather than a prescribed protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc144.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc144/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published April 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Reconcile fictional bank branch records.
2. Merge cloud configuration snapshots.
3. Explore federated data conflicts.

## Selected exercise and tradeoffs

Offline federated-record merge. Records are sorted by key; equal values from different sources agree, conflicting values fail without partial output. Repeated source/key observations are rejected. Rejecting conflicts is a deliberate policy, not a distributed consistency algorithm or availability guarantee.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/federation144
go test -race ./cmd/federation144
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
[{"Source":"merged","Key":"product","Value":"savings"}]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc144/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 144. Next numerical RFC: 145. Series completion is tracked in research/series-progress.json.
