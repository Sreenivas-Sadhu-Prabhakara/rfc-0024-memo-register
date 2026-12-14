# RFC 64: Getting rid of marking

Elie described marking overhead and host-word alignment costs in July 1970, proposing interface counters to separate the 32-bit leader from text. The archived text notes additional hardware diagrams.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc64.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc64.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank binary format overhead analysis; cloud serialization planning; networking word-alignment teaching. Selected: Compute padding to place text after a leader on the next host word boundary.

## Tradeoffs and boundaries

Arithmetic only, not the proposed interface hardware, bit transmission or performance benchmark. No claim to reproduce the unavailable diagrams in the text archive. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/alignment64
go test -race ./cmd/alignment64
go vet ./cmd/alignment64
go build ./cmd/alignment64
```

Actual output:

```json
{"leader_padding_bits":4}
```

Tests cover 24-, 32- and 36-bit words, zero size and invalid dimensions. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc64/) displays saved Go output; no live backend is claimed.
