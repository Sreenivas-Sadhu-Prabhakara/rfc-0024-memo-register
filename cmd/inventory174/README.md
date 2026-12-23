# RFC 174: UCLA - Computer Science Graphics Overview

Postel and Cerf described UCLA graphics hardware, existing support software, experimental applications and future intentions. The Imlacs and DEC 340 had different software and operating-system contexts. Existing capability must be distinguished from a planned integration.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc174.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc174/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Audit graphics support in a cloud console.
2. Separate planned from shipped banking dashboard features.
3. Review device adapter capabilities.

## Selected exercise and tradeoffs

A compatibility audit over fictional graphics endpoints: match a required feature only if the endpoint marks it implemented. Planned features do not count. Reject duplicate endpoint IDs and contradictory implemented/planned feature declarations. This creates a useful inventory tool, not a recreation of MOSAIC, FISHEYE or the hardware.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/inventory174
go test -race ./cmd/inventory174
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["console-a"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc174/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 174; next numerical RFC: 175. Completion: research/series-progress.json.
