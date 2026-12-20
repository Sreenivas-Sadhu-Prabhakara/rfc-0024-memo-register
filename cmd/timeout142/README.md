# RFC 142: Time-Out Mechanism in the Host-Host Protocol

Kline and Wong noted that receipt of an RFNM did not mean the remote NCP would finish a connection handshake. They proposed timeouts but explicitly left a delayed-close race unresolved after socket reuse. Timeout does not prove that an old response has disappeared.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc142.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc142/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test stale API responses after timeout.
2. Model worker lease reuse.
3. Demonstrate connection lifecycle races.

## Selected exercise and tradeoffs

A modern generation-tagged connection model demonstrating rejection of stale close events after reuse. Timeout marks a generation closed; opening increments it. Generation tags are an educational solution added by this lab, not a claim that RFC 142 solved its race or specified this field. No timers or NCP wire implementation.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/timeout142
go test -race ./cmd/timeout142
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
{"connection":{"Generation":2,"Open":true},"stale_close_accepted":false}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc142/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 142. Next numerical RFC: 143. Series completion is tracked in research/series-progress.json.
