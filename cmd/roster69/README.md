# RFC 69: Distribution List Change for MIT

Bhushan requested replacement of the MIT distribution contact in September 1970. This administrative update keeps document circulation accurate.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc69.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc69.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC52; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank change-notice rosters; cloud on-call contact lists; distributed documentation delivery. Selected: Replace one fictional recipient while preserving roster order and the caller input.

## Boundaries and tradeoffs

No historical contacts are used and no messages are sent. Missing, duplicate or already-present replacement entries fail. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/roster69
go test -race ./cmd/roster69
go vet ./cmd/roster69
go build ./cmd/roster69
```

Actual executed Go output:

```json
["team-c","team-b"]
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc69/) is static saved Go output, not a live backend.
