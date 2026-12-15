# RFC 72: Proposed Moratorium on Changes to Network Protocol

Bressler proposed a moratorium on efficiency-only changes while sites completed workable implementations. Major design problems and extensions could still be discussed.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc72.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc72.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank API change freezes; cloud release governance; distributed schema change review. Selected: Classify changes as deferred or eligible for human review during a freeze.

## Boundaries and tradeoffs

Administrative policy exercise, not a protocol. Review eligibility never means automatic approval. Freeze duration and calendar management are out of scope. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/freeze72
go test -race ./cmd/freeze72
go vet ./cmd/freeze72
go build ./cmd/freeze72
```

Actual executed Go output:

```json
"defer"
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc72/) is static saved Go output, not a live backend.
