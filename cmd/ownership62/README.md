# RFC 62: Systems for Interprocess Communication in a Resource Sharing Computer Network

Walden revised the IPC study in August 1970 and distinguished passing a port number from transferring a port. The old process must stop using a transferred port; the paper also discusses process-driven flow control and mobility.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: RFC61; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc62.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc62.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank worker ownership handoff; cloud resource lease teaching; distributed stale-owner rejection. Selected: Transfer symbolic ownership using actor and generation checks.

## Tradeoffs and boundaries

Generation counters are a modern educational addition. No distributed consensus, durable fencing, authenticated capabilities or full IPC implementation. Single-threaded model only. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/ownership62
go test -race ./cmd/ownership62
go vet ./cmd/ownership62
go build ./cmd/ownership62
```

Actual output:

```json
{"Owner":"worker-b","Generation":1}
```

Tests cover successful transfers, stale actor/generation rejection and unchanged state on failure. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc62/) displays saved Go output; no live backend is claimed.
