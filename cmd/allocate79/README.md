# RFC 79: Logger Protocol Error

Edwin W. Meyer, Jr. of MIT Project MAC wrote this short note on 16 November 1970 to alert the network community to a conflict Steve Crocker had asked him to publish: the logger protocol of RFC 66 proposes an ALL (allocate) command immediately after an RTS or STR connection request, while Protocol Document 1 allows ALL only on an open connection. Meyer argued the logger protocol should give way, because not having to handle an ALL before a connection is established is a simplifying restriction an NCP implementation may rely on — the Multics NCP was built that way — and the NCP protocol should not be changed except for critical reasons.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc79.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc79.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 79 refers to RFC 66 (the logger protocol) and to Protocol Document 1 (the official NCP protocol), neither of which is reproduced here. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank payment-gateway state-machine conformance checking; cloud connection-lifecycle trace auditing; networking handshake-ordering education. Selected: Walk named command traces through a connection state machine and report every ALL sent before the connection is open as a Protocol Document 1 violation.

## Boundaries and tradeoffs

The full Protocol Document 1 NCP state machine is NOT implemented — only the subset RFC 79 discusses: RTS, STR, ALL and CLS on a single connection, over the states closed, requested and open. No socket or link numbers, host-host leader formats, INS/INR, ECO, RST, GVB/RET flow control, retransmission, timeouts or duplicate detection. Pairing a request with its complement (STR after RTS, RTS after STR) to reach open, and leaving the state unchanged after a rejected command, are educational conventions. A trace that violates the protocol is a reported result, not an error. Educational model, not historical compliance. Sample traces in `traces.json` can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/allocate79 < cmd/allocate79/traces.json
go test -race ./cmd/allocate79
go vet ./cmd/allocate79
go build ./cmd/allocate79
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "RFC 66 as diagrammed: ALL immediately after the request",
      "ordering": "RFC 66 ordering",
      "steps": [
        {
          "step": 1,
          "command": "RTS",
          "state_before": "closed",
          "state_after": "requested",
          "accepted": true,
          "verdict": "accepted",
          "reason": "RTS requests a connection on a closed connection"
        },
        {
          "step": 2,
          "command": "ALL",
          "state_before": "requested",
          "state_after": "requested",
          "accepted": false,
          "verdict": "rejected",
          "reason": "ALL on a requested connection violates Protocol Document 1, which allows ALL only on an open connection (RFC 79)"
        },
        {
          "step": 3,
          "command": "STR",
          "state_before": "requested",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "STR completes the RTS request; the connection is now open"
        },
        {
          "step": 4,
          "command": "CLS",
          "state_before": "open",
          "state_after": "closed",
          "accepted": true,
          "verdict": "accepted",
          "reason": "CLS closes the open connection"
        }
      ],
      "conforms": false,
      "first_violation_step": 2,
      "accepted_commands": 3,
      "rejected_commands": 1
    },
    {
      "name": "Document 1 ordering: ALL only once open",
      "ordering": "Document 1 ordering",
      "steps": [
        {
          "step": 1,
          "command": "RTS",
          "state_before": "closed",
          "state_after": "requested",
          "accepted": true,
          "verdict": "accepted",
          "reason": "RTS requests a connection on a closed connection"
        },
        {
          "step": 2,
          "command": "STR",
          "state_before": "requested",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "STR completes the RTS request; the connection is now open"
        },
        {
          "step": 3,
          "command": "ALL",
          "state_before": "open",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "ALL allocates on an open connection, as Protocol Document 1 requires"
        },
        {
          "step": 4,
          "command": "ALL",
          "state_before": "open",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "ALL allocates on an open connection, as Protocol Document 1 requires"
        },
        {
          "step": 5,
          "command": "CLS",
          "state_before": "open",
          "state_after": "closed",
          "accepted": true,
          "verdict": "accepted",
          "reason": "CLS closes the open connection"
        }
      ],
      "conforms": true,
      "accepted_commands": 5,
      "rejected_commands": 0
    },
    {
      "name": "Allocate after close",
      "ordering": "other",
      "steps": [
        {
          "step": 1,
          "command": "STR",
          "state_before": "closed",
          "state_after": "requested",
          "accepted": true,
          "verdict": "accepted",
          "reason": "STR requests a connection on a closed connection"
        },
        {
          "step": 2,
          "command": "RTS",
          "state_before": "requested",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "RTS completes the STR request; the connection is now open"
        },
        {
          "step": 3,
          "command": "ALL",
          "state_before": "open",
          "state_after": "open",
          "accepted": true,
          "verdict": "accepted",
          "reason": "ALL allocates on an open connection, as Protocol Document 1 requires"
        },
        {
          "step": 4,
          "command": "CLS",
          "state_before": "open",
          "state_after": "closed",
          "accepted": true,
          "verdict": "accepted",
          "reason": "CLS closes the open connection"
        },
        {
          "step": 5,
          "command": "ALL",
          "state_before": "closed",
          "state_after": "closed",
          "accepted": false,
          "verdict": "rejected",
          "reason": "ALL on a closed connection violates Protocol Document 1, which allows ALL only on an open connection (RFC 79)"
        }
      ],
      "conforms": false,
      "first_violation_step": 5,
      "accepted_commands": 4,
      "rejected_commands": 1
    },
    {
      "name": "Allocate with no connection at all",
      "ordering": "other",
      "steps": [
        {
          "step": 1,
          "command": "ALL",
          "state_before": "closed",
          "state_after": "closed",
          "accepted": false,
          "verdict": "rejected",
          "reason": "ALL on a closed connection violates Protocol Document 1, which allows ALL only on an open connection (RFC 79)"
        },
        {
          "step": 2,
          "command": "CLS",
          "state_before": "closed",
          "state_after": "closed",
          "accepted": false,
          "verdict": "rejected",
          "reason": "CLS on a connection that was never requested"
        }
      ],
      "conforms": false,
      "first_violation_step": 1,
      "accepted_commands": 0,
      "rejected_commands": 2
    }
  ]
}
```

Tests are in model_test.go and exercise valid and invalid decisions, including the RFC 66 ordering being flagged, the corrected ordering passing, ALL after CLS, first-violation indexing and every rejected input. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc79/) is static saved Go output, not a live backend.
