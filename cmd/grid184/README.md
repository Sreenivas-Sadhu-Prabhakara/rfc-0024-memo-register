# RFC 184: Proposed graphic display modes

Kelley outlined desired display modes including vectors, character streams, viewports, transformations and grey-level grids. GRIDAREA begins with grid dimensions and intensity range, then updates cells. These are proposals for heterogeneous graphics support, not a current rendering standard.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc184.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc184/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Model cloud dashboard heatmaps.
2. Teach graphics capability adapters.
3. Test fictional banking operations grids.

## Selected exercise and tradeoffs

A bounded grey-level grid: dimensions 1–64, levels 2–256 and zero-based cell coordinates. Set validates coordinates/intensity before mutation; initialized cells are zero. These bounds and indexing are modern lab policies. No hardware output, wire encoding, interpolation or other display modes.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/grid184
go test -race ./cmd/grid184
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Width":3,"Height":2,"Levels":4,"Cells":[0,0,0,0,0,3]}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc184/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 184; next numerical RFC: 185. Completion: research/series-progress.json.
