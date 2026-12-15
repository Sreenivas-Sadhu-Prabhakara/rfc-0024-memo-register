# RFC 56: Third Level Protocol: Logger Protocol

Belove and Black of Harvard, with Flegel and Farquar of Utah, described in June 1970 how a user's teletype should reach a foreign monitor. Four programs do the work in two male/female pairs: a send-logger and a receive-logger set the connection up, then a sender and a receiver carry the traffic and the loggers drop out of the picture. The note is explicit that it describes functional characteristics rather than design, because the implementation is highly installation-dependent.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc56.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc56.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations, and UNKNOWN is not a standards-track or current deployment status.

## Applications and exercise

Bank sandbox session bootstrap visualization; cloud control-plane to data-plane handoff; distributed duplex handshake teaching. Selected: Generate a symbolic bootstrap, callback and forward-link lifecycle for even receive sockets.

The receive-logger is user zero at every host and always listens to socket zero. To open a session the send-logger pulls an unused pair of sockets `2N` and `2N+1` from its free pool and connects from `2N+1` to user 0, socket 0 at the foreign host. The receive-logger accepts that bootstrap link if it has a slot for the foreign teletype and immediately closes it, so links from other sources can still be initiated; refusing it is how a full host says no, although the note warns the close may have come from the NCP rather than the logger. The receive-logger then pulls its own pair `2M` and `2M+1` and connects from `2M+1` to `2N`, whose identity it learned when its listen was answered. The send-logger, which has been listening on `2N`, accepts and connects from `2N+1` to `2M`; the receive-logger accepts that too. Two simplex links now form one full duplex connection, the loggers activate the sender and receiver handlers, and when the user escapes back to his own monitor the sender closes both links.

This lab takes the even half of each pair, `2N` and `2M`, and renders that lifecycle with the socket numbers filled in, so the endpoint named at each stage can be checked against the note's own twelve-step outline.

## Boundaries and tradeoffs

A deterministic symbolic trace with no network, shell, credentials, authentication or terminal handler. It is unsuitable as a remote-login system. Socket-pair allocation and failure recovery remain outside scope, as do the note's other topics: 128-character USASCII as the network standard code, `<INT>` and break-character mapping, per-site command message chunking, buffering in the receiver, and local echo with foreign echo suppressed. Nothing is connected, listened to or closed.

Two modelling choices were made when the formerly hardcoded single pairing became supplied input. First, only the even socket of each pair is given and the odd initiating socket is derived as `2N+1`, which is what makes an odd or zero input a rejection rather than a renumbering. Second, an illegal pairing is reported against its own case and does not fail the run, so the report can show a rejection beside the traces; a malformed scenario, by contrast, is rejected outright. The accepted-versus-rejected boundary is unchanged from the earlier version of this lab.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/logger56 < cmd/logger56/scenario.json
go test -race ./cmd/logger56
go vet ./cmd/logger56
go build ./cmd/logger56
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Send-logger pair 2/3 calls receive-logger pair 4/5",
      "send_socket": 2,
      "receive_socket": 4,
      "steps": [
        {
          "number": 1,
          "action": "bootstrap 3 -\u003e remote:0"
        },
        {
          "number": 2,
          "action": "accept then close bootstrap"
        },
        {
          "number": 3,
          "action": "callback 5 -\u003e local:2"
        },
        {
          "number": 4,
          "action": "forward 3 -\u003e remote:4"
        },
        {
          "number": 5,
          "action": "activate handlers"
        },
        {
          "number": 6,
          "action": "close both data links"
        }
      ]
    },
    {
      "name": "A second user on the same host takes the next free pair",
      "send_socket": 100,
      "receive_socket": 256,
      "steps": [
        {
          "number": 1,
          "action": "bootstrap 101 -\u003e remote:0"
        },
        {
          "number": 2,
          "action": "accept then close bootstrap"
        },
        {
          "number": 3,
          "action": "callback 257 -\u003e local:100"
        },
        {
          "number": 4,
          "action": "forward 101 -\u003e remote:256"
        },
        {
          "number": 5,
          "action": "activate handlers"
        },
        {
          "number": 6,
          "action": "close both data links"
        }
      ]
    },
    {
      "name": "Rejected: the send-logger offered the odd half of its pair",
      "send_socket": 3,
      "receive_socket": 4,
      "steps": [],
      "error": "send socket 2N=3 and receive socket 2M=4 must both be even and greater than zero; socket zero is the receive-logger's own well-known socket"
    },
    {
      "name": "Rejected: socket zero is the receive-logger's own listening socket",
      "send_socket": 2,
      "receive_socket": 0,
      "steps": [],
      "error": "send socket 2N=2 and receive socket 2M=0 must both be even and greater than zero; socket zero is the receive-logger's own well-known socket"
    }
  ]
}
```

## Input and validation

One JSON object holding 1 to 20 cases. Each case needs a unique name of 1 to 100 bytes with no leading or trailing space, plus `send_socket` and `receive_socket`, the even sockets `2N` and `2M` (omitted values default to zero and are therefore rejected). Total input no larger than 64 KiB. Unknown fields, trailing JSON, negative sockets and oversized input exit nonzero. A case whose sockets are illegal still produces a report and exits zero, with the reason recorded against that case.

Tests cover the formerly hardcoded pairing stage by stage, the smallest legal pairing, wide socket numbers, the largest even sockets, every odd and zero rejection on both sides, per-case rejection without affecting neighbouring cases, twenty cases accepted, and the scenario rejections: no cases, an empty list, twenty-one cases, blank, whitespace-only, untrimmed and overlong names, and duplicate names. Harness tests cover the committed sample in both JSON and HTML, HTML escaping of case names, malformed input, a positional argument and output write failures.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc56/) is static saved Go output, not a live Go backend or an interactive execution service. Regenerate it with:

```sh
go run ./cmd/logger56 -html < cmd/logger56/scenario.json > docs/rfc56/index.html
```
