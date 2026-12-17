# RFC 126: Graphics Facilities at Ames Research Center

McConnell inventoried diverse Ames graphics devices and described a device-independent intermediate language translated into device-specific orders. Some facilities were current and others planned.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc126.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc126.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank dashboard capability inventories; cloud renderer selection; distributed client compatibility. Selected: Find missing required capabilities in a supplied fictional device inventory.

## Scope and tradeoffs

Administrative inventory tool, not an assertion about historical device capabilities. Does not select drivers or prove interoperability; requirement order is preserved. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/capabilities126
go test -race ./cmd/capabilities126
go vet ./cmd/capabilities126
go build ./cmd/capabilities126
```

Actual executed output:

```json
["color"]
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc126/) shows saved Go output; no live Go backend is claimed.
