# RFC 187: Network/440 Protocol Concept

McKay and Karp described Network/440’s separation of network-job control from message forwarding, with logical message identifiers, sequence numbers and first/last flags. Block identity supports interleaving and recovery. The design is historical and does not define a modern reliable transport.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc187.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc187/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test banking batch fragment assembly.
2. Explore cloud event chunk ordering.
3. Teach logical identity versus hop sequence.

## Selected exercise and tradeoffs

Reassemble one supplied logical message from up to 128 unordered blocks. Require matching message IDs, unique bounded sequence numbers, contiguous order and exactly placed first/last flags. Payload total is capped at 65536 bytes. Returns no partial output on gaps or conflicts. No retransmission, network control or exactly-once guarantee.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/reassembly187
go test -race ./cmd/reassembly187
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
"fictional-report"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc187/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 187; next numerical RFC: 188. Completion: research/series-progress.json.
