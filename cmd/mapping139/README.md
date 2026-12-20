# RFC 139: Discussion of Telnet Protocol

O’Sullivan explained the proposed TELNET intermediate terminal representation, local mapping responsibilities, echo negotiation and synchronization. A shared representation reduces the need for every host to understand every other terminal. This predates modern TELNET; its control assignments are historical.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc139.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc139/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: RFC137
- updated by: RFC158
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Audit banking legacy terminal adapters.
2. Check cloud console character coverage.
3. Compare canonical and pairwise integration mappings.

## Selected exercise and tradeoffs

A complete 128-entry ASCII mapping audit. Every ASCII code must have a nonempty local representation. Duplicate representations are rejected to make this educational mapping reversible. That stricter injectivity rule is a lab policy, not a universal RFC requirement. No terminal I/O or TELNET negotiation.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/mapping139
go test -race ./cmd/mapping139
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc139/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 139. Next numerical RFC: 140. Series completion is tracked in research/series-progress.json.
