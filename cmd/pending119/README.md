# RFC 119: Network Fortran Subprograms

Krilanovich documented UCSB Fortran wrappers around NCP in April 1971. A completion-code variable identifies a socket; a wait can time out with code 252 while the operation remains pending.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc119.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc119.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank API timeout interpretation; cloud asynchronous jobs; distributed completion tracking. Selected: Model start, timeout and later completion without treating timeout as cancellation.

## Scope and tradeoffs

No Fortran ABI, actual waits or NCP. Pending state must be checked, not code alone. No automatic payment retry; real systems need idempotency and reconciliation. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/pending119
go test -race ./cmd/pending119
go vet ./cmd/pending119
go build ./cmd/pending119
```

Actual executed output:

```json
{"Pending":true,"Code":252}
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc119/) shows saved Go output; no live Go backend is claimed.
