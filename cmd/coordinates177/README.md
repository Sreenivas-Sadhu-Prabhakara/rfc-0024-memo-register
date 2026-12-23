# RFC 177: Device independent graphical display description

McConnell proposed a device-independent graphics description with lists, image areas, display modes and normalized coordinates. Coordinates are unsigned sixteen-bit fractions with a denominator of 65536, ranging below one. Device resolution can vary independently of the description. It updates 125 and is updated by 181.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc177.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc177/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC125
- updated by: RFC181
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Normalize cloud dashboard coordinates.
2. Test device-independent rendering adapters.
3. Create precise graphics teaching fixtures.

## Selected exercise and tradeoffs

Map one normalized coordinate to a pixel index using exact integer arithmetic: floor(fraction × pixel count / 65536), with pixel counts 1–65536. This is an explicitly chosen rasterization policy, not a complete renderer, image-area implementation or NGDS wire codec. It avoids treating 65535 as exactly one.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/coordinates177
go test -race ./cmd/coordinates177
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"half_screen_pixel":960}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc177/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 177; next numerical RFC: 178. Completion: research/series-progress.json.
