# RFC 87: Topic for Discussion at the Next Network Working Group Meeting

Vezza proposed a two-day network-graphics workshop with working papers, prepared presentations and about three hours at the end for discussion, critique and future work.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc87.txt), [metadata](https://www.rfc-editor.org/rfc/rfc87.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank architecture workshop plans; cloud design reviews; distributed graphics seminars. Selected: Check talk durations against a total minute budget while reserving discussion time.

## Scope and tradeoffs

Assumes two eight-hour days in the sample; the RFC does not define daily hours. No calendar placement, breaks or attendance management; overbooking fails. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/workshop87
go test -race ./cmd/workshop87
go vet ./cmd/workshop87
go build ./cmd/workshop87
```

Actual Go output:

```json
540
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc87-example/): saved Go output, not a live Go backend.
