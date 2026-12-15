# RFC 70: Note on Padding

Crocker analyzed padding in October 1970, isolating the low-order set bit and locating it through shifts, hardware or modular lookup tables.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc70.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc70.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC228; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank binary field inspection; cloud bitmap diagnostics; networking padding education. Selected: Isolate the least-significant set bit using unsigned 64-bit arithmetic.

## Boundaries and tradeoffs

Does not decode complete historical padding or implement the modular lookup method. Rejects zero; uint64 arithmetic intentionally wraps. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/padding70
go test -race ./cmd/padding70
go vet ./cmd/padding70
go build ./cmd/padding70
```

Actual executed Go output:

```json
8
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc70/) is static saved Go output, not a live backend.
