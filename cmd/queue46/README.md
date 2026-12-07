# RFC 46 bounded request-queue lab

RFC 46, **ARPA Network Protocol Notes**, by Edwin E. Meyer, Jr. (MIT Project MAC), is dated 17 April 1970. It contributes an intentionally incomplete proposal to the early Host-to-Host protocol discussion.

Official text and metadata read on 2026-12-07:
- https://www.rfc-editor.org/rfc/rfc46.txt
- https://www.rfc-editor.org/info/rfc46/
- https://www.rfc-editor.org/rfc/rfc46.json

Status/category **UNKNOWN**, Legacy source/stream; no updates, updated-by, obsoletes or obsoleted-by relationships are listed. References to RFCs 33, 36 and 40 in the discussion do not imply a formal metadata update relationship.

The proposal favors a simple extensible base, layered IMP/NCP/UCC responsibilities, instance tags in socket identifiers, socket states, practical event-queue limits, connection-level block/resume, interrupts independent of data, and echo testing. It also discusses close/data ordering and remote process creation. These ideas responded to independent hosts needing interoperable behavior despite scarce buffers and asynchronous communication. They remain useful design lessons; the historical protocols are not production recommendations.

Three applications inspired by its event-queue discussion:
1. Bounded admission queues for banking API connection/session requests.
2. Cloud worker request queues with visible overload outcomes.
3. Distributed-service control-plane FIFO and request-lifecycle audits.

Selected exercise: a small deterministic local model of the **incoming request subset** of a socket's event queue. This makes disclosure versus consumption and overload behavior visible. Tradeoff: bounding memory prevents unlimited backlog, but discarding an incoming request requires an explicit recovery policy in a real system. This lab reports the discard; it implements no retry, durable storage or delivery guarantee.

## Run

Go 1.22+; standard library only. From repository root:

```sh
go run ./cmd/queue46 < cmd/queue46/traces.json
go run ./cmd/queue46 -html < cmd/queue46/traces.json > docs/rfc46/index.html
go test -race ./...
go vet ./...
go build ./...
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc46/). It has no live Go backend. Custom inputs run through the CLI. MIT licensed under the repository LICENSE.

## Modeled behavior

Each trace begins inactive, with an empty queue. Open means listening but unconnected, matching this RFC's terminology; it does not mean an established connection.

| Action | Behavior in this exercise |
|---|---|
| listen | Inactive becomes open. Repeated listen while open is a no-op; while connected it is rejected. |
| request | When open and below capacity, append a request in trace order. Otherwise auto-reject if inactive/connected, or discard the incoming request with a simulated ERR notice if full. |
| status | Disclose the earliest unreported queued request and mark it reported. Keep it in the queue. If none remains unreported, report that fact. |
| reject | When open, remove and explicitly reject the earliest queued request, even if already reported. |
| accept | When open, accept the earliest queued request, automatically reject the remaining queued requests, clear the queue and mark connected locally. |

Accept/reject with an empty open queue reports no pending request; on a non-open socket it is rejected. Those diagnostic choices, immediate local acceptance, repeated-listen behavior, supplied capacities and request IDs are explicit educational conventions. State names, request retention until accept/reject, FIFO processing, request rejection when not open, overflow reporting and rejection of pending requests after accepting one are drawn from the relevant RFC sections.

The tool does not contact a peer or emit actual RFC/CLS/ERR commands. A simulated ERR notice is only an output string. IDs are audit labels, not socket encodings. The same peer may issue multiple separately identified requests; IDs must be unique within a trace, including IDs of discarded or rejected requests.

Reported requests still occupy capacity. Overflow drops the incoming request, never an existing entry. Status never frees capacity or silently accepts a connection. Every step contains an independent queue snapshot, preventing later disclosures from changing earlier history.

The fixture has three traces and 22 event rows:
- Bounded FIFO/disclosure: overflow r3; reject r1; accept r2; auto-reject r4 after connection.
- Accepting a rejects queued b and c.
- A request to an inactive socket is auto-rejected, followed by empty-queue probes.

## Scope and limits

This request-only subset omits accept/reject/close notification events, asynchronous handshake, local close/deactivation, full socket identifiers, control encoding, flow control, interrupts, RFNM, timers, data transmission and UCC. It does not compose the prior handshake or block/close labs or claim full historical compliance. Trace order is the supplied observation order; no wall clock or concurrency is simulated. A real implementation also needs authentication, resource isolation, race handling, fairness, timeout and recovery decisions.

Input is one JSON object with 1..20 traces. Names are unique trimmed 1..100-byte labels. Capacity is 1..64 requests; each trace has 1..200 events. Request IDs and peer labels are trimmed 1..100 bytes. Only request events carry id/peer; all other actions require absent or empty values.

The CLI rejects unknown fields/actions, invalid bounds, duplicate IDs, trailing values and input above 64 KiB, with nonzero exit. Valid scenarios with operational rejections or overflow produce a report and exit zero. All collection maxima remain subject to the total input limit. There are no network requests or external side effects.

## Validation

Tests enumerate all 3125 five-event action sequences at each capacity 1, 2 and 3 (9375 traces), checking request conservation, queue bounds, FIFO order and disclosure retention. Targeted tests cover reported requests consuming capacity, immutable history snapshots, acceptance rejecting the remaining queue, inactive/connected rejection, capacity 64, trace independence, invalid input, output errors and HTML escaping. Repository CI runs race tests, vet, build and generated-report consistency checks.

Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out. Actual source is preserved in the existing public MIT repository.

Covered RFC 46; next RFC 47. RFC 26 was previously flagged Not Issued.

