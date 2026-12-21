# RFC 158: Telnet Protocol: A Proposed Document

The TELNET committee revised its proposal after the May NWG meeting, retaining an ASCII Network Virtual Terminal while changing control meanings and specifying minimal implementations. Its control assignments differ from later TELNET. Canonical data representations remain useful, but these historical controls are not production remote-access recommendations.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc158.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc158/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC139
- updated by: RFC318
- obsoletes: none listed
- obsoleted by: RFC495

## Applications

1. Compare historical protocol revisions.
2. Build packet-inspection teaching fixtures.
3. Test data/control separation in cloud adapters.

## Selected exercise and tradeoffs

A historical byte classifier: 0–127 are ASCII data; 0x80–0x85 and 0xA0–0xA4 receive the names listed in this proposal; other high-bit bytes are unassigned here. This is a static inspector, not negotiation, echo handling, password protection or modern TELNET compliance. It does not execute received controls.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/control158
go test -race ./cmd/control158
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["ASCII data","no-op","hide input","unassigned in RFC 158"]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc158/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 158; next numerical RFC: 159. Completion is tracked in research/series-progress.json.
