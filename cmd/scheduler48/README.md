# RFC 48: A Possible Protocol Plateau

Postel and Crocker wrote on 21 April 1970 to report back from the network meeting of 17 March. The note states preferences on the modifications suggested from all quarters, then sketches a Network Control Program as five component programs over three associative tables, a link assignment table and a handful of queues and buffers. The authors call the design illustrative and say each site will vary it to meet its needs.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc48.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc48.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations, and RFC 48 presents its own NCP design as illustrative rather than settled.

## Applications and exercise

Bank API control-work queues; cloud worker scheduling; network output arbitration. Selected: Stable host/control/regular priority for a finite, all-ready-at-zero batch.

Section IV names the fourth component program the Output Scheduler. Three classes of message are sent to the Imp, each waiting in its own queue: Host-to-Imp messages in `HIQ`, control messages in the Output Control Command Queue `OCCQ`, and regular messages in the Output Regular Message Queue `ORMQ`. Postel and Crocker write that a priority should be imposed among these classes, in that order, and that the Output Scheduler selects the highest priority message and gives it to the Output Handler. This lab reports, for each named batch of already-queued messages, the order the scheduler would emit them: every host message, then every control message, then the regular ones, and inside each class the order they arrived. Each dispatched message carries its RFC 48 queue and its position in the offered batch, so the reader can see which messages the priority rule moved.

## Boundaries and tradeoffs

Priority is simple and predictable but can starve low-priority work under continuous arrivals; this finite model has no arrival clock, per-host fairness, or NCP wire format. It implements none of the rest of the note: no rendezvous table, no link assignment, no flow control, no Input Interpreter and no System Call Interpreter. Messages are opaque identifiers with a class, not Imp messages with headers or lengths.

Two modelling choices were added in this upgrade. A run now carries several named cases so one report can compare batches, and each case is scheduled independently, so the same message identifier may appear in more than one case. A batch the validation refuses is reported in place, as an `error` on that case, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/scheduler48 < cmd/scheduler48/scenario.json
go test -race ./cmd/scheduler48
go vet ./cmd/scheduler48
go build ./cmd/scheduler48
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Interleaved arrivals, priority restores the RFC 48 ordering",
      "offered": 5,
      "host": 1,
      "control": 2,
      "regular": 2,
      "reordered": 3,
      "dispatched": [
        {
          "order": 1,
          "id": "h1",
          "class": "host",
          "queue": "HIQ",
          "arrival": 3
        },
        {
          "order": 2,
          "id": "c1",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 2
        },
        {
          "order": 3,
          "id": "c2",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 4
        },
        {
          "order": 4,
          "id": "r1",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 1
        },
        {
          "order": 5,
          "id": "r2",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 5
        }
      ]
    },
    {
      "name": "A Host-to-Imp message that arrived last still leaves first",
      "offered": 4,
      "host": 1,
      "control": 1,
      "regular": 2,
      "reordered": 4,
      "dispatched": [
        {
          "order": 1,
          "id": "imp-nop",
          "class": "host",
          "queue": "HIQ",
          "arrival": 4
        },
        {
          "order": 2,
          "id": "rfc-to-socket-9",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 1
        },
        {
          "order": 3,
          "id": "text-block-1",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 2
        },
        {
          "order": 4,
          "id": "text-block-2",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 3
        }
      ]
    },
    {
      "name": "Control work pushes a long regular batch to the back",
      "offered": 8,
      "host": 0,
      "control": 3,
      "regular": 5,
      "reordered": 8,
      "dispatched": [
        {
          "order": 1,
          "id": "ctl-close",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 4
        },
        {
          "order": 2,
          "id": "ctl-init",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 6
        },
        {
          "order": 3,
          "id": "ctl-listen",
          "class": "control",
          "queue": "OCCQ",
          "arrival": 8
        },
        {
          "order": 4,
          "id": "text-1",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 1
        },
        {
          "order": 5,
          "id": "text-2",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 2
        },
        {
          "order": 6,
          "id": "text-3",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 3
        },
        {
          "order": 7,
          "id": "text-4",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 5
        },
        {
          "order": 8,
          "id": "text-5",
          "class": "regular",
          "queue": "ORMQ",
          "arrival": 7
        }
      ]
    },
    {
      "name": "Rejected: a message class RFC 48 does not define",
      "offered": 3,
      "host": 1,
      "control": 0,
      "regular": 1,
      "reordered": 0,
      "dispatched": [],
      "error": "unknown class"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They cover priority across all three classes, FIFO within a class, a batch already in priority order, a single-class batch, an empty batch, case independence, and every rejection the pre-upgrade tests covered: unknown class, empty identifier, duplicate identifier, and more than 1000 messages, plus the 1000-message boundary. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc48/) is static saved Go output, not a live backend.
