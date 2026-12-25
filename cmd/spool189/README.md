# RFC 189: Interim NETRJS specifications

Braden documented interim NETRJS remote job entry, separating operator control from reader, printer and punch streams. Accepted jobs survived an input failure while the partially spooled job was discarded. It obsoletes 88, is updated by 283 and obsoleted by 599; these are historical job-service semantics.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc189.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc189/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: RFC283
- obsoletes: RFC88
- obsoleted by: RFC599

## Applications

1. Teach banking batch acknowledgement boundaries.
2. Model cloud job ingestion recovery.
3. Test distinction between accepted and partial work.

## Selected exercise and tradeoffs

An in-memory spool ledger: begin one job, acknowledge it into a durable-in-the-model accepted list, or discard the current partial job on failure. Duplicate names and out-of-order operations fail. The accepted list survives the simulated failure only within memory; no real durability, job execution, retry or complete NETRJS implementation.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/spool189
go test -race ./cmd/spool189
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Current":"","Accepted":["accepted-job"]}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc189/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 189; next numerical RFC: 190. Completion: research/series-progress.json.
