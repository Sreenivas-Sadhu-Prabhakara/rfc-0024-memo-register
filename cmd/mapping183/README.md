# RFC 183: EBCDIC Codes and Their Mapping to ASCII

Winett compared several ASCII/EBCDIC correspondences and sought site feedback. Publishing and graphical choices differ from other mappings; a single universal EBCDIC table cannot be assumed. The text also proposes control assignments and includes figures unavailable in the text edition.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc183.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc183/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test explicit character mappings in banking adapters.
2. Teach code-page ambiguity.
3. Build bounded legacy-conversion fixtures.

## Selected exercise and tradeoffs

Encode/decode only the five explicit Publishing Correspondence graphics: caret, brackets and braces. Unknown characters or bytes fail with no partial output. This reversible subset does not reconstruct absent figures, cover all ASCII/EBCDIC, choose a modern code page or implement TELNET controls.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/mapping183
go test -race ./cmd/mapping183
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
"ad8b9bbd"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc183/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 183; next numerical RFC: 184. Completion: research/series-progress.json.
