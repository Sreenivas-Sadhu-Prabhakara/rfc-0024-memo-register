# RFC 196: Mail Box Protocol

Watson proposed mailbox delivery of sequential files without requiring senders to know every host filesystem convention. Mailbox zero used a 72-column, 66-line virtual printer, CR-LF and form feed, with an address section ending in form feed. RFC 221 obsoletes this proposal; it is not SMTP.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc196.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc196/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC221

## Applications

1. Check fictional banking batch print layouts.
2. Test cloud document-export formatting.
3. Teach transport-independent virtual-device contracts.

## Selected exercise and tradeoffs

Lint one bounded ASCII mailbox-zero print document: require a nonblank address section and form feed, CR-LF newlines, at most 72 printable characters per line and 66 occupied/completed lines per page. Form feed resets the page. Reject other control bytes. This is a strict formatting subset; no delivery, mailbox storage, DTP or printer-control negotiation.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/printer196
go test -race ./cmd/printer196
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"valid_print_layout":true}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc196/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 196; next numerical RFC: 197. Completion: research/series-progress.json.
