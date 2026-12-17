# RFC 123: Proffered Official ICP

Crocker proposed an ICP family characterized by a well-known odd server socket and a unique pair of byte sizes. A bootstrap connection communicates an even server socket for subsequent duplex communication.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc123.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc123.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: RFC98, RFC101; updated_by: RFC127, RFC143, RFC148; obsoletes: RFC66, RFC80; obsoleted_by: RFC165. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank service bootstrap registries; cloud endpoint configuration; distributed handshake teaching. Selected: Check that service sockets are odd, sizes are nonzero eight-bit values and no socket has competing registrations.

## Scope and tradeoffs

Obsolete protocol. A configuration validator only, with no network or Telnet implementation. Duplicate registrations are rejected even when identical, a modern stricter policy. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/icppair123
go test -race ./cmd/icppair123
go vet ./cmd/icppair123
go build ./cmd/icppair123
```

Actual executed output:

```json
true
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc123/) shows saved Go output; no live Go backend is claimed.
