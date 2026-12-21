# RFC 156: Status of the Illinois site: Response to RFC 116

Illinois reported operational PDP-11/IMP hardware while operating-system and NCP checkout were delayed by trouble with the B6500. Hardware connectivity alone did not mean the network service was operational. The body says Updates None, while current RFC Editor metadata lists an update to RFC 116.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc156.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc156/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published April 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC116
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Check banking gateway launch readiness.
2. Separate cloud networking from application readiness.
3. Audit hardware/software integration milestones.

## Selected exercise and tradeoffs

A deployment gate distinguishing hardware connected, software checked and installation complete. Each missing condition is reported. These are conservative modern acceptance gates inspired by a status memo, not a protocol or proof of service reliability. No historical promised date is presented as an achieved milestone.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/deploygate156
go test -race ./cmd/deploygate156
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["software unchecked","installation incomplete"]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc156/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 156; next numerical RFC: 157. Completion is tracked in research/series-progress.json.
