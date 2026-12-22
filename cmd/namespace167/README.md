# RFC 167: Socket conventions reconsidered

Bhushan, Metcalfe and Winett argued against imposing one network-wide subdivision of socket identifiers. Hosts could preserve local uniqueness and repeatability while using different allocation policies. Stable service names, concurrent process instances and access control require distinct treatment.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc167.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc167/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Explore multi-tenant endpoint namespaces.
2. Test cloud agent resource ownership.
3. Separate global identity from local allocation.

## Selected exercise and tradeoffs

A host-local ownership registry keyed by the pair (host, socket). Distinct hosts may reuse a numeric socket; a duplicate on one host fails. Release requires the owner string to match. This is an in-memory policy model, not authenticated access control or a standardized bit-field layout. Caller-provided owner names are not credentials.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/namespace167
go test -race ./cmd/namespace167
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"allocations":2}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc167/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 167; next numerical RFC: 168. Canonical completion: research/series-progress.json.
