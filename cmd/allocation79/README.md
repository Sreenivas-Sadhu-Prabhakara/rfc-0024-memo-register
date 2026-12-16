# RFC 79: Logger Protocol error

Meyer identified that the logger proposal sent allocation before the underlying connection was open, conflicting with the agreed NCP restriction. Layered assumptions must agree.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc79.txt), [metadata](https://www.rfc-editor.org/rfc/rfc79.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank session preconditions; cloud stream initialization; distributed credit gating. Selected: Reject allocation unless the supplied connection state is open and credit is nonnegative.

## Scope and tradeoffs

No NCP wire commands, connection establishment or cumulative credit accounting. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/allocation79
go test -race ./cmd/allocation79
go vet ./cmd/allocation79
go build ./cmd/allocation79
```

Actual Go output:

```json
true
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc79-example/): saved Go output, not a live Go backend.
