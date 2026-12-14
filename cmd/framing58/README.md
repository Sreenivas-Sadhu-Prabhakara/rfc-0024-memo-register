# RFC 58: Logical Message Synchronization

Skinner raised logical versus physical framing and false synchronization in June 1970 without prescribing a solution.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc58.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc58.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank event framing; cloud log corruption teaching; distributed stream parsing. Selected: Two-byte byte-count prefixes with a 1024-byte frame limit; arbitrary read chunks are supported.

## Tradeoffs and boundaries

Modern format, no historical encoding or resynchronization guarantee; accumulated output has no total-memory bound. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
printf '\000\003abc' | go run ./cmd/framing58
go test -race ./cmd/framing58
go vet ./cmd/framing58
go build ./cmd/framing58
```

Actual output:

```json
["YWJj"]
```

Tests cover fragmented reads, truncated headers/payloads, oversize frames, empty stream. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc58/) displays saved Go output; no live backend is claimed.
