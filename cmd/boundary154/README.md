# RFC 154: Exposition Style

Crocker explained that adjoining function definitions may overlap at a boundary without ambiguity if both give the same value there. The note updates RFC 107 and obsoletes RFC 132. It is an exposition clarification, not a new flow-control wire format.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc154.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc154/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC107
- updated by: none listed
- obsoletes: RFC132
- obsoleted by: none listed

## Applications

1. Check boundary rules in banking fee examples.
2. Validate saturation models for cloud quotas.
3. Teach overlap versus ambiguity.

## Selected exercise and tradeoffs

Check exact integer-valued affine pieces at a shared boundary. Inputs are limited to ±1000000 so int64 multiplication stays bounded. Reject a discontinuity; evaluate using the left piece at equality after validating agreement. This avoids floating-point tolerance questions but handles only affine pieces, not arbitrary functions or NCP allocation.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/boundary154
go test -race ./cmd/boundary154
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
10
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc154/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 154; next numerical RFC: 155. Completion is tracked in research/series-progress.json.
