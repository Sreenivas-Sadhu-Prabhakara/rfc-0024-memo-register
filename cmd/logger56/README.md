# RFC 56: Third Level Protocol

The June 1970 logger proposal separated a short bootstrap exchange from ongoing terminal communication. A well-known socket initiates contact, paired simplex links provide duplex communication, and handlers take over. It also discussed ASCII, out-of-band interruption, batching and local echo.

RFC Editor status: UNKNOWN; source: Legacy. No updates or obsoleting relationships are recorded. No RFC in this batch is recorded as obsoleted; UNKNOWN is not a standards-track or current deployment recommendation.

Official [source](https://www.rfc-editor.org/rfc/rfc56.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc56.json), verified 2026-12-12.

## Applications and selected exercise

Bank sandbox session bootstrap visualization; cloud control/data-plane handoff; distributed duplex handshake teaching. Selected: Generate a symbolic bootstrap/callback/forward-link lifecycle for even receive sockets.

## Scope and tradeoffs

This deterministic trace has no network, shell, credentials, authentication or terminal handler. It is unsuitable as a remote-login system. Pair allocation and failure recovery remain outside scope. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/logger56
go test -race ./cmd/logger56
go vet ./cmd/logger56
go build -buildvcs=false ./cmd/logger56
```

Actual local output:

```json
["bootstrap 3 -\u003e remote:0","accept then close bootstrap","callback 5 -\u003e local:2","forward 3 -\u003e remote:4","activate handlers","close both data links"]
```

## Validation and hosting

Tests cover: Expected callback and forward endpoints; odd and zero socket rejection on both sides. Local race tests, vet and build passed with Go 1.23.12 on 2026-12-12.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc56/) is a static report containing actual Go output. It is not a live Go backend or interactive execution service.
