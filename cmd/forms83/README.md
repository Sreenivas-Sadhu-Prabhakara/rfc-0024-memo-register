# RFC 83: Language-machine for data reconfiguration

Anderson, Harslem and Heafner at RAND circulated this on 18 December 1970, following on from RFC 80. Where RFC 80 sketched a compiler/executor Form Machine for reconfiguring data between RAND consoles and UCLA's 360/91, RFC 83 proposes a syntax-driven interpreter instead: a grammar that is an ordered set of replacement rules, plus a control algorithm for choosing among them. The authors close by asking for comments, since "language design is not our forte".

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc83.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc83.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 83 follows on from RFC 80 but carries no formal relationship to it in the metadata. These are historical documents, not production protocol recommendations.

## Applications and exercise

Rule-ordering semantics in term-rewrite engines; data-format conversion between fixed-field records; priority-ordered pattern dispatch in protocol state machines. Selected: implement the Form Machine's control algorithm, where a successful rule returns control to the highest-priority rule and a failing rule drops exactly one priority level, until the lowest-priority rule fails or the output area fills.

## Boundaries and tradeoffs

A term here is a data type from {D,O,X,A,E,B} plus a replication count, optionally pinned to a quoted literal and optionally named; a right-hand-side term is a literal or a label referring to a named left-hand-side term. Not implemented, from term formats 1 to 3: value expressions, the `v()` value operator and the `L()` length operator, the `#` arbitrary-replication terminal, separate length expressions (replication count doubles as the field length), arithmetic expressions in any field, programming variables with their connectives `{<-, =, !=, >=, <=, <, >}` and the inter-rule and intra-rule binding they enable, and type conversion on emission, so an `A` term copied into an `E` field is carried through unchanged. Units are one character each rather than the RFC's bit widths (D 1 bit, O 3, X 4, A 8, E 8, B 1), so no bit-level packing happens. The RFC's truncation-padding scheme is reduced to right-truncation when an emission overruns the output area.

The step-limit guard of 200 applications is our addition and is not in RFC 83: a rule whose left-hand side is empty succeeds forever without consuming input, and the RFC defines no bound. Hitting it is reported as a termination reason. Form failure is not an error: it is RFC 83's normal outcome, reported in the output with exit status zero. Input is validated to be legal for at least one data type the form's rules match, which is this model's convention, not the RFC's. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/forms83 < cmd/forms83/forms.json
go test -race ./cmd/forms83
go vet ./cmd/forms83
go build ./cmd/forms83
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Literal insertion until the lowest rule fails",
      "input": "ABCDEF",
      "input_length": 6,
      "output_size": 20,
      "step_limit": 200,
      "rules": [
        {
          "index": 1,
          "text": "a(A:2) -\u003e (a),(A'-':1)"
        }
      ],
      "steps": [
        {
          "step": 1,
          "rule": 1,
          "input_position_before": 0,
          "verdict": "succeeded",
          "consumed": 2,
          "emitted": 3
        },
        {
          "step": 2,
          "rule": 1,
          "input_position_before": 2,
          "verdict": "succeeded",
          "consumed": 2,
          "emitted": 3
        },
        {
          "step": 3,
          "rule": 1,
          "input_position_before": 4,
          "verdict": "succeeded",
          "consumed": 2,
          "emitted": 3
        },
        {
          "step": 4,
          "rule": 1,
          "input_position_before": 6,
          "verdict": "failed",
          "reason": "term 1 needs 2 A unit(s), only 0 remain",
          "consumed": 0,
          "emitted": 0
        }
      ],
      "output": "AB-CD-EF-",
      "termination": "the rule of lowest priority failed, so the form fails",
      "successful_applications": 3,
      "failed_applications": 1,
      "input_consumed": 6,
      "output_emitted": 9,
      "input_remaining": 0,
      "output_remaining": 11
    },
    {
      "name": "Priority returns to R1 after every success",
      "input": "FxFy",
      "input_length": 4,
      "output_size": 16,
      "step_limit": 200,
      "rules": [
        {
          "index": 1,
          "text": "(X'F':1) -\u003e (A'!':1)"
        },
        {
          "index": 2,
          "text": "a(A:1) -\u003e (a)"
        }
      ],
      "steps": [
        {
          "step": 1,
          "rule": 1,
          "input_position_before": 0,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 1
        },
        {
          "step": 2,
          "rule": 1,
          "input_position_before": 1,
          "verdict": "failed",
          "reason": "term 1: \"x\" is not valid X data",
          "consumed": 0,
          "emitted": 0
        },
        {
          "step": 3,
          "rule": 2,
          "input_position_before": 1,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 1
        },
        {
          "step": 4,
          "rule": 1,
          "input_position_before": 2,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 1
        },
        {
          "step": 5,
          "rule": 1,
          "input_position_before": 3,
          "verdict": "failed",
          "reason": "term 1: \"y\" is not valid X data",
          "consumed": 0,
          "emitted": 0
        },
        {
          "step": 6,
          "rule": 2,
          "input_position_before": 3,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 1
        },
        {
          "step": 7,
          "rule": 1,
          "input_position_before": 4,
          "verdict": "failed",
          "reason": "term 1 needs 1 X unit(s), only 0 remain",
          "consumed": 0,
          "emitted": 0
        },
        {
          "step": 8,
          "rule": 2,
          "input_position_before": 4,
          "verdict": "failed",
          "reason": "term 1 needs 1 A unit(s), only 0 remain",
          "consumed": 0,
          "emitted": 0
        }
      ],
      "output": "!x!y",
      "termination": "the rule of lowest priority failed, so the form fails",
      "successful_applications": 4,
      "failed_applications": 4,
      "input_consumed": 4,
      "output_emitted": 4,
      "input_remaining": 0,
      "output_remaining": 12
    },
    {
      "name": "A rule fills the output area",
      "input": "abcd",
      "input_length": 4,
      "output_size": 5,
      "step_limit": 200,
      "rules": [
        {
          "index": 1,
          "text": "a(A:1) -\u003e (a),(a)"
        }
      ],
      "steps": [
        {
          "step": 1,
          "rule": 1,
          "input_position_before": 0,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 2
        },
        {
          "step": 2,
          "rule": 1,
          "input_position_before": 1,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 2
        },
        {
          "step": 3,
          "rule": 1,
          "input_position_before": 2,
          "verdict": "succeeded",
          "consumed": 1,
          "emitted": 1,
          "truncated": true
        }
      ],
      "output": "aabbc",
      "termination": "a rule filled the output string, so application terminates",
      "successful_applications": 3,
      "failed_applications": 0,
      "input_consumed": 3,
      "output_emitted": 5,
      "input_remaining": 1,
      "output_remaining": 0
    },
    {
      "name": "Deletion discards a binary prefix",
      "input": "1010FF",
      "input_length": 6,
      "output_size": 12,
      "step_limit": 200,
      "rules": [
        {
          "index": 1,
          "text": "(B:3),a(X:2) -\u003e (a)"
        }
      ],
      "steps": [
        {
          "step": 1,
          "rule": 1,
          "input_position_before": 0,
          "verdict": "succeeded",
          "consumed": 5,
          "emitted": 2
        },
        {
          "step": 2,
          "rule": 1,
          "input_position_before": 5,
          "verdict": "failed",
          "reason": "term 1 needs 3 B unit(s), only 1 remain",
          "consumed": 0,
          "emitted": 0
        }
      ],
      "output": "0F",
      "termination": "the rule of lowest priority failed, so the form fails",
      "successful_applications": 1,
      "failed_applications": 1,
      "input_consumed": 5,
      "output_emitted": 2,
      "input_remaining": 1,
      "output_remaining": 10
    }
  ]
}
```

Regenerate the page with `go run ./cmd/forms83 -html < cmd/forms83/forms.json > docs/rfc83/index.html`; CI checks the committed page still matches. Tests are in model_test.go and cover the return to highest priority after a success, the single-level drop after a failure, termination on the lowest-priority rule failing, insufficient input failing a rule with no partial emission, output fill terminating application, the step guard firing, and every rejection.

[Hosted report](https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register) is static saved Go output, not a live backend.
