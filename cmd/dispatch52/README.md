# RFC 52: Updated Distribution List

Postel and Crocker revised the June 1970 document on July 1: authors should distribute one copy to each of 18 listed recipients. Keeping one authoritative distribution list addressed the practical coordination cost of early network development.

RFC Editor status: UNKNOWN; source: Legacy. Updated by RFC 69. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation. All other update/obsoleting relationship lists are empty.

Official [source](https://www.rfc-editor.org/rfc/rfc52.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc52.json), verified 2026-12-12.

## Applications and selected exercise

Bank change-notice reconciliation; cloud release distribution audit; incident bulletin delivery audit. Selected: Reconcile a fictional recipient roster with recorded deliveries.

## Scope and tradeoffs

An offline audit can find missing, duplicate and unexpected records but cannot prove receipt or send notifications. Uses fictional team names rather than historical contact details. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/dispatch52
go test -race ./cmd/dispatch52
go vet ./cmd/dispatch52
go build -buildvcs=false ./cmd/dispatch52
```

Actual local output:

```json
["api: expected 1, got 2","cloud: expected 1, got 0","extra: unexpected"]
```

## Validation and hosting

Tests cover: Missing, duplicate, unexpected and exact delivery sets; duplicate roster rejection. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc52/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
