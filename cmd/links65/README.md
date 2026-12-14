# RFC 65: Comments on Host/Host Protocol document #1

Walden commented on host protocol in August 1970: separate leader and text, use directories, simplify link lookup with a bounded global namespace, and consider end-to-end acknowledgments.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc65.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc65.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank connection-slot planning; cloud handle allocation; distributed resource registry teaching. Selected: Allocate the first free symbolic slot and reuse explicitly freed slots.

## Tradeoffs and boundaries

A shared namespace simplifies lookup but caps total active destinations. No pseudo-link wire field, acknowledgment protocol, concurrency or stale-handle protection. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/links65
go test -race ./cmd/links65
go vet ./cmd/links65
go build ./cmd/links65
```

Actual output:

```json
["bank-api","cloud-worker"]
```

Tests cover exhaustion, distinct assignments and reuse after release. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc65/) displays saved Go output; no live backend is claimed.
