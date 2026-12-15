# RFC 80: Protocols and Data Formats

E. Harslem and J. Heafner of RAND circulated this note on 1 December 1970 to state RAND's attitudes to protocols and data formats. It restates the Initial Connection Protocol of NWG/RFC 66, argues the server process-name field should be a parameter with zero reserved as the logger special case, records a technical error in RFC 66 as diagrammed, proposes a shorter ICP variant that deletes two steps, and then describes RAND's adaptable Form Machine and Protocol Manager work.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc80.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc80.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC66; updated_by: RFC93; obsoletes: none; obsoleted_by: RFC123. No errata URL is listed. **RFC 80 is a superseded historical proposal: it was updated by RFC 93 and then obsoleted by RFC 123.** These are historical documents, not production protocol recommendations.

## Applications and exercise

Handshake conformance testing against a written specification; port-pair and socket-range allocation checks in an address-assignment service; protocol-trace linting in interoperability test suites. Selected: an ICP socket-assignment validator that reads named traces, each giving US, SERV and SS plus the message sequence and the ICP variant it claims to follow, and reports a per-step table with a verdict and reasons.

Checked rules, all drawn from RFC 80's own statements:

- SS must be even, because the serving process sends "exactly an even 32 bit number"; an odd SS is rejected.
- The socket sent and the next higher numbered socket are reserved, so the reserved pairs are (SS, SS + 1) on the server side and (US, US + 1) on the user side. The validator prints both pairs and reports any overlap between the four sockets.
- SERV = 0 is flagged as the logger special case. It is a flag, not a violation: RFC 80's point is that the field should be a parameter.
- The declared variant must match the message sequence present. The restatement is RTS STR ALL SS CLS STR RTS STR RTS; the rfc80-variant deletes restatement steps 3 (ALL) and 4 (SS), leaving RTS STR CLS STR RTS STR RTS, so a variant trace that still carries those messages is rejected.
- No ALL may be sent before the connection is established, which is the technical error RFC 80 reports in RFC 66 as diagrammed and calls inconsistent with Network Document No. 1. The connection is treated as established by the first STR, the one the serving process sends when it accepts the call.

A trace that breaks an ICP rule is a result with violations recorded, not a tool error. Malformed input is an error: no traces, more than 20 traces, a blank or duplicate trace name, an unknown variant name, an empty or over-long message list, an unknown message name (the error lists ALL, CLS, RTS, SS, STR) and a socket value that does not fit an unsigned 32-bit number.

## Boundaries and tradeoffs

The Network Control Program and Network Document No. 1 are not implemented. The data-reconfiguration and Form Machine halves of RFC 80, along with the Protocol Manager and the RFC 42/63 data-format endorsements, are deliberately out of scope. Link numbers, the refusal path, the spurious-call rejection the variant relies on, byte-level message layouts and the 3-octet width of the SERV field are not modelled; sockets are checked only against the 32-bit bound. SS + 1 and US + 1 are computed in 64-bit arithmetic and a socket at the top of the 32-bit range is reported as having no successor rather than wrapping silently. Educational model, not historical compliance. Fixed sample CLI inputs in cmd/icp80/traces.json can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/icp80 < cmd/icp80/traces.json
go test -race ./cmd/icp80
go vet ./cmd/icp80
go build ./cmd/icp80
```

The hosted page is regenerated with `go run ./cmd/icp80 -html < cmd/icp80/traces.json > docs/rfc80/index.html`, which CI re-runs and diffs.

Actual executed Go output of the first command, in full:

```json
{
  "results": [
    {
      "name": "Restatement of RFC 66, call to the logger",
      "variant": "rfc66-restated",
      "us": 256,
      "serv": 0,
      "ss": 1024,
      "user_pair": "256 and 257",
      "server_pair": "1024 and 1025",
      "logger_special_case": true,
      "ss_even": true,
      "expected_sequence": [
        "RTS",
        "STR",
        "ALL",
        "SS",
        "CLS",
        "STR",
        "RTS",
        "STR",
        "RTS"
      ],
      "steps": [
        {
          "position": 1,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": false,
          "note": ""
        },
        {
          "position": 2,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": false,
          "note": "completes the connection to socket 1 in the serving host"
        },
        {
          "position": 3,
          "message": "ALL",
          "meaning": "allocate: grants buffer space on an established connection",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 4,
          "message": "SS",
          "meaning": "the even 32-bit server receive socket, sent as data on link P",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 5,
          "message": "CLS",
          "meaning": "close: releases the link 1 control connection",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 6,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 7,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 8,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 9,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        }
      ],
      "violations": [],
      "verdict": "conforms"
    },
    {
      "name": "RFC 80 variant, named service process",
      "variant": "rfc80-variant",
      "us": 300,
      "serv": 5,
      "ss": 2048,
      "user_pair": "300 and 301",
      "server_pair": "2048 and 2049",
      "logger_special_case": false,
      "ss_even": true,
      "expected_sequence": [
        "RTS",
        "STR",
        "CLS",
        "STR",
        "RTS",
        "STR",
        "RTS"
      ],
      "steps": [
        {
          "position": 1,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": false,
          "note": ""
        },
        {
          "position": 2,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": false,
          "note": "completes the connection to socket 1 in the serving host"
        },
        {
          "position": 3,
          "message": "CLS",
          "meaning": "close: releases the link 1 control connection",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 4,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 5,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 6,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 7,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        }
      ],
      "violations": [],
      "verdict": "conforms"
    },
    {
      "name": "Variant with an odd server socket",
      "variant": "rfc80-variant",
      "us": 300,
      "serv": 5,
      "ss": 2049,
      "user_pair": "300 and 301",
      "server_pair": "2049 and 2050",
      "logger_special_case": false,
      "ss_even": false,
      "expected_sequence": [
        "RTS",
        "STR",
        "CLS",
        "STR",
        "RTS",
        "STR",
        "RTS"
      ],
      "steps": [
        {
          "position": 1,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": false,
          "note": ""
        },
        {
          "position": 2,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": false,
          "note": "completes the connection to socket 1 in the serving host"
        },
        {
          "position": 3,
          "message": "CLS",
          "meaning": "close: releases the link 1 control connection",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 4,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 5,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 6,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 7,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        }
      ],
      "violations": [
        "SS = 2049 is odd; RFC 80 requires exactly an even 32 bit number"
      ],
      "verdict": "rejected"
    },
    {
      "name": "Restatement with ALL before the connection is established",
      "variant": "rfc66-restated",
      "us": 256,
      "serv": 0,
      "ss": 1024,
      "user_pair": "256 and 257",
      "server_pair": "1024 and 1025",
      "logger_special_case": true,
      "ss_even": true,
      "expected_sequence": [
        "RTS",
        "STR",
        "ALL",
        "SS",
        "CLS",
        "STR",
        "RTS",
        "STR",
        "RTS"
      ],
      "steps": [
        {
          "position": 1,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": false,
          "note": ""
        },
        {
          "position": 2,
          "message": "ALL",
          "meaning": "allocate: grants buffer space on an established connection",
          "established_before_message": false,
          "note": "sent before the connection is established"
        },
        {
          "position": 3,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": false,
          "note": "completes the connection to socket 1 in the serving host"
        },
        {
          "position": 4,
          "message": "SS",
          "meaning": "the even 32-bit server receive socket, sent as data on link P",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 5,
          "message": "CLS",
          "meaning": "close: releases the link 1 control connection",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 6,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 7,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 8,
          "message": "STR",
          "meaning": "sender-to-receiver: completes a connection in the other direction",
          "established_before_message": true,
          "note": ""
        },
        {
          "position": 9,
          "message": "RTS",
          "meaning": "request-to-send: calls a remote socket and names the receive link",
          "established_before_message": true,
          "note": ""
        }
      ],
      "violations": [
        "ALL at position 2 is sent before the connection is established, the technical error RFC 80 reports in RFC 66",
        "declared variant rfc66-restated expects RTS STR ALL SS CLS STR RTS STR RTS, trace sends RTS ALL STR SS CLS STR RTS STR RTS"
      ],
      "verdict": "rejected"
    }
  ]
}
```

Tests are in model_test.go and exercise valid and invalid decisions: conforming traces of both variants, an odd SS, SS + 1 and US + 1 at the 32-bit boundary, reserved-pair collisions either side of the boundary, SERV = 0 flagged rather than rejected, a variant trace still carrying the deleted steps, a premature ALL, trace independence, every rejected input above, HTML escaping and output-write failures. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc80/) is static saved Go output, not a live backend.
