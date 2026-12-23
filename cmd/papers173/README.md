# RFC 173: Network Data Management Committee Meeting Announcement

Karp and McKay announced a data management committee meeting to compare approaches, integrate existing services and coordinate experiments. Organizations were asked to contribute working papers and presentations. This is an administrative notice, not a data-management protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc173.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc173/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Prepare a banking data architecture review.
2. Check cloud federation experiment coverage.
3. Organize open-source integration proposals.

## Selected exercise and tradeoffs

Check topic coverage across fictional working papers. Required topics must be unique and nonempty, papers need unique IDs and at least one nonempty topic, and duplicate topics within a paper are rejected. Return uncovered required topics in requirement order. No paper quality scoring, invitations or historical deadline claims.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/papers173
go test -race ./cmd/papers173
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["experiments"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc173/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 173; next numerical RFC: 174. Completion: research/series-progress.json.
