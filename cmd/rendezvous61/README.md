# RFC 61: Note on Interprocess Communication in a Resource Sharing Computer Network

Walden explored process-oriented resource sharing in July 1970, using matched SEND/RECEIVE port pairs and distributed rendezvous rather than permanent host connections.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: RFC62. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc61.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc61.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank request/response matching; cloud job rendezvous; distributed message admission. Selected: Allow a copied payload only when nonempty sender and receiver port pairs agree.

## Tradeoffs and boundaries

RFC 61 is obsolete. No pending table, timeouts, remote routing, authentication or blocking is implemented; this is a predicate and copy exercise. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/rendezvous61
go test -race ./cmd/rendezvous61
go vet ./cmd/rendezvous61
go build ./cmd/rendezvous61
```

Actual output:

```json
"ok"
```

Tests cover matching and mismatching pairs and empty identities. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc61/) displays saved Go output; no live backend is claimed.
