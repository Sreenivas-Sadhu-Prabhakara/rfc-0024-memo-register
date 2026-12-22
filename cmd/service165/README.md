# RFC 165: Proffered Official Initial Connection Protocol

Postel described a family of ICPs with an advertised odd server socket, two legal byte sizes and a unique size pair for each advertised socket. It incorporates separate user data sockets and a temporary four-eight-bit-byte bootstrap option. It obsoletes RFCs 123, 143 and 145. Its historical official-protocol process is not a modern standards status.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc165.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc165/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: RFC123, RFC143, RFC145
- obsoleted by: none listed

## Applications

1. Audit a networking lesson service table.
2. Test unique endpoint configuration in cloud agents.
3. Explore service identity versus format negotiation.

## Selected exercise and tradeoffs

Validate a service registry of odd 32-bit advertised sockets and nonzero byte sizes 1–255. Reject all duplicate sockets, including identical repeated entries, to simplify configuration review. The stricter duplicate policy is a lab choice. No bootstrap message exchange, allocations or NCP is implemented.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/service165
go test -race ./cmd/service165
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Socket":1,"SendSize":8,"ReceiveSize":8}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc165/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 165; next numerical RFC: 166. Canonical completion: research/series-progress.json.
