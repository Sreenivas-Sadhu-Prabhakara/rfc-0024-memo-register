# RFC 170: RFC List by Number

The NIC listed RFCs by number with authors, dates and document identifiers, preserving missing numbers explicitly. RFC 200 later obsoleted this historical catalog. Numeric order and publication-date order are distinct, and historical catalog entries are not current status records.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc170.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc170/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published June 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC200

## Applications

1. Index banking API design documents.
2. Organize a cloud standards catalog.
3. Publish an ordered study register.

## Selected exercise and tradeoffs

Build a sorted numeric index from supplied issued-document entries. Reject nonpositive or duplicate numbers and blank titles; leave the caller’s input unchanged. It does not scrape old typography or infer missing publication status. Explicit gaps remain the responsibility of a separate provenance record.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/index170
go test -race ./cmd/index170
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Number":170,"Title":"RFC list"},{"Number":171,"Title":"DTP"},{"Number":172,"Title":"FTP"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc170/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 170; next numerical RFC: 171. Completion: research/series-progress.json.
