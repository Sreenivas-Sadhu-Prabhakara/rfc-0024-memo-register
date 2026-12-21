# RFC 151: Comments on a proffered official ICP: RFCs 123, 127

Shoshani warned that an NCP prioritizing commands over data could deliver server INIT commands before the bootstrap socket value. The receiving side might need to retain them. He also argued that a third-level protocol should respect second-level byte-size and allocation rules.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc151.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc151/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC127
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test reordered banking workflow notifications.
2. Model control/data arrival in cloud agents.
3. Teach readiness independent of arrival order.

## Selected exercise and tradeoffs

A two-prerequisite rendezvous model accepting DATA and INIT in either order. Ready becomes true only after both occur; duplicate and unknown events fail without mutation. This reduces a multi-command historical exchange to one marker per prerequisite. It does not implement ICP, select a byte size or bypass allocation.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/reorder151
go test -race ./cmd/reorder151
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"ready":true,"state":{"Data":true,"Init":true}}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc151/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 151; next numerical RFC: 152. Completion is tracked in research/series-progress.json.
