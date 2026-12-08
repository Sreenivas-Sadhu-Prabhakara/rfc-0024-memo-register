# RFC 47 burst headroom and queue-wait lab

RFC 47, **BBN's Comments on NWG/RFC #33**, is dated 20 April 1970. Postel and Crocker circulated Bill Crowther's comments about the IMP's role and buffering assumptions.

Official text and metadata read on 2026-12-08:
- https://www.rfc-editor.org/rfc/rfc47.txt
- https://www.rfc-editor.org/info/rfc47/
- https://www.rfc-editor.org/rfc/rfc47.json

RFC Editor reports **UNKNOWN** status/category, Legacy source/stream, updates **RFC 33**, and no updated-by, obsoletes or obsoleted-by relationships. Metadata publication month is April 1970; the text header gives 20 April (the info page displays 1 April).

Crowther describes small IMP reserves for error control and transient surges, RFNM-based input regulation, and the importance of input/output balance. Multiple links were intended to support bandwidth, but could complicate regulation. Correlated bursts matter even when totals look reasonable. Application buffering belongs at the host, where operating-system resources can serve local needs. This is historical engineering commentary, not a modern deployable protocol or a buffer-sizing recommendation.

Three applications inspired by its ideas:
1. Banking API gateway burst-budget experiments.
2. Cloud queue/worker capacity exercises.
3. Distributed-service ingress-versus-consumer trace analysis.

Selected project: a deterministic finite-buffer FIFO simulator comparing equal offered traffic with different arrival shapes, plus spare capacity and served-message wait. Tradeoff: explicit assumptions make experiments reproducible, but a discrete synthetic model does not establish production capacity, network latency or application performance.

## Run

Go 1.22+; standard library only. From repository root:

```sh
go run ./cmd/burst47 < cmd/burst47/traces.json
go run ./cmd/burst47 -html < cmd/burst47/traces.json > docs/rfc47/index.html
go test -race ./...
go vet ./...
go build ./...
```

[Hosted static example](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc47/). It has no live Go backend; custom inputs run through the CLI. MIT licensed under the repository LICENSE.

## Model and assumptions

A trace supplies capacity, initial queued-message count and ordered slots of arrivals/service budgets. Messages are equal-sized abstract units; ticks have no assigned real-world duration.

For each tick:
1. Drain the old FIFO queue up to that tick's service budget.
2. Compute free slots after draining.
3. Admit new arrivals into that free space.
4. Discard excess incoming arrivals and record the result.

New arrivals cannot be served in the same tick. Unused service is never carried forward. No automatic final drain is added. Initial messages precede new messages and have unknown ages. All traces are independent.

This order, discrete ticks, drop-on-full behavior and supplied capacities are educational conventions, not a historical IMP/RFNM implementation. In particular, the source describes backing traffic up; this toy instead discards excess so pressure is visible. It does not implement sender backpressure, RFNM, multiple links, retransmission, propagation delay, variable packet sizes, application buffering, fairness or concurrent hosts.

The default capacity of three illustrates the source's historical discussion. It is not a recommended production allocation or a claim to reproduce IMP behavior.

Each tick reports:
- queue occupancy before service;
- service budget and actually drained count;
- free slots immediately before arrivals;
- offered, admitted and discarded arrivals;
- queue occupancy after arrivals.

Trace totals include initial occupancy, offered/admitted/discarded/drained counts, final occupancy and peak occupancy. The conservation identity is:

initial + offered = drained + remaining + discarded

Also, offered = admitted + discarded.

## Queue-wait measurements

Each newly admitted message is tagged with its admission tick. At service, its wait is service tick minus admission tick. FIFO is respected. Mean and maximum use only newly admitted messages that have been served by the end of the supplied trace.

Initial messages have unknown ages and are excluded from wait statistics. Discarded messages and still-pending messages are excluded too. Without a served new-message sample, mean/max fields are absent in JSON and displayed unavailable in HTML. Always read wait statistics alongside loss, sample count and remaining occupancy: these are incomplete served-only statistics, not end-to-end latency or an unbiased all-message comparison. No wall-clock benchmark is run.

## Example results

| Trace | Offered | Initial | Drained | Discarded | Remaining | Mean wait ticks |
|---|---:|---:|---:|---:|---:|---:|
| Staggered arrivals | 6 | 0 | 6 | 0 | 0 | 1.000 |
| Synchronized burst | 6 | 0 | 3 | 3 | 0 | 1.333 |
| Existing backlog | 3 | 2 | 3 | 2 | 0 | 2.000 |

The first two use the same total arrivals and per-tick service budgets. Their outcomes differ because arrivals are distributed differently. The last row's mean has only one new-message sample, excluding the two initial messages.

## Input and validation

One JSON object containing 1..20 traces:
- Unique trimmed names, 1..100 bytes.
- Capacity 1..1000 messages, initial 0..capacity (omitted initial defaults to zero).
- 1..200 slots per trace.
- Each slot's arrivals/service is an integer 0..100000; omitted values default to zero.
- Total input no larger than 64 KiB, limiting how many bounded collections fit.

Unknown fields, trailing JSON, invalid bounds, negative counts and oversized input return nonzero exit. Valid traces with discarded arrivals still emit a report and exit zero. The simulator makes no network requests or external changes.

Tests cover 3584 two-slot schedules across capacities 1..4 and all valid initial occupancies, conservation, queue bounds, service ordering, no banking of unused service, FIFO waits, unknown/pending/discarded wait exclusion, maximum configured counts, trace independence, invalid input, output errors and HTML escaping. Repository CI runs race tests, vet, build and generated-report consistency checks.

Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out. Actual source is preserved in the existing public MIT repository.

Covered RFC 47; next RFC 48. RFC 26 was previously flagged Not Issued.

