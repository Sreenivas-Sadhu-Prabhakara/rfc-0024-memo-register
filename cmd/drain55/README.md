# RFC 55: A Prototypical Implementation of the NCP

Newkirk, Kraley, Postel and Crocker wrote this note on 19 June 1970, after some weeks of concentrated effort trying to specify a prototypical NCP in an Algol-like language and abandoning it because the code was becoming unreadable. What they published instead is prose, tables and state diagrams, offered as a demonstration of how an NCP might be implemented rather than as a required design. Its section VII gives each socket a ten-state machine, and section VI.3 states the send side's closing rule: on a `CLOSE` system call the NCP must accept immediately, but may not send out a `CLS` command until all the data in the local buffers has been passed to the foreign host, so it is necessary to test for both `buffer-empty` and `RFNM-received` first.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc55.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc55.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations, and RFC 55 presents itself as one example implementation among many possible ones.

## Applications and exercise

Bank stream graceful shutdown; cloud worker draining; connection lifecycle observability. Selected: Evaluate the sender close gate: DATA-WAIT versus CLS-WAIT.

Given a send-side socket at the moment its local user calls `CLOSE`, the gate returns state (8) **DATA-WAIT** when the local send buffer is not empty or the RFNM for the last data message is still outstanding, and state (7) **CLS-WAIT** when both tests already hold, so the CLS can go out at once and only the acknowledging CLS remains to be waited for.

## Boundaries and tradeoffs

The gate is a useful invariant, not the ten-state NCP machine. It does not transmit CLS, await its acknowledgment, model receiver closure, or implement RFNM. It also does not model the RFNM-WAIT state (9) that a CLS arriving during DATA-WAIT leads to. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

Modelling choices added by this version: the scenario carries a set of named cases so the same gate runs over several sockets at once, and each case is one socket observed at a single instant rather than a connection followed over time. A queued-message count is an abstract message count with no size or timing attached. A negative count is rejected per case, and recorded in that case's `error` field with its state left unset, rather than failing the whole report, so a rejected input is visible on the hosted page alongside the accepted ones. Scenario-level validation (case count 1..20, unique trimmed names of 1..100 bytes) rejects the whole run with a nonzero exit.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/drain55 < cmd/drain55/scenario.json
go test -race ./cmd/drain55
go vet ./cmd/drain55
go build ./cmd/drain55
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Buffer empty, RFNM for the last data message outstanding",
      "queued": 0,
      "outstanding": true,
      "state": "DATA-WAIT",
      "cls_may_issue": false,
      "reason": "RFNM-received fails: the RFNM for the last data message is outstanding, so the CLS is withheld"
    },
    {
      "name": "Buffer empty and last RFNM received: CLS may be issued",
      "queued": 0,
      "outstanding": false,
      "state": "CLS-WAIT",
      "cls_may_issue": true,
      "reason": "buffer-empty and RFNM-received both hold, so the CLS is sent at once"
    },
    {
      "name": "Data still in the local send buffer, last RFNM received",
      "queued": 3,
      "outstanding": false,
      "state": "DATA-WAIT",
      "cls_may_issue": false,
      "reason": "buffer-empty fails: 3 message(s) still in the local send buffer, so the CLS is withheld"
    },
    {
      "name": "Rejected: a negative queued-message count",
      "queued": -1,
      "outstanding": false,
      "cls_may_issue": false,
      "reason": "rejected before the gate was evaluated",
      "error": "a socket cannot hold -1 queued messages: negative queue"
    }
  ]
}
```

Tests are in `model_test.go` (every combination of queued data and outstanding RFNM, the reason text, per-case independence, and the scenario rejections: empty case list, far too many cases, blank, whitespace, untrimmed, over-long and duplicate names) and `main_test.go` (the sample scenario's computed values, HTML rendering and escaping, unknown fields, trailing JSON, oversized input, wrong types and output errors).

Regenerate the page with `go run ./cmd/drain55 -html < cmd/drain55/scenario.json > docs/rfc55/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc55/) is static saved Go output, not a live backend.
