# RFC 44 block-versus-close lab

RFC 44, **Comments on NWG/RFC 33 and 36**, is dated 10 April 1970 and authored by A. Shoshani, R. Long and A. Landsberg. It critiques the early Host-to-Host protocol rather than defining a modern deployable protocol.

Official text and metadata read on 2026-12-05:
- https://www.rfc-editor.org/rfc/rfc44.txt
- https://www.rfc-editor.org/info/rfc44/
- https://www.rfc-editor.org/rfc/rfc44.json

RFC Editor JSON reports **UNKNOWN** status/category, Legacy source, updates **RFC 36**, and no updated-by, obsoletes or obsoleted-by relationships. Although the title also names RFC 33, the metadata update relationship lists RFC 36 only. The JSON was fetched directly because the web-reader could not open the info/JSON pages.

The historical proposals distinguish local socket switching from remote-host reconnection, recommend distinct BLOCK and CLOSE commands, and discuss connection-table storage savings conditional on links not being multiplexed. Other open questions include host/IMP padding, local character echo, and a common text representation with a binary no-translation option. These reflect constrained early hosts and the costs of asynchronous networking; they are not production recommendations.

Three applications inspired by the separation of temporary and terminal actions:
1. Banking API connection-pool pause versus permanent connection disposal.
2. Cloud worker pause versus task cancellation.
3. Distributed stream admission control versus stream termination.

Selected exercise: a deterministic local lifecycle trace inspector. Separate operations make caller expectations and resource lifetimes clearer. The tradeoff is a larger explicit state model; real distributed systems also require peer coordination, in-flight handling, timeouts and recovery, which this tool does not model.

## Run

Go 1.22+; standard library only, from repository root:

```sh
go run ./cmd/lifecycle44 < cmd/lifecycle44/traces.json
go run ./cmd/lifecycle44 -html < cmd/lifecycle44/traces.json > docs/rfc44/index.html
go test -race ./...
go vet ./...
go build ./...
```

[Hosted static example](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc44/). Custom inputs run through the CLI; there is no live Go backend. MIT licensed under the repository LICENSE.

## Educational behavior

Every trace is independent and starts with an already-open abstract connection. The model deliberately does not compose or replay the RFC 36 handshake lab. It does not invent an NCP wire format.

| Current state | send | block | resume | close |
|---|---|---|---|---|
| open | simulated acceptance | blocked | no-op | closed |
| blocked | rejected | no-op | open | closed |
| closed | rejected | rejected | rejected | no-op |

RFC 44 proposes separating blocking from aborting. The resume action, terminal-close behavior, idempotent repeated controls, immediate local transitions and byte-accounting rules above are explicit teaching choices, not a complete lifecycle specified by that RFC. No historical BLOCK/CLOSE command is emitted and no SUSPEND acknowledgment is implemented.

Each step reports before/after state, outcome and issue. Simulated accepted bytes and rejected-send bytes are counted separately. Rejected sends are not buffered or replayed on resume. Closing does not undo previously accepted byte counts. A simulated accepted send proves no actual transmission, receipt or application processing. Rejection count includes blocked sends and control operations attempted after closure.

The sample shows:
- Temporary block/resume: 125 simulated accepted bytes, 50 rejected bytes, 1 rejected action, final open.
- Close cannot be resumed: 10 simulated accepted bytes, 20 rejected bytes, 3 rejected actions, final closed.
- Close while blocked: 0 simulated accepted bytes, 8 rejected bytes, 1 rejected action, final closed.

## Input and errors

One JSON object containing traces:
- 1..20 traces with unique trimmed 1..100-byte names.
- 1..200 ordered events per trace.
- action is exactly send, block, resume or close.
- send requires bytes 1..1048576; controls allow absent or zero bytes.
- The JSON input limit is 64 KiB, which also limits how many bounded traces/events fit in one CLI request.

Unknown fields, unknown actions, invalid bounds, negative counts, trailing JSON values and oversized input are rejected with nonzero exit. A valid scenario containing rejected operations still produces a report and exits zero. No clock, network, file payloads, actual socket operations, switching, remote reconnection, queueing, echoing or encoding conversion is involved. This is an educational model, not historical compliance, a production connection manager or a security boundary.

## Validation

Tests cover all 12 state/action combinations; all 4096 six-event sequences for terminal-close safety, send gating and byte conservation; pause/resume without buffered replay; maximum byte-count accounting; trace independence; invalid input; output errors; and HTML escaping. Repository CI runs race tests, vet, build and generated-report consistency checks.

Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out. Actual source is checked into the existing public MIT repository.

Covered RFC 44; next RFC 45. RFC 26 was previously flagged Not Issued.

