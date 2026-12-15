# RFC 71: Reallocation in Case of Input Error

Schipper described recovery from an input error: stop allocation, drain the link, wait for return after outstanding acknowledgment, then allocate afresh.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc71.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc71.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. All batch numbers are issued. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank stream recovery gates; cloud consumer restart barriers; distributed drain-state teaching. Selected: A single-threaded error/RFNM/return/reallocation state gate.

## Boundaries and tradeoffs

No wire commands or asynchronous network. Outstanding state is supplied initially. This models ordering only, not full flow control. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in source to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/barrier71
go test -race ./cmd/barrier71
go vet ./cmd/barrier71
go build ./cmd/barrier71
```

Actual executed Go output:

```json
{"Draining":false,"Outstanding":false,"Returned":false}
```

Tests are in main_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc71/) is static saved Go output, not a live backend.
