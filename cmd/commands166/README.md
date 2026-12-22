# RFC 166: Data Reconfiguration Service: An implementation specification

The DRS specification proposed reusable named forms to adapt data streams, plus commands that may be abbreviated to a unique prefix. It includes connection setup, form storage and a Form Machine. This anticipates integration adapters but is not a current production format recommendation.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc166.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc166/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Teach command abbreviation ambiguity.
2. Build an offline integration-console helper.
3. Test command namespaces for cloud tools.

## Selected exercise and tradeoffs

Resolve unique uppercase command prefixes from the eight listed DRS commands. Ignore embedded ASCII spaces as described for commands; reject empty, unknown or ambiguous prefixes. The resolver does not parse parameters, run forms, establish connections or implement the full grammar. Case sensitivity is an explicit simplifying policy.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/commands166
go test -race ./cmd/commands166
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
"LISTFORM"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc166/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 166; next numerical RFC: 167. Canonical completion: research/series-progress.json.
