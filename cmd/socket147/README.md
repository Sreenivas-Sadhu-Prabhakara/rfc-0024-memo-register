# RFC 147: Definition of a socket

Winett defined host-associated sockets and proposed a 32-bit layout: eight home bits, sixteen user bits, seven plug bits and one polarity bit. Even values receive and odd values send. Stable identity and accounting motivated the proposal. This historical namespace is not today’s TCP/UDP port model.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc147.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc147/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: RFC129
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Study bit-field layouts.
2. Inspect historical connection accounting identifiers.
3. Practice bounded binary codecs for API adapters.

## Selected exercise and tradeoffs

Pack and unpack the proposed fields with explicit bounds and exhaustive plug/polarity round trips at boundary home/user values. Numeric identities provide no authentication, authorization or privacy. The Go API is a teaching codec, not an NCP endpoint.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/socket147
go test -race ./cmd/socket147
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
{"decoded":{"Home":10,"User":0,"Plug":0,"Polarity":1},"packed":167772161}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc147/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 147. Next numerical RFC: 148. Series completion is tracked in research/series-progress.json.
