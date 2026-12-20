# RFC 148: Comments on RFC 123

Bhushan pointed out that a mandatory 32-bit bootstrap transfer strained 36-bit PDP-10 systems and suggested allowing a longer transfer with null filler. This illustrates architecture-dependent alignment and the need to distinguish payload from padding; it was a proposal, not a final transport standard.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc148.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc148/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: RFC123
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test fixed-field banking import padding.
2. Explore cloud binary adapter alignment.
3. Demonstrate 32-bit versus 36-bit word interoperability.

## Selected exercise and tradeoffs

A strict 32-bit payload plus zero-filler codec for total lengths 32–128 bits. Nonzero padding and malformed bit strings are rejected. The upper bound and strict rejection are lab choices; no endian conversion, NCP byte-size negotiation or wire compliance is claimed.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/padding148
go test -race ./cmd/padding148
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
"000010100000000000000000000000010000000000000000000000000000000000000000"
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc148/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 148. Next numerical RFC: 149. Series completion is tracked in research/series-progress.json.
