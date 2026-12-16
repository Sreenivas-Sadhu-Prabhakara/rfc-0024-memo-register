# RFC 78: NCP Status Report: UCSB/Rand

UCSB/RAND reported successful NCP checkout but found conversion and presentation problems in adjacent console software. This shows that protocol interoperability alone does not establish application usability.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc78.txt), [metadata](https://www.rfc-editor.org/rfc/rfc78.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank API acceptance reviews; cloud integration checklists; distributed interoperability evidence. Selected: Report missing protocol, conversion and presentation evidence independently.

## Scope and tradeoffs

Supplied booleans are assertions, not actual network tests or proof of compliance. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/evidence78
go test -race ./cmd/evidence78
go vet ./cmd/evidence78
go build ./cmd/evidence78
```

Actual Go output:

```json
["conversion","presentation"]
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc78-example/): saved Go output, not a live Go backend.
