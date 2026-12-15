# RFC 68: Comments on Memory Allocation Control Commands: CEASE, ALL, GVB, RET, and RFNM

Michel Elie wrote from UCLA on 31 August 1970 that the protocol's buffer allocation scheme was "rather complicated because it necessitates two parallel mechanisms", and that it was not obvious both were necessary. His objection was aimed at the Request for Next Message: the RFNM is returned by the receiving Imp once the message has been reconstituted and its first packet handed to the host, so nothing guarantees the host accepted the whole message correctly. Elie proposed that the acknowledgment be initiated by the receiving host instead, in the forms ACK (CONTINUE), ACK (CEASE) and NAK (REPEAT), folding memory allocation into end-to-end receipt and leaving the user process to see only a varying transmission speed.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc68.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc68.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank receipt-versus-commit teaching; cloud ingest backpressure; distributed retry inspection. Selected: One outstanding symbolic message, cease/continue and a three-attempt session budget.

The lab is the state machine for a single connection carrying one outstanding symbolic message. It tracks whether a message is retained awaiting an acknowledgment, whether the connection is paused, and how many send attempts the session has spent. Five events drive it, each standing for one of Elie's forms: `send` transmits and retains a message, `continue` is ACK (CONTINUE), `cease` is ACK (CEASE), `repeat` is NAK (REPEAT), and `timeout` is the no-reply case the note says also initiates repetition. A named sequence is replayed against a fresh connection and each step reports whether the machine accepted the event and, when it refused, why.

## Boundaries and tradeoffs

No payload retention, checksum, duplicate suppression, real retransmission or payment commit. That last gap matters, because the check sum is half of Elie's argument: he cites DELO 69 for adding error detection redundancy and warns that an undetected altered bit could have important consequences if the text updates a centralized data base. This machine models the acknowledgment control flow, not the detection that would justify a REPEAT. One connection, one outstanding message, no RESUME command, no Imp, no link blocking and no parallel allocation mechanism to compare against. Educational model, not historical compliance.

The three-attempt budget is a modern choice of ours, not RFC 68's: the note sets no retry limit and says only that repetition is initiated on a NAK or on no reply. Two further modelling choices were added in this upgrade, and they are also ours rather than the RFC's. A run now carries several named cases, each replayed against its own fresh connection, so one report can compare sequences. A case the tracer refuses is reported in place, as an `error` on that case, rather than failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, over-long or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page. Note the difference between the two kinds of refusal: an event the machine models but will not accept in the current state, such as a send while paused, is a legitimate protocol outcome and is recorded step by step; an event name the machine does not model at all stops the case before it runs.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/receipt68 < cmd/receipt68/scenario.json
go test -race ./cmd/receipt68
go vet ./cmd/receipt68
go build ./cmd/receipt68
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The sequence this lab shipped with: send, NAK (REPEAT), ACK (CEASE)",
      "events": [
        "send",
        "repeat",
        "cease"
      ],
      "steps": [
        {
          "step": 1,
          "event": "send",
          "label": "message sent",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 1
        },
        {
          "step": 2,
          "event": "repeat",
          "label": "NAK (REPEAT)",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 2
        },
        {
          "step": 3,
          "event": "cease",
          "label": "ACK (CEASE)",
          "accepted": true,
          "pending": false,
          "paused": true,
          "attempts": 2
        }
      ],
      "accepted": 3,
      "refused": 0,
      "final": {
        "pending": false,
        "paused": true,
        "attempts": 2
      }
    },
    {
      "name": "CEASE is the WABT: a paused connection refuses a send until CONTINUE",
      "events": [
        "send",
        "cease",
        "send",
        "continue",
        "send"
      ],
      "steps": [
        {
          "step": 1,
          "event": "send",
          "label": "message sent",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 1
        },
        {
          "step": 2,
          "event": "cease",
          "label": "ACK (CEASE)",
          "accepted": true,
          "pending": false,
          "paused": true,
          "attempts": 1
        },
        {
          "step": 3,
          "event": "send",
          "label": "message sent",
          "accepted": false,
          "refusal": "cannot send",
          "pending": false,
          "paused": true,
          "attempts": 1
        },
        {
          "step": 4,
          "event": "continue",
          "label": "ACK (CONTINUE)",
          "accepted": true,
          "pending": false,
          "paused": false,
          "attempts": 1
        },
        {
          "step": 5,
          "event": "send",
          "label": "message sent",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 2
        }
      ],
      "accepted": 4,
      "refused": 1,
      "final": {
        "pending": true,
        "paused": false,
        "attempts": 2
      }
    },
    {
      "name": "No reply, then a NAK, then the retry budget is spent",
      "events": [
        "send",
        "timeout",
        "repeat",
        "timeout",
        "continue"
      ],
      "steps": [
        {
          "step": 1,
          "event": "send",
          "label": "message sent",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 1
        },
        {
          "step": 2,
          "event": "timeout",
          "label": "no reply",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 2
        },
        {
          "step": 3,
          "event": "repeat",
          "label": "NAK (REPEAT)",
          "accepted": true,
          "pending": true,
          "paused": false,
          "attempts": 3
        },
        {
          "step": 4,
          "event": "timeout",
          "label": "no reply",
          "accepted": false,
          "refusal": "retry budget exhausted",
          "pending": true,
          "paused": false,
          "attempts": 3
        },
        {
          "step": 5,
          "event": "continue",
          "label": "ACK (CONTINUE)",
          "accepted": true,
          "pending": false,
          "paused": false,
          "attempts": 3
        }
      ],
      "accepted": 4,
      "refused": 1,
      "final": {
        "pending": false,
        "paused": false,
        "attempts": 3
      }
    },
    {
      "name": "Rejected: RESUME, which RFC 68 names but this lab does not model",
      "events": [
        "send",
        "cease",
        "resume"
      ],
      "steps": [],
      "accepted": 0,
      "refused": 0,
      "final": {
        "pending": false,
        "paused": false,
        "attempts": 0
      },
      "error": "the case was not run: step 3 names \"resume\", which is not one of the five events this lab models"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. A test named for it pins the sequence `main()` used to hold in source, `send, repeat, cease`, which still ends with no message retained, the connection paused and two attempts spent. The rest cover pause and resume through CONTINUE, a send refused while paused, budget exhaustion by repeats and by sends, every refusal the pre-upgrade tests covered (an unexpected acknowledgment, a repeat or timeout with nothing retained, an unknown event name), that a refused event leaves the state untouched, case independence, the event limit and its boundary, and the scenario-envelope rejections. Harness tests pin the committed sample's computed values, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc68/) is static saved Go output, not a live backend.
