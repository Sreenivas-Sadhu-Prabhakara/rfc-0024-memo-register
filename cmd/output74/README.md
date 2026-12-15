# RFC 74: Specifications for Network Use of the UCSB On-Line System

White documented UCSB OLS network access, input streams and three output classes in October 1970. The input declaration can suppress classes the client cannot use.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc74.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc74.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC217, RFC225; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank response projection teaching; cloud bandwidth filtering; networking capability negotiation. Selected: Evaluate the three high-order suppression bits for an output class.

## Boundaries and tradeoffs

No OLS login, credentials, graphics, record parser or historical service access. Lower five bits are ignored as in the described declaration; invalid classes fail. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/output74
go test -race ./cmd/output74
go vet ./cmd/output74
go build ./cmd/output74
```

Actual executed Go output:

```json
true
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc74/) is static saved Go output, not a live backend.
