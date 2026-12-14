# RFC 67: Proposed Change to Host/IMP Spec to Eliminate Marking

Crowther proposed separating leader and text into consecutive messages so text starts on a word boundary, and coordinating host changes with an IMP release and one week notice. The source does not print a date; metadata lists January 1970.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed in metadata.

[Official text](https://www.rfc-editor.org/rfc/rfc67.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc67.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank API migration readiness; cloud protocol rollout review; distributed release coordination. Selected: Check seven elapsed logical days of notice and readiness of every listed participant.

## Tradeoffs and boundaries

A modern release-policy tool inspired by the coordination note, not a protocol. All-host readiness and nonempty roster are teaching choices. Integer days, no calendar or automated deployment. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/release67
go test -race ./cmd/release67
go vet ./cmd/release67
go build ./cmd/release67
```

Actual output:

```json
true
```

Tests cover notice boundary, missing/unready hosts and invalid date ordering. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc67/) displays saved Go output; no live backend is claimed.
