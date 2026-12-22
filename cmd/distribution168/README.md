# RFC 168: ARPA Network mailing lists

North separated initial distribution list A from NIC distribution to participants (B) and station agents (C). This administrative memo replaces RFC 155 and is replaced by RFC 211 in current metadata. Its postal contacts and delivery instructions are historical.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc168.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc168/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: RFC155
- obsoleted by: RFC211

## Applications

1. Plan banking platform change notices.
2. Audit cloud service document circulation.
3. Teach deduplication across open-source distribution roles.

## Selected exercise and tradeoffs

Plan fictional distribution recipients: a site-originated dispatch selects A; a NIC dispatch selects A, B and C. Deduplicate IDs across lists, sort the plan, and reject unknown groups or empty IDs. Sending all three groups together is a simplified planning policy, not the RFC’s detailed mailing cadence. No messages are sent.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/distribution168
go test -race ./cmd/distribution168
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
["fictional-agent","fictional-site"]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc168/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 168; next numerical RFC: 169. Canonical completion: research/series-progress.json.
