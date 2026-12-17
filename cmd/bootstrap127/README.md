# RFC 127: Comments on RFC 123

Postel interpreted RFC 123 as an NCP exchange, separating bootstrap socket delivery and closure from final duplex setup and allocation. Its printed timing layout later attracted an erratum report.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc127.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc127.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: RFC123; updated_by: RFC151; obsoletes: none; obsoleted_by: RFC145. Technical erratum 8222 is Reported, not Verified. It proposes a blank line to clarify that STR replies follow RTS rather than being simultaneous; this model does not adopt it as an authoritative correction.

## Three applications and selected exercise

Bank session trace reviews; cloud bootstrap diagnostics; distributed sequencing exercises. Selected: Check a reduced open/allocate/socket/close bootstrap trace in a declared educational order.

## Scope and tradeoffs

Obsolete protocol. This four-event abstraction does not implement the full diagram, simultaneous exchanges, link fields or final duplex phase; rejects prefixes as incomplete. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/bootstrap127
go test -race ./cmd/bootstrap127
go vet ./cmd/bootstrap127
go build ./cmd/bootstrap127
```

Actual executed output:

```json
true
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc127/) shows saved Go output; no live Go backend is claimed.
