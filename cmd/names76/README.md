# RFC 76: Connection by name: User oriented protocol

Bouknight, Madden and Grossman proposed connection by symbolic name so users need not manage socket numbers. The proposal distinguishes available, unavailable and absent targets and includes a terminal control language.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc76.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc76.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank service catalogs; cloud service discovery teaching; distributed symbolic endpoint lookup. Selected: Resolve an exact symbolic name in an in-memory directory.

## Boundaries and tradeoffs

No RFSNL/AORP encoding, dynamic availability, name grammar, DNS, retries or authentication. Missing names fail closed; exact matching is a modern simplification. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/names76
go test -race ./cmd/names76
go vet ./cmd/names76
go build ./cmd/names76
```

Actual executed Go output:

```json
"sandbox-endpoint"
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc76/) is static saved Go output, not a live backend.
