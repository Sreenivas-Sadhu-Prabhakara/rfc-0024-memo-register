# RFC 181: Modifications to RFC 177

McConnell revised RFC 177 to separate bounded areas from nested image spaces, change list lengths to bytes and add character/vector mode stacks. Saving and restoring modes prevents recursive list execution from leaking display settings into callers. The header is dated June 27 while current metadata gives July 1971.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc181.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc181/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC177
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Teach scoped graphics state.
2. Test cloud dashboard rendering adapters.
3. Explore save/restore state in nested interpreters.

## Selected exercise and tradeoffs

A bounded vector-mode stack with brightness 0–15 and texture 0–3. Push saves a value; pop restores it, rejecting underflow and depth beyond 32. Invalid mode changes do not mutate state. This isolates state restoration, not area clipping, coordinate transformation, character modes or full NGDS interpretation.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/modestack181
go test -race ./cmd/modestack181
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Current":{"Brightness":10,"Texture":1},"Saved":[]}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc181/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 181; next numerical RFC: 182. Completion: research/series-progress.json.
