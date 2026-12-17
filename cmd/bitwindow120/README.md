# RFC 120: Network PL1 subprograms

The companion PL/I bindings describe typed buffers, bit counts and optional bit offsets. Like the Fortran bindings, waiting and operation completion are distinct.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc120.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc120.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank binary-message boundaries; cloud serialization buffers; distributed adapter validation. Selected: Validate a bit window against supplied capacity using subtraction to avoid addition overflow.

## Scope and tradeoffs

Models bounds only, not PL/I memory, network transfer or historical completion codes. Nonpositive length is a no-op after validating buffer dimensions. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/bitwindow120
go test -race ./cmd/bitwindow120
go vet ./cmd/bitwindow120
go build ./cmd/bitwindow120
```

Actual executed output:

```json
24
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc120/) shows saved Go output; no live Go backend is claimed.
