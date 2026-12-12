# RFC 50: Comments on the Meyer Proposal

Harslem and Heafner responded in April 1970 to implementation proposals, advocating a simple initial base while discussing user and instance identity, interrupts, and flow-control choices.

RFC Editor status: UNKNOWN; source: Legacy. No updates or obsoleting relationships are recorded. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation.

Official [source](https://www.rfc-editor.org/rfc/rfc50.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc50.json), verified 2026-12-12.

## Applications and selected exercise

Bank session scope review; cloud worker identity; distributed task ownership. Selected: Compare user-wide versus instance-specific identity.

## Scope and tradeoffs

User scope permits cooperating instances to share identity; instance scope isolates them but requires lifecycle management. This comparison does not authenticate either identity. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/identity50
go test -race ./cmd/identity50
go vet ./cmd/identity50
go build -buildvcs=false ./cmd/identity50
```

Actual local output:

```json
{"same_instance":false,"same_user":true}
```

## Validation and hosting

Tests cover: Both identity scopes, cross-user mismatch, missing instance, and invalid scope. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc50/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
