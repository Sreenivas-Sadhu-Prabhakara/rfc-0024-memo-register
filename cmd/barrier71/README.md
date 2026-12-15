# RFC 71: Reallocation in Case of Input Error

Tjaart Schipper of UCLA-CCN wrote this one-page note on 25 September 1970. Reading a message from the IMP can go wrong in a way that leaves the receiving NCP unable to determine the message's length, and with the length unknown the link's flow-control accounting is no longer trustworthy. The note states the protocol the CCN-Host at UCLA would use to resynchronize: if the NCP can find the intended link number it sends a `GVB` with `frac = 0` to the sending host and disregards further incoming messages on that link; when the `RET` has been received, a new `ALL` is sent. The sending host sends the `RET` immediately if it is not waiting for a `RFNM`, and otherwise after the RFNM for the errored message, or for a message following it, has come back. "In this way, the receiving Host will know that the link is clear before it issues a new ALL."

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc71.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc71.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank stream recovery gates; cloud consumer restart barriers; distributed drain-state teaching. Selected: A single-threaded error/RFNM/return/reallocation state gate.

The gate holds one link's recovery state — draining, RFNM outstanding, RET returned — and admits an event only where RFC 71 permits it. An `error` starts the drain, an `rfnm` clears the outstanding acknowledgment, a `ret` is accepted only on a draining link with nothing outstanding, and an `allocate` is accepted only once the RET has returned. An event offered out of order is refused and leaves the state untouched.

## Boundaries and tradeoffs

No wire commands or asynchronous network: nothing is sent and nothing detects an input error, which arrives as a supplied event. This models ordering on a single link only, not flow control: there are no allocation counts, no `frac` values, no message lengths, no IMP and no concurrent links. Educational model, not historical compliance.

Modelling choices added by this version, not the RFC's: the four event names `error`, `rfnm`, `ret` and `allocate`; presenting the recovery as a per-case ordered event sequence; and carrying a set of named cases so the same gate runs over several links at once. The sending host's initial wait for a RFNM is still supplied as input rather than derived, as it was before. A case whose event list is empty or longer than 50 events is rejected on its own row, recorded in that case's `error` field with no state reported, rather than failing the whole report, so a rejected input stays visible on the hosted page. Scenario-level validation (case count 1..20, unique trimmed names of 1..100 bytes) rejects the whole run with a nonzero exit. An event name the gate does not know is refused as a step, like any other out-of-order event, because that is what the preserved logic already did.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/barrier71 < cmd/barrier71/scenario.json
go test -race ./cmd/barrier71
go vet ./cmd/barrier71
go build ./cmd/barrier71
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Error, RFNM, RET, new ALL: the sequence this lab shipped with",
      "initial_outstanding": true,
      "steps": [
        {
          "index": 1,
          "event": "error",
          "draining": true,
          "outstanding": true,
          "returned": false
        },
        {
          "index": 2,
          "event": "rfnm",
          "draining": true,
          "outstanding": false,
          "returned": false
        },
        {
          "index": 3,
          "event": "ret",
          "draining": true,
          "outstanding": false,
          "returned": true
        },
        {
          "index": 4,
          "event": "allocate",
          "draining": false,
          "outstanding": false,
          "returned": false
        }
      ],
      "final": {
        "draining": false,
        "outstanding": false,
        "returned": false
      },
      "reallocated": true,
      "rejected_events": 0
    },
    {
      "name": "Sending host not waiting for a RFNM: the RET goes back at once",
      "initial_outstanding": false,
      "steps": [
        {
          "index": 1,
          "event": "error",
          "draining": true,
          "outstanding": false,
          "returned": false
        },
        {
          "index": 2,
          "event": "ret",
          "draining": true,
          "outstanding": false,
          "returned": true
        },
        {
          "index": 3,
          "event": "allocate",
          "draining": false,
          "outstanding": false,
          "returned": false
        }
      ],
      "final": {
        "draining": false,
        "outstanding": false,
        "returned": false
      },
      "reallocated": true,
      "rejected_events": 0
    },
    {
      "name": "The new ALL is refused until the RET has been received",
      "initial_outstanding": true,
      "steps": [
        {
          "index": 1,
          "event": "error",
          "draining": true,
          "outstanding": true,
          "returned": false
        },
        {
          "index": 2,
          "event": "rfnm",
          "draining": true,
          "outstanding": false,
          "returned": false
        },
        {
          "index": 3,
          "event": "allocate",
          "draining": true,
          "outstanding": false,
          "returned": false,
          "error": "barrier incomplete"
        },
        {
          "index": 4,
          "event": "ret",
          "draining": true,
          "outstanding": false,
          "returned": true
        },
        {
          "index": 5,
          "event": "allocate",
          "draining": false,
          "outstanding": false,
          "returned": false
        }
      ],
      "final": {
        "draining": false,
        "outstanding": false,
        "returned": false
      },
      "reallocated": true,
      "rejected_events": 1
    },
    {
      "name": "Rejected: a case with no events at all",
      "initial_outstanding": false,
      "reallocated": false,
      "rejected_events": 0,
      "error": "no events: a recovery sequence needs at least one event"
    }
  ]
}
```

The first case is the sequence this lab previously hardcoded in `main()` — a link whose sending host was waiting for a RFNM, driven through `error`, `rfnm`, `ret`, `allocate` — now supplied as data. It still ends with draining, outstanding and returned all false, exactly as before.

Tests are in `model_test.go` (the formerly hardcoded sequence pinned step by step, the barrier boundary: the `allocate` refused before the `ret` and admitted after it, the `ret` refused while a RFNM is outstanding, repeated and out-of-order events, an unknown event name, a refused event leaving the state untouched, per-case rejections and their independence, and the scenario rejections: empty case list, far too many cases, blank, whitespace, untrimmed, over-long and duplicate names) and `main_test.go` (the sample scenario's computed values, HTML rendering and escaping, unknown fields, trailing JSON, oversized input, wrong types, positional arguments and output errors).

Regenerate the page with `go run ./cmd/barrier71 -html < cmd/barrier71/scenario.json > docs/rfc71/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc71/) is static saved Go output, not a live backend.
