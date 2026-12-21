# RFC 152: SRI Artificial Intelligence status report

Wilber described SRI AI’s planned TENEX conversion, hardware interface procurement and intended network services, with an explicitly optimistic connection estimate. It is a historical readiness report, not an AI algorithm or availability promise. Dependencies and evidence matter more than optimistic dates.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc152.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc152/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Audit a banking AI sandbox launch.
2. Check cloud platform prerequisites.
3. Separate forecast dates from deployment evidence.

## Selected exercise and tradeoffs

A readiness evidence audit with four explicit prerequisites: operating-system migration, hardware interface, NCP integration and testing. Returns every unmet prerequisite. These modern gate names summarize the planning lesson; they are not mandates in RFC 152. No dates are inferred from completion flags.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/readiness152
go test -race ./cmd/readiness152
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["hardware interface","NCP integration","testing"]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc152/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 152; next numerical RFC: 153. Completion is tracked in research/series-progress.json.
