# RFC 128: Bytes

Postel explored incompatible sender/receiver byte sizes: reject mismatch, preserve a bit stream, or transform byte values. UCLA was considering bit preservation while leaving other transformations open.

## Official status and relationships

[Official text](https://www.rfc-editor.org/rfc/rfc128.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc128.json), retrieved 17 December 2026. Current status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

## Three applications and selected exercise

Bank bit-field interchange; cloud binary adapters; distributed byte-size experiments. Selected: Regroup a validated bit string into fixed-width groups while returning any residual bits explicitly.

## Scope and tradeoffs

No padding or truncation is implicit. Width 1–64 and 4096 input bits are modern bounds; no NCP or numeric byte-value conversion is implemented. Educational model, not historical standards compliance or a production protocol recommendation. The CLI runs a fixed example; edit its input values in source to explore alternatives.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/rechunk128
go test -race ./cmd/rechunk128
go vet ./cmd/rechunk128
go build ./cmd/rechunk128
```

Actual executed output:

```json
{"Groups":["000","001","010","011"],"Tail":""}
```

Positive and negative tests are in main_test.go. Executed validation and publication checks are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc128/) shows saved Go output; no live Go backend is claimed.
