# RFC 65: Comments on Host/Host Protocol document #1

Dave Walden wrote this note on 29 August 1970, from A/S Norsk Data-Elektronikk, as page-by-page comments on Host-Host Protocol Document No. 1, which Steve Crocker had circulated on 3 August. It is short and blunt: eliminate marking by splitting each regular message into a leader message and a data message; send control messages to and from a control socket rather than over a control link; assign sockets permanently to network resources and publish a directory of them; limit the links; make the allocate mechanism work in the receiver's buffer units; drop the ERR mechanism in favour of a process-to-process acknowledgment on every message. Walden closes by admitting he feels "a tiny bit guilty suggesting changes I don't have to implement any more".

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc65.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc65.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank connection-slot planning; cloud handle allocation; distributed resource registry teaching. Selected: Allocate the first free symbolic slot and reuse explicitly freed slots.

The page-6 comment is the one this lab models. Links, Walden writes, have no host-to-host purpose other than identifying a connection so that socket numbers do not have to be included in all messages, and to simplify table look-ups in the NCPs. But a destination number is 9 bits, so there are possibly 512 links with the same number, links do not aid table look-ups very much, and "finding the next available link to a particular destination is very ugly". He therefore suggests limiting the number of links to a total of n (32, 64, 256 or some other good number) for all destinations, so that a particular link is only in use to one destination at a time. "This change makes picking the next available link very simple." The lab keeps one bounded table of links shared by all destinations: an allocation scans from the start and takes the first free link, a release puts a link back, and the next allocation reuses the released link rather than running on to the end of the table. When every link is in use the table is full and the allocation is refused.

## Boundaries and tradeoffs

A single shared namespace makes the next free link trivial to find but caps the total number of active destinations, and the cap is shared, so one busy destination can exhaust the table for every other. The lab implements no pseudo-link wire field, no acknowledgment protocol, no socket or host numbers, no concurrency and no stale-handle protection. Destinations are opaque names and a link's identity is only its index. It is an educational exercise, not historical standards compliance.

This upgrade added the input and report, not the computation. The formerly hardcoded two-link, two-destination case is now the first case in `scenario.json`, and the run carries several named cases so the same allocator can be compared across tables of different sizes; each case gets its own table, so the same destination may hold a link in more than one case. Operations are an explicit ordered list, so the release that the original test performed by clearing a slot directly is now expressible as data. A refused operation (`full`, `empty destination`, releasing a link that is already free) is recorded on its own step and the case continues, which is what lets one case show exhaustion followed by reuse. A case the validation refuses outright (link table outside 1..256, more than 200 operations, an unknown `op`, a release naming a link outside the table, a destination longer than 100 bytes) is reported in that case's `error` field instead of failing the whole run, so the committed sample can show a rejection on the hosted page. A malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/links65 < cmd/links65/scenario.json
go test -race ./cmd/links65
go vet ./cmd/links65
go build ./cmd/links65
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Two destinations take the first free links",
      "links": 2,
      "steps": [
        {
          "order": 1,
          "op": "allocate",
          "destination": "bank-api",
          "link": 0,
          "table": [
            "bank-api",
            ""
          ]
        },
        {
          "order": 2,
          "op": "allocate",
          "destination": "cloud-worker",
          "link": 1,
          "table": [
            "bank-api",
            "cloud-worker"
          ]
        }
      ],
      "allocated": 2,
      "released": 0,
      "refused": 0,
      "in_use": 2,
      "final_table": [
        "bank-api",
        "cloud-worker"
      ]
    },
    {
      "name": "A full table refuses, then reuses the link that was released",
      "links": 2,
      "steps": [
        {
          "order": 1,
          "op": "allocate",
          "destination": "bank-api",
          "link": 0,
          "table": [
            "bank-api",
            ""
          ]
        },
        {
          "order": 2,
          "op": "allocate",
          "destination": "cloud-worker",
          "link": 1,
          "table": [
            "bank-api",
            "cloud-worker"
          ]
        },
        {
          "order": 3,
          "op": "allocate",
          "destination": "settlement-feed",
          "table": [
            "bank-api",
            "cloud-worker"
          ],
          "error": "full"
        },
        {
          "order": 4,
          "op": "release",
          "link": 0,
          "table": [
            "",
            "cloud-worker"
          ]
        },
        {
          "order": 5,
          "op": "allocate",
          "destination": "settlement-feed",
          "link": 0,
          "table": [
            "settlement-feed",
            "cloud-worker"
          ]
        }
      ],
      "allocated": 3,
      "released": 1,
      "refused": 1,
      "in_use": 2,
      "final_table": [
        "settlement-feed",
        "cloud-worker"
      ]
    },
    {
      "name": "Releases open earlier links, so the next allocation does not go to the end",
      "links": 4,
      "steps": [
        {
          "order": 1,
          "op": "allocate",
          "destination": "ledger",
          "link": 0,
          "table": [
            "ledger",
            "",
            "",
            ""
          ]
        },
        {
          "order": 2,
          "op": "allocate",
          "destination": "statements",
          "link": 1,
          "table": [
            "ledger",
            "statements",
            "",
            ""
          ]
        },
        {
          "order": 3,
          "op": "allocate",
          "destination": "cards",
          "link": 2,
          "table": [
            "ledger",
            "statements",
            "cards",
            ""
          ]
        },
        {
          "order": 4,
          "op": "allocate",
          "destination": "fraud-scoring",
          "link": 3,
          "table": [
            "ledger",
            "statements",
            "cards",
            "fraud-scoring"
          ]
        },
        {
          "order": 5,
          "op": "release",
          "link": 1,
          "table": [
            "ledger",
            "",
            "cards",
            "fraud-scoring"
          ]
        },
        {
          "order": 6,
          "op": "release",
          "link": 2,
          "table": [
            "ledger",
            "",
            "",
            "fraud-scoring"
          ]
        },
        {
          "order": 7,
          "op": "allocate",
          "destination": "payments",
          "link": 1,
          "table": [
            "ledger",
            "payments",
            "",
            "fraud-scoring"
          ]
        },
        {
          "order": 8,
          "op": "allocate",
          "destination": "reconciliation",
          "link": 2,
          "table": [
            "ledger",
            "payments",
            "reconciliation",
            "fraud-scoring"
          ]
        }
      ],
      "allocated": 6,
      "released": 2,
      "refused": 0,
      "in_use": 4,
      "final_table": [
        "ledger",
        "payments",
        "reconciliation",
        "fraud-scoring"
      ]
    },
    {
      "name": "Rejected: a release names a link outside the table",
      "links": 2,
      "steps": [],
      "allocated": 0,
      "released": 0,
      "refused": 0,
      "in_use": 0,
      "final_table": [],
      "error": "operation 2 releases link 5, outside a 2-link table"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. `TestFormerlyHardcodedTwoDestinationCase` pins the input the pre-upgrade `main()` hardcoded: two links, allocate `bank-api` then `cloud-worker`, which still take links 0 and 1 and leave the table `[bank-api cloud-worker]`. The rest cover first-free-link order, exhaustion on a full table, reuse of a released link, the lowest free link winning after several releases out of order, an empty destination refused without taking a link, releasing an already-free link, an empty operation list, counter agreement with the final table, case independence, the table rendering used by the HTML report, and every per-case and envelope rejection including the limit boundaries. Harness tests pin the committed sample's computed values and its HTML rendering, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc65/) is static saved Go output, not a live backend.
