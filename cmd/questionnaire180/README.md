# RFC 180: File system questionnaire

The file-system questionnaire sought host naming, access-control, directory, function and I/O conventions because FTP did not standardize all local filesystem behavior. Documenting those differences was necessary for interoperability. This is a survey, not a filesystem protocol.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc180.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc180/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Audit banking file-transfer onboarding documentation.
2. Compare cloud storage adapter contracts.
3. Prepare legacy integration inventories.

## Selected exercise and tradeoffs

Audit a fictional documentation response for five nonblank sections. A host explicitly declining network file access instead needs a reason. Fields describe policies and interfaces, never actual passwords or credentials. The selected five sections summarize the questionnaire; this does not certify security or implement a remote filesystem.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/questionnaire180
go test -race ./cmd/questionnaire180
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["access controls","directories","functions","I/O modes"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc180/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 180; next numerical RFC: 181. Completion: research/series-progress.json.
