# RFC 191: Graphics implementation and conceptualization at Augmentation Research Center

Irby described ARC’s conceptual text display: named areas and strings could be manipulated independently, hidden without destruction, and restored. Multiple file views supported cross-file editing. These implemented concepts anticipate retained UI state and view models.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc191.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc191/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Model dashboard view state.
2. Test cloud console hide/restore behavior.
3. Separate banking UI content from visibility.

## Selected exercise and tradeoffs

A small named-string display store with hide/restore independent of text content. Add requires a unique nonempty ID; visibility changes and text replacement require an existing ID. Empty strings remain valid objects. No graphics device, NLS editor, coordinates or networking is implemented.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/display191
go test -race ./cmd/display191
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"account-summary":{"Text":"fictional balance","Hidden":false}}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc191/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 191; next numerical RFC: 192. Completion: research/series-progress.json.
