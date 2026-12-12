# RFC 55: A Prototypical Implementation of the NCP

The June 1970 authors abandoned an unreadable Algol-like implementation in favor of prose, tables and state diagrams. They explicitly made this an example rather than a required design. On the sender side, CLOSE waits for queued data and outstanding RFNM before CLS can be issued.

RFC Editor status: UNKNOWN; source: Legacy. No updates or obsoleting relationships are recorded. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation.

Official [source](https://www.rfc-editor.org/rfc/rfc55.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc55.json), verified 2026-12-12.

## Applications and selected exercise

Bank stream graceful shutdown; cloud worker draining; connection lifecycle observability. Selected: Evaluate the sender close gate: DATA-WAIT versus CLS-WAIT.

## Scope and tradeoffs

The gate is a useful invariant, not the ten-state NCP machine. It does not transmit CLS, await its acknowledgment, model receiver closure, or implement RFNM. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/drain55
go test -race ./cmd/drain55
go vet ./cmd/drain55
go build -buildvcs=false ./cmd/drain55
```

Actual local output:

```json
"DATA-WAIT"
```

## Validation and hosting

Tests cover: All combinations of queued data and outstanding acknowledgment, plus invalid negative queue size. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc55/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
