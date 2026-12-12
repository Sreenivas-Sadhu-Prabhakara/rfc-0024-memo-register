# RFC 48: Possible protocol plateau

Postel and Crocker, April 1970, explored a provisional host protocol while implementers were still negotiating an NCP. They separated networking from higher-level login and considered output priorities and resource exhaustion.

RFC Editor status: UNKNOWN; source: Legacy. No updates or obsoleting relationships are recorded. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation.

Official [source](https://www.rfc-editor.org/rfc/rfc48.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc48.json), verified 2026-12-12.

## Applications and selected exercise

Bank API control-work queues; cloud worker scheduling; network output arbitration. Selected: Stable host/control/regular priority for a finite, all-ready-at-zero batch.

## Scope and tradeoffs

Priority is simple and predictable but can starve low-priority work under continuous arrivals; this finite model has no arrival clock, per-host fairness, or NCP wire format. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
printf '%s' '[{"id":"r1","class":"regular"},{"id":"c1","class":"control"},{"id":"h1","class":"host"},{"id":"c2","class":"control"}]' | go run ./cmd/scheduler48
go test -race ./cmd/scheduler48
go vet ./cmd/scheduler48
go build -buildvcs=false ./cmd/scheduler48
```

Actual local output:

```json
[{"id":"h1","class":"host"},{"id":"c1","class":"control"},{"id":"c2","class":"control"},{"id":"r1","class":"regular"}]
```

## Validation and hosting

Tests cover: FIFO within class, invalid classes, duplicate IDs, and oversized CLI input. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc48/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
