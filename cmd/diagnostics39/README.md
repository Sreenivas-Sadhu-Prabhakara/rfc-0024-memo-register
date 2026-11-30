# RFC 39 error diagnostics lab

RFC 39, Comments on Protocol Re: NWG/RFC #36, by E. Harslem and J. F. Heafner (25 March 1970), proposes debugging aids for early NCP development. It distinguishes content, status, and resource errors, and discusses queries, termination notification, host up/down messages, transmit/broadcast, and protocol complexity. These are historical suggestions, not production recommendations.

Read and metadata verified 2026-11-30:
https://www.rfc-editor.org/rfc/rfc39.txt
https://www.rfc-editor.org/info/rfc39
https://www.rfc-editor.org/rfc/rfc39.json

Category/status UNKNOWN; source/stream Legacy. Updates RFC 36. No updated-by, obsoletes or obsoleted-by relationships are listed.

Three applications inspired by its ideas:
1. Banking integration diagnostics that separate invalid destinations, state conflicts, and exhausted resources.
2. Cloud connection-pool incident training.
3. Distributed-systems error taxonomy and snapshot inspection.

Selected exercise: an offline Go classifier for independent synthetic snapshots. Operations are connect, send, resume, and close. Each result retains the supplied operation and snapshot, reports allow/reject, error class, a symbolic code, reason, and a historical follow-up note for resource errors. No command or state change is executed.

Rules:
- send/resume/close on an unconnected destination: content / UNCONNECTED_LINK.
- send on a blocked connection: status / BLOCKED_LINK.
- resume on an unblocked connection: status / ALREADY_UNBLOCKED.
- connect when already connected: status / ALREADY_CONNECTED (an explicit teaching addition).
- connect to an absent program: resource / UNKNOWN_PROGRAM.
- connect with a full table: resource / CONNECTION_TABLE_FULL.
- Other supplied preconditions pass: none / OK.

The RFC's error classes and examples inspire the rules. Symbolic codes, JSON structure, allow/reject outcome and validation are this lab's choices. For connect, precedence is already connected, absent program, full table, then success. If multiple faults coexist, the first is reported. Resource errors carry a note about the RFC's suggested CLS response; no historical message is emitted.

Tradeoff: classification makes different failure causes visible, but a snapshot cannot establish live peer health or a safe recovery/retry policy. The exercise does not implement historical ERR encoding, query/recovery commands, notifications, broadcast, full connection lifecycle, or NCP compliance. No mapping to HTTP status codes is implied.

Run at repository root with Go 1.22+:
```sh
go run ./cmd/diagnostics39 < cmd/diagnostics39/cases.json
go run ./cmd/diagnostics39 -html < cmd/diagnostics39/cases.json > docs/rfc39/index.html
go test -race ./...
go vet ./...
go build ./...
```

Input: one JSON object containing 1–100 uniquely named cases. Names are exact, trimmed strings of 1–100 bytes. Each case has operation and snapshot. connected and blocked default false; blocked requires connected=true in this model. Connect requires explicit non-null program_exists, table_used and table_capacity; the last two are unsigned 32-bit values, with used <= capacity. Zero capacity is valid and means a full table. Resource fields must be omitted for other operations.

Unknown fields, trailing JSON, input above 64 KiB, numeric overflow, invalid labels, unsupported operations and inconsistent snapshots are input errors with a nonzero process exit. Well-formed cases rejected by the simulated rules still produce a report and zero exit for inspection. Allow means only the supplied preconditions pass, not an actual successful operation. Each case is independent.

Tests cover all valid connected/blocked state combinations for send/resume/close, resource boundary cases, fault precedence, unchanged input snapshots, summary totals, invalid input and HTML escaping. CI checks generated-report consistency.

Hosted static report: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc39/
No live Go backend is deployed. Run the CLI for custom input. Source is MIT-licensed under the repository license. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in; actual source is preserved in the existing public repository.

Covered RFC 39; next RFC 40. RFC 26 was previously flagged Not Issued.
