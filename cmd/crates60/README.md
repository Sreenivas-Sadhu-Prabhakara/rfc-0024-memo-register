# RFC 60: A Simplified NCP Protocol

Richard Kalin of MIT Lincoln Laboratory wrote RFC 60 on 13 July 1970, offering it as an alternative to the protocol proposed by RFC 54. It defines an NCP simple enough to implement on a very small computer yet extensible for a large timesharing machine, and it argues that because worst-case storage can be predicted in advance, a conservative implementation needs no resource allocation or storage control procedures at all. Its central premise is that every user-to-user connection should be bi-directional: one duplex link identified by a pair of socket numbers, with a number of "crates", or message containers, circulating over it. The note was late by the author's own admission, and he hoped a majority of sites could be talking to one another by the end of that summer.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc60.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc60.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank message-budget teaching; cloud token pools; distributed in-flight conservation. Selected: Move crates between the local, in-transit and remote counts of a duplex link without changing their total.

RFC 60 allocates a buffer at each end of a duplex link to hold a crate and the message it carries, and concludes that "worst case buffer requirements are equal to the number of crates in circulation, or the 'capacity' of the link." This lab tracks where a link's crates are. Each crate is counted at the local end, in transit over the network, or at the remote end, and a transfer moves exactly one crate from one of those places to another. A transfer out of an empty place is refused and changes nothing, so the total never drifts from the link's capacity. That is the property the RFC leans on, and each case reports it transfer by transfer, together with the starting pool, the capacity, how many transfers were offered and applied, the final pool, and whether the total was conserved.

All counts are plain Go integers. Nothing in the model uses binary floating point, so every crate count and the conservation check are exact.

## Boundaries and tradeoffs

Three counters abstract where a crate is; they are not the RFC's four-state buffer cycle (empty, holding a message-laden crate to unload, holding an empty crate, holding a message-laden crate to send). The lab carries no messages, so it cannot distinguish a laden crate from an empty one, and in-transit crates have no propagation delay or ordering. It implements none of the control messages: no RFDL or ACDL to open a link and agree a buffer count, no DEC to shrink it, no INC or INCR to add crates for throughput, no ABEND, and no STOP/LINQ/START recovery, which is the one place the RFC itself counts local crates against capacity to decide whether messages are still in transit. There is no network, no wire format and no compliance claim. Both ends are trusted and single-threaded. This is an educational exercise, not historical standards compliance.

Two modelling choices were added in this upgrade. The single case that used to be hardcoded in `main()` is now one named case among several read from stdin, so one report can compare links; each case is independent, and capacity is whatever its starting pool holds. A transfer the gate refuses stops that case and is recorded as an `error` on it, keeping the transfers accepted before it, rather than failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, over-long or duplicate case name) still exits nonzero. That keeps the committed sample able to show a refusal on the hosted page. Per-case limits are a non-negative starting pool, at most 100000 crates in circulation and at most 200 transfers.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/crates60 < cmd/crates60/scenario.json
go test -race ./cmd/crates60
go vet ./cmd/crates60
go build ./cmd/crates60
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Two crates, one sent on and delivered: the lab's original fixed example",
      "initial": {
        "local": 2,
        "transit": 0,
        "remote": 0
      },
      "capacity": 2,
      "transfers_offered": 2,
      "transfers_applied": 2,
      "steps": [
        {
          "order": 1,
          "from": "local",
          "to": "transit",
          "after": {
            "local": 1,
            "transit": 1,
            "remote": 0
          }
        },
        {
          "order": 2,
          "from": "transit",
          "to": "remote",
          "after": {
            "local": 1,
            "transit": 0,
            "remote": 1
          }
        }
      ],
      "final": {
        "local": 1,
        "transit": 0,
        "remote": 1
      },
      "conserved": true
    },
    {
      "name": "A full round trip returns every crate to the local end",
      "initial": {
        "local": 2,
        "transit": 0,
        "remote": 0
      },
      "capacity": 2,
      "transfers_offered": 4,
      "transfers_applied": 4,
      "steps": [
        {
          "order": 1,
          "from": "local",
          "to": "transit",
          "after": {
            "local": 1,
            "transit": 1,
            "remote": 0
          }
        },
        {
          "order": 2,
          "from": "transit",
          "to": "remote",
          "after": {
            "local": 1,
            "transit": 0,
            "remote": 1
          }
        },
        {
          "order": 3,
          "from": "remote",
          "to": "transit",
          "after": {
            "local": 1,
            "transit": 1,
            "remote": 0
          }
        },
        {
          "order": 4,
          "from": "transit",
          "to": "local",
          "after": {
            "local": 2,
            "transit": 0,
            "remote": 0
          }
        }
      ],
      "final": {
        "local": 2,
        "transit": 0,
        "remote": 0
      },
      "conserved": true
    },
    {
      "name": "Capacity three: both ends holding crates while one is in flight",
      "initial": {
        "local": 1,
        "transit": 1,
        "remote": 1
      },
      "capacity": 3,
      "transfers_offered": 3,
      "transfers_applied": 3,
      "steps": [
        {
          "order": 1,
          "from": "transit",
          "to": "remote",
          "after": {
            "local": 1,
            "transit": 0,
            "remote": 2
          }
        },
        {
          "order": 2,
          "from": "remote",
          "to": "transit",
          "after": {
            "local": 1,
            "transit": 1,
            "remote": 1
          }
        },
        {
          "order": 3,
          "from": "local",
          "to": "transit",
          "after": {
            "local": 0,
            "transit": 2,
            "remote": 1
          }
        }
      ],
      "final": {
        "local": 0,
        "transit": 2,
        "remote": 1
      },
      "conserved": true
    },
    {
      "name": "Refused: the remote end has no crate to send back",
      "initial": {
        "local": 1,
        "transit": 0,
        "remote": 0
      },
      "capacity": 1,
      "transfers_offered": 3,
      "transfers_applied": 1,
      "steps": [
        {
          "order": 1,
          "from": "local",
          "to": "transit",
          "after": {
            "local": 0,
            "transit": 1,
            "remote": 0
          }
        }
      ],
      "final": {
        "local": 0,
        "transit": 1,
        "remote": 0
      },
      "conserved": true,
      "error": "transfer 2, \"remote\" to \"local\": invalid transfer"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They keep every case the pre-upgrade tests covered: the two-crate round trip with its conservation check, the refused transfer out of an empty pool with no mutation on failure, and the exhaustive sweep over every starting pool up to four crates per place crossed with every ordered pair of pool names, now including unknown and empty names. `TestFormerlyHardcodedCaseKeepsItsOriginalAnswer` pins the case that used to live in `main()`. Further tests cover a link with no transfers, a case that stops at its refused transfer, same-pool and unknown-pool transfers, a negative starting pool, the crate and transfer ceilings with their accepted boundaries, case independence, and every scenario-envelope rejection. Harness tests pin the committed sample's computed values and cover unknown fields, a non-integer count, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc60/) is static saved Go output, not a live backend.
