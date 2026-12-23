# RFC 172: The File Transfer Protocol

The FTP proposal separated file operations from DTP and defined ordered request/termination sequences. Rename-from must be followed by rename-to and an acknowledgement. This historical FTP is not the later production protocol. Its printed opcode table contains inconsistent hex/octal entries, so this lab uses symbolic operations.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc172.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc172/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC114
- updated by: RFC238
- obsoletes: none listed
- obsoleted by: RFC265

## Applications

1. Teach atomic file-operation planning.
2. Test a cloud artifact rename workflow.
3. Model a banking document staging operation.

## Selected exercise and tradeoffs

An in-memory two-step rename model. Begin validates a source and stores a pending name; Finish rejects missing, identical or occupied destinations and changes the map atomically on success. Failed destinations leave the pending operation retryable, an explicit modern policy. No disk access, usernames, passwords, transport or full FTP semantics.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/rename172
go test -race ./cmd/rename172
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Files":{"review":"fictional"},"Pending":""}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc172/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 172; next numerical RFC: 173. Completion: research/series-progress.json.
