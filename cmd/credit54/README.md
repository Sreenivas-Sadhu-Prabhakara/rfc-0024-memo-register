# RFC 54: An Official Protocol Proffering

Crocker, Postel, Newkirk and Kraley submitted this note on 18 June 1970 as the protocol they intended to become the initial official host-to-host protocol, inviting criticism until 13 July. It draws a line between network-wide issues, which it says are only message formats and restrictions on message content, and local matters such as the Network Control Program and system calls. Its one substantive change from the protocol already agreed upon was flow control: the receiving host allocates buffer space per connection and advertises it in bits with the `ALL <link> <space>` command, and the sending host keeps a counter it must not overspend.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc54.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc54.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC 57; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations, and RFC 54 was itself circulated for criticism rather than as a settled specification.

## Applications and exercise

Bank stream backpressure; cloud ingestion budget experiments; distributed receiver capacity simulation. Selected: Model additive bit credit and guarded sends.

The counter is initialized to zero, increased by control commands sent from the receiving host, and decremented by the text length of any message sent over the connection. The sending host is prohibited from sending text longer than the value of the counter, so the counter never goes below zero. This lab replays an ordered list of `grant` and `send` operations against such a counter and reports, step by step, the counter before and after, whether the operation was accepted or refused, and the per-case totals. Refusing instead of wrapping is the whole point of the exercise: a send larger than the counter is rejected and the counter is left untouched, and so is an allocation that would carry the counter past its ceiling.

All arithmetic is unsigned 64 bit integer arithmetic. Nothing is accumulated in binary floating point, and the report contains no floating point fields. Every case satisfies `allocated = sent + credit remaining`, because a refused operation changes nothing.

## Boundaries and tradeoffs

Credit prevents modeled overcommit but may reserve unused capacity; RFC 54 says so itself, noting the receiver is not permitted to depend on average buffer usage and that worst case is always assumed. This arithmetic exercise does not implement wire encoding, the 40 bit polarized sockets, link assignment, `STR`/`RTS` connection setup, `CLS` teardown, `INR`/`INS` interrupts, `ECO`/`ERP` echo tests, `ERR` reporting, or the IMP's RFNM gating between successive messages. The adaptive allocation RFC 54 says it examined but did not adopt is also out of scope.

Two modelling choices were made in this upgrade. First, bits are abstract text lengths with no message framing, and each case runs an independent counter that starts at zero, matching the note's initialization rule; there is no way to seed a counter mid-connection. Second, RFC 54's own `<space>` field is a 32 bit unsigned integer, whereas this model keeps a 64 bit counter so that the saturation guard at the top of the range stays observable in the sample input. That is a deliberate departure from the wire format in favour of showing the guard.

This is an educational model inspired by a historical document, not standards compliance and not a production flow-control recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/credit54 < cmd/credit54/scenario.json
go test -race ./cmd/credit54
go vet ./cmd/credit54
go build ./cmd/credit54
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Receiver allocates 128 bits, sender spends 96",
      "steps": [
        {
          "index": 1,
          "kind": "grant",
          "bits": 128,
          "credit_before": 0,
          "credit_after": 128
        },
        {
          "index": 2,
          "kind": "send",
          "bits": 96,
          "credit_before": 128,
          "credit_after": 32
        }
      ],
      "allocated": 128,
      "sent": 96,
      "refused": 0,
      "credit_remaining": 32
    },
    {
      "name": "Nothing may be sent before an allocation arrives",
      "steps": [
        {
          "index": 1,
          "kind": "send",
          "bits": 1,
          "credit_before": 0,
          "credit_after": 0,
          "refused": "insufficient credit"
        },
        {
          "index": 2,
          "kind": "grant",
          "bits": 128,
          "credit_before": 0,
          "credit_after": 128
        },
        {
          "index": 3,
          "kind": "send",
          "bits": 129,
          "credit_before": 128,
          "credit_after": 128,
          "refused": "insufficient credit"
        },
        {
          "index": 4,
          "kind": "send",
          "bits": 128,
          "credit_before": 128,
          "credit_after": 0
        }
      ],
      "allocated": 128,
      "sent": 128,
      "refused": 2,
      "credit_remaining": 0
    },
    {
      "name": "Allocation refused at the 64 bit counter ceiling",
      "steps": [
        {
          "index": 1,
          "kind": "grant",
          "bits": 18446744073709551615,
          "credit_before": 0,
          "credit_after": 18446744073709551615
        },
        {
          "index": 2,
          "kind": "grant",
          "bits": 1,
          "credit_before": 18446744073709551615,
          "credit_after": 18446744073709551615,
          "refused": "overflow"
        },
        {
          "index": 3,
          "kind": "send",
          "bits": 18446744073709551615,
          "credit_before": 18446744073709551615,
          "credit_after": 0
        }
      ],
      "allocated": 18446744073709551615,
      "sent": 18446744073709551615,
      "refused": 1,
      "credit_remaining": 0
    }
  ]
}
```

## Input and validation

One JSON object holding 1..20 named cases, each with 1..200 operations. Case names must be unique, trimmed and 1..100 bytes. Each operation's `kind` is `grant` or `send`, and `bits` is an unsigned 64 bit integer (omitted defaults to zero). Unknown fields, trailing JSON, negative counts, unknown operation kinds and input larger than 64 KiB all exit nonzero. A case whose operations are refused is still a valid case: it reports the refusals and exits zero.

Tests are in `model_test.go` and cover every case the earlier single-case test covered (a send before any grant, exact depletion, an over-credit send leaving the counter unchanged, and a grant overflow leaving the counter unchanged), plus zero-bit operations, case independence, the conservation identity, twelve validation rejections, JSON and HTML rendering, HTML escaping, output write errors and argument handling.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc54/) is static saved Go output, not a live backend.
