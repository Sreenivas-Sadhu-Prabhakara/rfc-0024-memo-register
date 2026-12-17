# RFC 122: Network specifications for UCSB's Simple-Minded File System

White specified a network-accessible sequential file service with allocation, update, retrieval, replacement and naming. Case and ASCII/EBCDIC convenience differences do not create distinct filenames.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc122.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc122.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: RFC217, RFC269, RFC399, RFC431; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank import-name validation; cloud object-key collision teaching; distributed file catalogs. Selected: Validate the 1–36 character ASCII subset and canonicalize letters to uppercase.

## Scope and tradeoffs

No EBCDIC decoding, passwords, storage service or full SMFS protocol. Spaces are preserved; this is not a recommendation to canonicalize arbitrary production identifiers. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/filename122
go test -race ./cmd/filename122
go vet ./cmd/filename122
go build ./cmd/filename122
```

Actual executed output:

```json
"FILE NUMBER 1"
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc122/) shows saved Go output; no live Go backend is claimed.
