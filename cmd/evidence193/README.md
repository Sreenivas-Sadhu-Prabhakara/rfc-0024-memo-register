# RFC 193: NETWORK CHECKOUT

Harslem and Heafner published a site checkout matrix and distinguished tested behavior from partial implementations and unverified reports. Notes include newline differences and known defects. An expectation of a future fix is not evidence that a test passed. RFC 198 updates this report.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc193.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc193/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: RFC198
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Track banking API interoperability evidence.
2. Review cloud readiness assertions.
3. Separate vendor claims from tested results.

## Selected exercise and tradeoffs

Audit required checks using explicit statuses verified, partial and unverified. Missing evidence counts as unverified; unknown keys or statuses fail. Return every nonverified check in requirement order. This is an offline evidence tool, not actual NCP/TELNET testing or a site certification claim.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/evidence193
go test -race ./cmd/evidence193
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Check":"load behavior","Status":"partial"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc193/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 193; next numerical RFC: 194. Completion: research/series-progress.json.
