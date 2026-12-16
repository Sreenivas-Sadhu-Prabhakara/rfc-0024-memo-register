# RFC 86: Proposal for a Network Standard Format for a Data Stream to Control Graphics Display

Crocker proposed an illustrative graphics stream, a retained display-list store, stream/list interpreters and a normalized screen. Lists can recursively call other lists; erase and replace modify display state.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc86.txt), [metadata](https://www.rfc-editor.org/rfc/rfc86.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: RFC125; obsoletes: none; obsoleted_by: none. Errata review is recorded in the batch ledger.

## Applications and selected exercise

Bank dashboard dependency teaching; cloud scene graphs; distributed graphics validation. Selected: Validate reachability of supplied list calls with cycle, missing-target and recursion-depth checks.

## Scope and tradeoffs

Only call-graph safety is modeled. No graphics rendering, coordinate arithmetic, binary NGDS, erase/replace codec or full compliance. Rejecting cycles and limiting depth to 64 are modern safeguards. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/displaylist86
go test -race ./cmd/displaylist86
go vet ./cmd/displaylist86
go build ./cmd/displaylist86
```

Actual Go output:

```json
true
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc86-example/): saved Go output, not a live Go backend.
