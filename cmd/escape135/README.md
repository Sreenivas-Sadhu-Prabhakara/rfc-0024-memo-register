# RFC 135: Response to NWG/RFC 110

## Purpose, history and relevance

Hathaway proposed IBM 2741 conventions that also worked on the correspondence keyboard, which lacked several characters. He weighed one-key editing convenience against escaping literal input and proposed cent-sign sequences for missing graphics and controls. This is an early example of capability-aware interface adaptation.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc135.txt) · [Current record](https://www.rfc-editor.org/info/rfc135/) · [Metadata](https://www.rfc-editor.org/rfc/rfc135.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: RFC110
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Study restricted-console escaping.
2. Test a cloud serial console input adapter.
3. Design explicit escaping for a legacy banking terminal importer.

## Selected Go exercise and tradeoffs

Only the ten explicit graphic/literal escape mappings in the final table are decoded, using Unicode cent sign as a modern stand-in for the historical keyboard key. Plain printable ASCII passes through; raw backspace and other controls are rejected. Unknown or dangling escapes fail atomically. Editing, ASCII control abbreviations, line continuation, character encoding and TELNET are out of scope. Partial support is explicit rather than silently interpreting unsupported commands.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/escape135
go test -race ./cmd/escape135
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
"account[42]{ready}"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc135/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 135; next numerical document: 136. Batch completion is tracked separately in research/series-progress.json.
