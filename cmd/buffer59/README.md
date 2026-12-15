# RFC 59: Flow Control - Fixed Versus Demand Allocation

Edwin W. Meyer, Jr. of MIT Project MAC wrote this note on 27 June 1970, after people from Project MAC and Lincoln Laboratories had discussed the question together. It argues against the flow control of RFC 54, which allocated a connection a fixed slice of the receiving NCP's buffer space in advance using `ALL` commands. Meyer grants that scheme its one advantage — if no more than 100% of the buffers are allocated, a host can never be offered more than it can hold — then lists six disadvantages against it, beginning with chronic underutilization of resources and highly restricted bandwidth, and prefers the "cease on link" scheme from UCLA, under which a connection draws on whatever buffer space is free and is quenched only when its input queue grows too large relative to the space that remains.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc59.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc59.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. An [errata page](https://www.rfc-editor.org/errata/rfc59) is listed. Its single entry, errata ID 1784, is editorial and Held for Document Update: it corrects the citation of the "cease on link" scheme throughout the document from RFC 35 to RFC 36. That is a bibliographic correction to which earlier note the scheme came from, and it changes nothing this lab computes; the allocation arithmetic below does not depend on the citation. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank stream capacity planning; cloud pool utilization; distributed backpressure experiments. Selected: Compare admissible demand under one reserved slice versus a shared pool at a supplied snapshot.

Each case is one connection observed at a single instant, described by the NCP's total buffer capacity, the slice reserved for this connection under the RFC 54 scheme, how much of that slice is already occupied by data the attached process has not read out, and how much data the sender offers. Fixed allocation may admit only what is left of this connection's own reservation. Demand allocation may admit anything the NCP's buffers are not already holding. The report gives both admitted amounts, how much of the offered data each scheme leaves waiting, and the advantage: how much more demand allocation takes. Where the advantage is zero the reservation was large enough, and its idle remainder is the waste Meyer's first objection names — an allocation, as he puts it, "can be taken back only if it is used".

## Boundaries and tradeoffs

No "cease on link" mechanism, delay, service rate or traffic simulation: no `SPD` suspend, no `RSM` resume, no special RFNM bit, no maximum permissible queue length recalculated as the pool drains, and none of the drastic input-queue deletion RFC 59 reserves for a jammed NCP. Other connections' reservations are omitted from the shared pool, so demand allocation here competes with nothing and a real NCP's free space would be smaller; this is a counterfactual capacity comparison at one instant, not a performance prediction. Meyer's remaining four objections — overhead during normal operation, inflexibility under increasing load, optimizing for the wrong case, and allocation synchrony lost to message length indeterminacy — are arguments this arithmetic cannot express. Educational exercise, not historical standards compliance.

Modelling choices added by this upgrade. The input is now read from stdin instead of being hardcoded in `main()`, and carries a set of named cases, so the same comparison runs over several connections in one report. Quantities are counts of abstract, equal-sized buffer units with no bit size attached, and every computation is integer arithmetic — `min` over integer differences, never binary floating point — so no admitted count is ever a rounded value. A snapshot the field-level validation refuses (a negative quantity, a reservation larger than capacity, or more in use than was reserved) is recorded in that case's `error` field with its comparison left unset, rather than failing the whole run, so a rejected input is visible on the hosted page beside the accepted ones. A malformed scenario envelope still exits nonzero: an empty case list, more than twenty cases, or a blank, untrimmed, over-long or duplicate case name.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/buffer59 < cmd/buffer59/scenario.json
go test -race ./cmd/buffer59
go vet ./cmd/buffer59
go build ./cmd/buffer59
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Type 2 file transfer against a cautious fixed reservation",
      "capacity": 100,
      "reserved": 50,
      "used": 10,
      "demand": 80,
      "reservation_free": 40,
      "pool_free": 90,
      "fixed_admitted": 40,
      "shared_admitted": 80,
      "fixed_deferred": 40,
      "shared_deferred": 0,
      "advantage": 40,
      "reason": "fixed allocation is held to the 40 unit(s) left of its own 50-unit reservation, so 40 of the 80 offered unit(s) wait; demand allocation draws on the 90 free unit(s) in the pool and takes the whole demand; demand allocation admits 40 more unit(s)"
    },
    {
      "name": "Type 1 console connection: the reservation covers it and sits idle",
      "capacity": 100,
      "reserved": 10,
      "used": 1,
      "demand": 4,
      "reservation_free": 9,
      "pool_free": 99,
      "fixed_admitted": 4,
      "shared_admitted": 4,
      "fixed_deferred": 0,
      "shared_deferred": 0,
      "advantage": 0,
      "reason": "the 9 unit(s) left of the 10-unit reservation already cover the whole demand of 4; demand allocation draws on the 99 free unit(s) in the pool and takes the whole demand; both schemes admit 4, but fixed allocation ties up 9 unit(s) nothing else may use"
    },
    {
      "name": "Reservation exhausted: fixed allocation stops the flow entirely",
      "capacity": 100,
      "reserved": 20,
      "used": 20,
      "demand": 30,
      "reservation_free": 0,
      "pool_free": 80,
      "fixed_admitted": 0,
      "shared_admitted": 30,
      "fixed_deferred": 30,
      "shared_deferred": 0,
      "advantage": 30,
      "reason": "fixed allocation is held to the 0 unit(s) left of its own 20-unit reservation, so 30 of the 30 offered unit(s) wait; demand allocation draws on the 80 free unit(s) in the pool and takes the whole demand; demand allocation admits 30 more unit(s)"
    },
    {
      "name": "Rejected: more reserved than the NCP has buffer space",
      "capacity": 10,
      "reserved": 11,
      "used": 0,
      "demand": 1,
      "reservation_free": 0,
      "pool_free": 0,
      "fixed_admitted": 0,
      "shared_admitted": 0,
      "fixed_deferred": 0,
      "shared_deferred": 0,
      "advantage": 0,
      "reason": "rejected before the comparison was computed",
      "error": "reserved 11 exceeds total capacity 10"
    }
  ]
}
```

The first case is the snapshot the pre-upgrade command computed inside `main()`, `compare(100, 50, 10, 80)`, and it still gives the same answer: 40 admitted under fixed allocation, 80 under demand allocation.

Tests are in `model_test.go` (the formerly hardcoded snapshot pinned by name, nine accepted snapshots including an exhausted reservation, a reservation equal to capacity, zero demand, zero capacity and a demand exceeding the pool, the invariant that fixed allocation never admits more than demand allocation, every field-level rejection including the over-reservation the pre-upgrade test covered, per-case independence, the reason text, and the scenario rejections: empty case list, far too many cases, and blank, whitespace, untrimmed, over-long and duplicate names, plus the twenty-case boundary) and `main_test.go` (the committed sample's computed values and its carrying of the formerly hardcoded input, HTML rendering and escaping, unknown fields, unknown top-level keys, trailing JSON, wrong types, oversized input, positional arguments and output write errors).

Regenerate the page with `go run ./cmd/buffer59 -html < cmd/buffer59/scenario.json > docs/rfc59/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc59/) is static saved Go output, not a live backend.
