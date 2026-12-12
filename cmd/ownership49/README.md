# RFC 49: Conversations with S. Crocker (UCLA)

Meyer recorded April 1970 design discussions: interrupt handling must work when normal input is blocked, local NCP internals should remain opaque, and user versus process identity affects access to connections.

RFC Editor status: UNKNOWN; source: Legacy. No updates or obsoleting relationships are recorded. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation.

Official [source](https://www.rfc-editor.org/rfc/rfc49.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc49.json), verified 2026-12-12.

## Applications and selected exercise

Bank tenant ownership exercises; cloud resource policy review; process-to-connection ownership experiments. Selected: Compare supplied actor and owner labels for four operations.

## Scope and tradeoffs

Labels are caller supplied and unauthenticated. Equality illustrates a policy only; it provides no authentication, authorization service, or historical NCP implementation. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
printf '%s' '{"actor":"bob","owner":"alice","operation":"send"}' | go run ./cmd/ownership49
go test -race ./cmd/ownership49
go vet ./cmd/ownership49
go build -buildvcs=false ./cmd/ownership49
```

Actual local output:

```json
{"actor":"bob","owner":"alice","operation":"send","allowed":false,"reason":"owner mismatch"}
```

## Validation and hosting

Tests cover: Matching and mismatching owners across connect, accept, send and receive; missing identities and unsupported operations. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc49/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
