# RFC 88: NETRJS: A third level protocol for Remote Job Entry

Braden and Wolfe described NETRJS in January 1971 so a program on a remote ARPA Network host could impersonate a remote batch terminal at UCLA's Campus Computing Network: five network connections stood in for an operator console, a card reader, a line printer and a card punch, and OS/360 jobs travelled over them in place of punched cards.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc88.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc88.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; obsoleted_by: RFC189; updates, updated_by and obsoletes: none. An [errata page](https://www.rfc-editor.org/errata/rfc88) is listed; it does not alter the channel, block-size or socket rules this lab checks. These are historical documents, not production protocol recommendations.

## Applications and exercise

Batch-job gateway channel budgeting; multiplexed device-stream validation for industrial print/punch equipment; per-connection frame-size conformance checks in a message broker. Selected: a NETRJS session planner and validator that computes the five-channel socket table from a base aen and checks blocks, buffer allocations and marking against the note's stated limits.

## Boundaries and tradeoffs

Implements no NCP, no RFC/ALL flow control, no block format (BCBYTE, CHECK, DEVBYTE, record compression, sequence numbers), no RJS, no SIGNON/SIGNOFF exchange and no actual job submission. RFC 88 does not state an aen field width, so this lab assumes **8 bits** (aen 0..255) and rejects any base A where A+5 would not fit. The CCN incoming logger allocates six consecutive aens A..A+5 but the note assigns only five channels, so **A+4 is reported as allocated-but-unassigned** and no purpose is invented for it. Oversized blocks, under-allocated buffers and a marking that is not a multiple of 8 are reported as findings rather than errors, because the note states the limits without stating the consequence. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/netrjs88 < cmd/netrjs88/sessions.json
go run ./cmd/netrjs88 -html < cmd/netrjs88/sessions.json > docs/rfc88/index.html
go test -race ./cmd/netrjs88
go vet ./cmd/netrjs88
go build ./cmd/netrjs88
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Standard remote site, conforming",
      "user": 12,
      "base_aen": 32,
      "allocated_aens": "32..37",
      "channels": [
        {
          "channel": "operator_input",
          "ccn_socket": "(12,32)",
          "aen": 32,
          "aen_offset": "A",
          "direction": "input to CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 130,
          "allocation_meets_minimum": true,
          "blocks": 2,
          "total_bytes": 21,
          "oversized_blocks": 0
        },
        {
          "channel": "operator_output",
          "ccn_socket": "(12,33)",
          "aen": 33,
          "aen_offset": "A+1",
          "direction": "output from CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 130,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 130,
          "oversized_blocks": 0
        },
        {
          "channel": "card_reader",
          "ccn_socket": "(12,34)",
          "aen": 34,
          "aen_offset": "A+2",
          "direction": "input to CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 900,
          "allocation_meets_minimum": true,
          "blocks": 2,
          "total_bytes": 1540,
          "oversized_blocks": 0
        },
        {
          "channel": "printer",
          "ccn_socket": "(12,35)",
          "aen": 35,
          "aen_offset": "A+3",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 900,
          "allocation_meets_minimum": true,
          "blocks": 2,
          "total_bytes": 1032,
          "oversized_blocks": 0
        },
        {
          "channel": "punch",
          "ccn_socket": "(12,37)",
          "aen": 37,
          "aen_offset": "A+5",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 900,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 800,
          "oversized_blocks": 0
        }
      ],
      "unassigned_aen": 36,
      "unassigned_note": "allocated by the CCN incoming logger as one of the six consecutive aens, but RFC 88 assigns no channel to A+4",
      "marking_bits": 8,
      "marking_multiple_of_8": true,
      "oversized_block_findings": [],
      "under_allocated_channels": [],
      "blocks": 8,
      "total_bytes": 3523,
      "clean": true
    },
    {
      "name": "Remote site with every finding",
      "user": 7,
      "base_aen": 64,
      "allocated_aens": "64..69",
      "channels": [
        {
          "channel": "operator_input",
          "ccn_socket": "(7,64)",
          "aen": 64,
          "aen_offset": "A",
          "direction": "input to CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 130,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 131,
          "oversized_blocks": 1
        },
        {
          "channel": "operator_output",
          "ccn_socket": "(7,65)",
          "aen": 65,
          "aen_offset": "A+1",
          "direction": "output from CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 129,
          "allocation_meets_minimum": false,
          "blocks": 1,
          "total_bytes": 900,
          "oversized_blocks": 1
        },
        {
          "channel": "card_reader",
          "ccn_socket": "(7,66)",
          "aen": 66,
          "aen_offset": "A+2",
          "direction": "input to CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 900,
          "allocation_meets_minimum": true,
          "blocks": 2,
          "total_bytes": 1801,
          "oversized_blocks": 1
        },
        {
          "channel": "printer",
          "ccn_socket": "(7,67)",
          "aen": 67,
          "aen_offset": "A+3",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 899,
          "allocation_meets_minimum": false,
          "blocks": 1,
          "total_bytes": 450,
          "oversized_blocks": 0
        },
        {
          "channel": "punch",
          "ccn_socket": "(7,69)",
          "aen": 69,
          "aen_offset": "A+5",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 0,
          "allocation_meets_minimum": false,
          "blocks": 1,
          "total_bytes": 1800,
          "oversized_blocks": 1
        }
      ],
      "unassigned_aen": 68,
      "unassigned_note": "allocated by the CCN incoming logger as one of the six consecutive aens, but RFC 88 assigns no channel to A+4",
      "marking_bits": 12,
      "marking_multiple_of_8": false,
      "oversized_block_findings": [
        {
          "block": 1,
          "channel": "operator_input",
          "bytes": 131,
          "limit_bytes": 130
        },
        {
          "block": 2,
          "channel": "operator_output",
          "bytes": 900,
          "limit_bytes": 130
        },
        {
          "block": 3,
          "channel": "card_reader",
          "bytes": 901,
          "limit_bytes": 900
        },
        {
          "block": 6,
          "channel": "punch",
          "bytes": 1800,
          "limit_bytes": 900
        }
      ],
      "under_allocated_channels": [
        "operator_output",
        "printer",
        "punch"
      ],
      "blocks": 6,
      "total_bytes": 5082,
      "clean": false
    },
    {
      "name": "Highest base aen that still fits the field",
      "user": 3,
      "base_aen": 250,
      "allocated_aens": "250..255",
      "channels": [
        {
          "channel": "operator_input",
          "ccn_socket": "(3,250)",
          "aen": 250,
          "aen_offset": "A",
          "direction": "input to CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 256,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 13,
          "oversized_blocks": 0
        },
        {
          "channel": "operator_output",
          "ccn_socket": "(3,251)",
          "aen": 251,
          "aen_offset": "A+1",
          "direction": "output from CCN",
          "lifetime": "open throughout the session",
          "block_limit_bytes": 130,
          "minimum_allocation_bytes": 130,
          "declared_allocation_bytes": 256,
          "allocation_meets_minimum": true,
          "blocks": 0,
          "total_bytes": 0,
          "oversized_blocks": 0
        },
        {
          "channel": "card_reader",
          "ccn_socket": "(3,252)",
          "aen": 252,
          "aen_offset": "A+2",
          "direction": "input to CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 1024,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 900,
          "oversized_blocks": 0
        },
        {
          "channel": "printer",
          "ccn_socket": "(3,253)",
          "aen": 253,
          "aen_offset": "A+3",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 1024,
          "allocation_meets_minimum": true,
          "blocks": 1,
          "total_bytes": 72,
          "oversized_blocks": 0
        },
        {
          "channel": "punch",
          "ccn_socket": "(3,255)",
          "aen": 255,
          "aen_offset": "A+5",
          "direction": "output from CCN",
          "lifetime": "open only while the stream is active",
          "block_limit_bytes": 900,
          "minimum_allocation_bytes": 900,
          "declared_allocation_bytes": 1024,
          "allocation_meets_minimum": true,
          "blocks": 0,
          "total_bytes": 0,
          "oversized_blocks": 0
        }
      ],
      "unassigned_aen": 254,
      "unassigned_note": "allocated by the CCN incoming logger as one of the six consecutive aens, but RFC 88 assigns no channel to A+4",
      "marking_bits": 32,
      "marking_multiple_of_8": true,
      "oversized_block_findings": [],
      "under_allocated_channels": [],
      "blocks": 3,
      "total_bytes": 985,
      "clean": true
    }
  ]
}
```

Tests are in model_test.go: the socket table from a non-zero base, A+4 left unassigned, the 900-versus-130 limit per channel class, marking alignment, allocations one byte below each minimum, the highest base aen that still fits, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc88/) is static saved Go output, not a live backend.
