# RFC 73: Response to NWG/RFC 67

Crocker favored implementing the agreed protocol and gaining operational experience before optional changes, while recognizing future efficiency and reliability improvements.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc73.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc73.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank API evidence reviews; cloud optimization backlogs; distributed-system experiment planning. Selected: Distinguish necessary changes from optional changes lacking operational observations.

## Boundaries and tradeoffs

Sample count is a modern teaching input, not a quality measure or statistical proof. Nothing automatically authorizes a change. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/evidence73
go test -race ./cmd/evidence73
go vet ./cmd/evidence73
go build ./cmd/evidence73
```

Actual executed Go output:

```json
"gather-operational-evidence"
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc73/) is static saved Go output, not a live backend.
