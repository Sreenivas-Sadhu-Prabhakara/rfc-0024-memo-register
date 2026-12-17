# RFC 124: Typographical error in RFC 107

Melvin corrected RTS to STR on page 7 of RFC 107. The correction itself misidentified its target as RFC 106 in one header, demonstrating the need for provenance and guarded corrections.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc124.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc124.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: RFC107; updated_by: none; obsoletes: none; obsoleted_by: none. Verified technical erratum 5787 corrects the Updates header from 106 to 107 (verified 12 January 2024). The original discrepancy is retained in this explanation.

## Three applications and selected exercise

Bank specification patches; cloud configuration migrations; distributed documentation audits. Selected: Apply one exact textual replacement only when the old text occurs once.

## Scope and tradeoffs

Administrative correction tool, not a protocol. Uses a constructed excerpt, not a reconstructed full RFC 107 patch; a human selects target context. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/correction124
go test -race ./cmd/correction124
go vet ./cmd/correction124
go build ./cmd/correction124
```

Actual executed output:

```json
"command: STR (1.)"
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc124/) shows saved Go output; no live Go backend is claimed.
