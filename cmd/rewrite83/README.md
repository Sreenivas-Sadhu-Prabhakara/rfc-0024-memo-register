# RFC 83: Language-machine for data reconfiguration

Anderson, Harslem and Heafner proposed a syntax-driven Form Machine using ordered replacement rules. Matching a rule consumes input and emits output; priority restarts at the highest rule after success.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc83.txt), [metadata](https://www.rfc-editor.org/rfc/rfc83.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank sandbox field conversion; cloud log transformation; distributed data adapters. Selected: Apply ordered literal-prefix replacements with input, rule and output bounds.

## Scope and tradeoffs

Byte-string subset only: no full grammar, EBCDIC, numeric terms or context variables. Empty patterns are rejected to guarantee input progress. Unmatched input fails closed and returns no partial output. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/rewrite83
go test -race ./cmd/rewrite83
go vet ./cmd/rewrite83
go build ./cmd/rewrite83
```

Actual Go output:

```json
"XBA"
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc83-example/): saved Go output, not a live Go backend.
