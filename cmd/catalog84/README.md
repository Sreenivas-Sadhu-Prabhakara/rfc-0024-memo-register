# RFC 84: List of NWG/RFC's 1-80

North cataloged early RFCs with titles, authors, dates and NIC identifiers. A catalog is a historical inventory, not evidence that every numeric position is issued or a modern status authority.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc84.txt), [metadata](https://www.rfc-editor.org/rfc/rfc84.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank document inventory; cloud standards coverage; distributed knowledge catalogs. Selected: Report missing numbers in a supplied bounded integer inventory.

## Scope and tradeoffs

Gaps mean absent inventory entries, not unissued RFCs. Modern RFC status must be verified separately; no historical index parser or RFC 84 completeness claim. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/catalog84
go test -race ./cmd/catalog84
go vet ./cmd/catalog84
go build ./cmd/catalog84
```

Actual Go output:

```json
[2]
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc84-example/): saved Go output, not a live Go backend.
