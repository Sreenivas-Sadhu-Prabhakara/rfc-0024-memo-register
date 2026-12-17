# RFC 121: Network on-line operators

UCSB online operators exposed network operations and a message convention: an opcode byte, a two-byte bit length and content. Opcode zero is a trailer/NOP with no text and an unpredictable length field.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc121.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc121.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank envelope inspection; cloud command framing; distributed stream metadata teaching. Selected: Parse exactly one three-byte header and normalize NOP length to zero.

## Scope and tradeoffs

Header subset only; does not execute key codes, translate EBCDIC, parse bodies or discover stream boundaries. Treating length bytes as big-endian is an explicit modern codec choice. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/header121
go test -race ./cmd/header121
go vet ./cmd/header121
go build ./cmd/header121
```

Actual executed output:

```json
{"Opcode":1,"Bits":24}
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc121/) shows saved Go output; no live Go backend is claimed.
