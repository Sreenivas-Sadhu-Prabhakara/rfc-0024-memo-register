# RFC 146: Views on issues relevant to data sharing on computer networks

Karp, McKay and Wood described stages from direct host services through intermediaries to location-transparent data access. They called for coordinated experiments, logical restructuring without physical changes, consistency checks and privacy controls. This position paper is not an implementation standard.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc146.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc146/)

Verified 20 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical printed category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Project permitted fields in a fictional banking response.
2. Build cloud inventory views.
3. Test schema adapters without source mutation.

## Selected exercise and tradeoffs

A logical field projection over an in-memory record. Requested fields must be unique, present and explicitly allowed. It validates all fields before returning a new map, leaving the physical record unchanged. This is a tiny allowlist exercise, not an authorization service or a claim of secure federation.

This is an educational offline model, not historical standards compliance or a production recommendation. It uses fictional data, the Go standard library and explicit function arguments. The CLI runs a reproducible demo; edit demo() or call the functions from tests to explore alternatives. There is no HTTP backend or external side effect.

## Run instructions

From the repository root, Go 1.22 or newer:

```sh
go run ./cmd/projection146
go test -race ./cmd/projection146
go test -race ./...
go vet ./...
go build ./...
```

main_test.go contains positive and negative cases, including ordering, bounds or failure atomicity appropriate to this exercise. The CLI emits JSON, reports errors on stderr and exits nonzero on errors. These checks verify the scoped model, not historical network interoperability.

## Actual saved Go output

```json
{"account":"fictional"}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc146/). Hosting displays saved output, not a live Go backend. Repository license: MIT.

Covered RFC: 146. Next numerical RFC: 147. Series completion is tracked in research/series-progress.json.
