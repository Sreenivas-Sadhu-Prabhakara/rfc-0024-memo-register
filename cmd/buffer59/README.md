# RFC 59: Flow Control - Fixed Versus Demand Allocation

Meyer challenged fixed buffer reservation in June 1970: safety against worst-case demand can waste idle reservations, while demand allocation risks transient overload.

## Official status

RFC Editor status UNKNOWN, source Legacy. updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. Erratum 1784, editorial and Held for Document Update, changes the cease-on-link reference from RFC 35 to RFC 36.

[Official text](https://www.rfc-editor.org/rfc/rfc59.txt) and [metadata](https://www.rfc-editor.org/rfc/rfc59.json) reviewed; metadata and errata freshly checked in this run. These historical documents are not production protocol recommendations.

## Applications and selected exercise

Bank stream capacity planning; cloud pool utilization; distributed backpressure experiments. Selected: Compare admissible demand under one reserved slice versus a shared pool at a supplied snapshot.

## Tradeoffs and boundaries

No cease-on-link, delay, service rate or traffic simulation. Other reservations are omitted from the shared scenario; this is a counterfactual capacity comparison, not a performance prediction. Educational exercise, not historical standards compliance. Commands 59–67 run fixed examples; modify source inputs to explore alternatives. RFC 58 reads binary stdin.

## Run from repository root (Go 1.22+)

```sh
go run ./cmd/buffer59
go test -race ./cmd/buffer59
go vet ./cmd/buffer59
go build ./cmd/buffer59
```

Actual output:

```json
[40,80]
```

Tests cover reservation bounds and representative admission totals. Local validation results and remote publication status are recorded in the batch ledger.

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc59/) displays saved Go output; no live backend is claimed.
