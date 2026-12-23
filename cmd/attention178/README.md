# RFC 178: Network graphic attention handling

Cotton surveyed graphic input devices and proposed separating device identity, data description and data. Buttons, analog encoders, tablets, light pens and logical events could be adapted to generalized attentions. The paper explicitly leaves bit-level protocol details open.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc178.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc178/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Normalize banking dashboard input events.
2. Adapt cloud console input devices.
3. Test distributed UI event schemas.

## Selected exercise and tradeoffs

A modern typed attention envelope validator for a small subset: button carries one code, position carries two or three bounded coordinates, and item carries one item ID. Reject unknown kinds and mismatched data lengths. Device IDs are labels, not credentials. This JSON-shaped model is invented for learning, not a historical Network Standard Attention encoding.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/attention178
go test -race ./cmd/attention178
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Device":"fictional-tablet","Kind":"position","Data":[100,200]}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc178/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 178; next numerical RFC: 179. Completion: research/series-progress.json.
