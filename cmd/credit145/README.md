# RFC 145: Initial Connection Protocol Control Commands

Postel illustrated the NCP control exchanges for ICP, including an allocation of one message and 32 bits for the bootstrap socket value. RFC 145 obsoletes 127 and is itself obsoleted by 165. Its printed header says Updates 123, whereas the current JSON updates list is empty; both observations are preserved here.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc145.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc145/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: none listed
- updated by: RFC143
- obsoletes: RFC127
- obsoleted by: RFC165

## Applications

1. Teach message versus byte limits.
2. Test cloud queue admission budgets.
3. Model a fixed bootstrap payload allowance.

## Selected exercise and tradeoffs

A bounded bootstrap credit budget: one message and 32 bits. Consume rejects negative, zero and oversized messages atomically. This isolates one flow-control concept; no complete ICP, routing, control byte encoding or historical interoperability is implemented.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/credit145
go test -race ./cmd/credit145
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
{"Messages":0,"Bits":0}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc145/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 145. Next numerical RFC: 146. Series completion is tracked in research/series-progress.json.
