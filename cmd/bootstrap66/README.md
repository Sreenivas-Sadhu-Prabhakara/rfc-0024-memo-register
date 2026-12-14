# RFC 66: NIC - third level ideas and other noise

Crocker recorded August 1970 third-level dial-up ideas: a bootstrap contact returns an even 32-bit server socket, paired with its successor, before data connections are established. Console encoding is also discussed.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: RFC80, RFC93; obsoletes: none; obsoleted_by: RFC123. Erratum 1772, editorial and Held for Document Update, corrects a spelling error in the opening paragraph.

[Official text](https://www.rfc-editor.org/rfc/rfc66.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc66.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank sandbox session metadata; cloud bootstrap validation; distributed endpoint-pair teaching. Selected: Validate an exactly four-byte even receive-socket reply and derive its send partner.

## Tradeoffs and boundaries

Obsolete historical protocol; no login service, network, credentials or console implementation. Zero is accepted because this validator checks only width and parity, not allocation policy. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/bootstrap66
go test -race ./cmd/bootstrap66
go vet ./cmd/bootstrap66
go build ./cmd/bootstrap66
```

Actual output:

```json
[2,3]
```

Tests cover reply width, odd rejection and maximum even value. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc66/) displays saved Go output; no live backend is claimed.
