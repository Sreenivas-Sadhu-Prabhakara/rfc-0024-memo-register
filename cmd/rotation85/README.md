# RFC 85: Network Working Group meeting

Crocker announced approximately quarterly meetings and rotating venues to broaden exposure and share hosting effort. The next event would include prepared reports.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc85.txt), [metadata](https://www.rfc-editor.org/rfc/rfc85.json), retrieved 16 December 2026. Status UNKNOWN, stream Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

## Applications and selected exercise

Bank architecture forums; cloud platform guilds; distributed team workshops. Selected: Choose the next host in a supplied unique cyclic roster.

## Scope and tradeoffs

Cyclic order is a modern teaching policy; no calendar, workload fairness metric, invitations or actual scheduling. Historical document, modern educational exercise; not historical standards compliance or a production recommendation. Fixed CLI samples can be changed in source.

## Run (repository root, Go 1.22+)

```sh
go run ./cmd/rotation85
go test -race ./cmd/rotation85
go vet ./cmd/rotation85
go build ./cmd/rotation85
```

Actual Go output:

```json
"site-b"
```

Meaningful positive/negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc85-example/): saved Go output, not a live Go backend.
