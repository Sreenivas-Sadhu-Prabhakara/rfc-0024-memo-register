# RFC 81: Request for Reference Information

Bouknight requested data-communications and communications-theory references from technical liaisons. This administrative request illustrates the value of shared research catalogs.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc81.txt), [metadata](https://www.rfc-editor.org/rfc/rfc81.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank architecture bibliographies; cloud design reference audits; distributed systems reading lists. Selected: Flag duplicate titles and missing reference URLs in a fictional list.

## Scope and tradeoffs

URLs are not fetched or validated. Duplicate titles are warnings, not proof of duplicate works; missing titles fail. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/bibliography81
go test -race ./cmd/bibliography81
go vet ./cmd/bibliography81
go build ./cmd/bibliography81
```

Actual Go output:

```json
["missing URL: Network study"]
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc81-example/): saved Go output, not a live Go backend.
