# RFC 80: Protocols and Data Formats

Harslem and Heafner corrected initial connection sequencing and proposed adaptable protocol/data-format tools. A close after receiving a socket announcement has different meaning from an earlier refusal.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc80.txt), [metadata](https://www.rfc-editor.org/rfc/rfc80.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: RFC66; updated_by: RFC93; obsoletes: none; obsoleted_by: RFC123. No errata URL is listed.

## Applications and selected exercise

Bank workflow context teaching; cloud bootstrap state; distributed protocol adapters. Selected: Interpret symbolic socket-announcement and close ordering in a tiny bootstrap state.

## Scope and tradeoffs

RFC 80 is obsolete. No initial connection protocol, full Form Machine, socket encoding or actual service connection is implemented. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/context80
go test -race ./cmd/context80
go vet ./cmd/context80
go build ./cmd/context80
```

Actual Go output:

```json
"bootstrap-accepted"
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc80-example/): saved Go output, not a live Go backend.
