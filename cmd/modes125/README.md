# RFC 125: Response to RFC 86: Proposal for Network Standard Format for a Graphics Data Stream

McConnell supported device-independent graphics but proposed persistent mode primitives separate from drawing commands, optional device support, richer text and interaction semantics.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc125.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc125.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: RFC86; updated_by: RFC177; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank dashboard capability handling; cloud render adapters; distributed graphics streams. Selected: Apply persistent color/dash settings when supported; unsupported settings leave state unchanged.

## Scope and tradeoffs

A symbolic subset with invented command names, no graphics renderer or wire protocol. No claim to implement the other list, text and picking proposals. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/modes125
go test -race ./cmd/modes125
go vet ./cmd/modes125
go build ./cmd/modes125
```

Actual executed output:

```json
{"Color":"white","Dashed":false}
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc125/) shows saved Go output; no live Go backend is claimed.
