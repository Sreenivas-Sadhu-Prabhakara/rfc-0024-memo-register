# RFC 143: Regarding proffered official ICP

The authors found an ICP race: the server could reuse a user receive socket before its old connection had closed. Their proposed ordering made the user await server closure and the server await the first new match before proceeding. The document is obsoleted by RFC 165.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc143.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc143/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: RFC123, RFC145
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC165

## Applications

1. Validate banking workflow prerequisites.
2. Check cloud migration event ordering.
3. Teach happens-before relationships.

## Selected exercise and tradeoffs

Abstract partial-order trace checker. Each named event occurs exactly once; declared prerequisites must precede it. The demonstration encodes a small causal skeleton inspired by the proposed fix, not all twenty historical actions or the full ICP.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/ordering143
go test -race ./cmd/ordering143
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
{"valid_order":true}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc143/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 143. Next numerical RFC: 144. Series completion is tracked in research/series-progress.json.
