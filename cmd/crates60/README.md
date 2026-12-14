# RFC 60: A Simplified NCP Protocol

Kalin proposed duplex links with circulating crates in July 1970, so capacity and worst-case storage can be counted explicitly. Optional recovery and growth mechanisms extend a minimal design.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc60.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc60.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank message budget teaching; cloud token pools; distributed in-flight conservation. Selected: Move tokens between local, in-transit and remote counts without changing their total.

## Tradeoffs and boundaries

The three counters abstract token location, not the RFC four-state buffer cycle. No network, RFDL, recovery, or wire compliance. Pool state is trusted and single-threaded. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/crates60
go test -race ./cmd/crates60
go vet ./cmd/crates60
go build ./cmd/crates60
```

Actual output:

```json
{"Local":1,"Transit":0,"Remote":1}
```

Tests cover full round trip conservation and rejected empty-source transfer without mutation. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc60/) displays saved Go output; no live backend is claimed.
