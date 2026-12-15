# RFC 61: Note on Interprocess Communication in a Resource Sharing Computer Network

Dave Walden circulated this on 17 July 1970 as "a draft of a study I am still working on", explicitly not an official BBN position on Host protocol. It argues that resource sharing between autonomous computers is at bottom a problem of interprocess communication, and builds a design in which a process reaches the outside world only through numbered ports, with matched SEND/RECEIVE pairs and a distributed rendezvous rather than permanent host-to-host connections. Walden replaced it the following month.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc61.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc61.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: RFC 62. No errata page is listed. These are historical documents, not production protocol recommendations, and RFC 61 in particular is superseded: it was obsoleted by RFC 62.

## Applications and exercise

Bank request/response matching; cloud job rendezvous; distributed message admission. Selected: Allow a copied payload only when nonempty sender and receiver port pairs agree.

A *port* in RFC 61 is "a particular data path to or from a process", identified by a unique number. Two processes communicate by naming the same two port numbers from opposite ends: process A executes a `RECEIVE` at port N from port M, process B executes a `SEND` to port N from port M, and "the monitor matches up the port numbers and transfers the message from process B to process A". Nothing moves until both halves are present, which is where the design gets its flow control. In the distributed form, unmatched halves wait in a rendezvous table at a rendezvous site, and "a matching SEND/RECEIVE pair is cleared from the table as soon as the match takes place". This lab computes that single matching decision: for each named case it takes the port pair the SEND names, the port pair the RECEIVE names, and a payload, and reports whether the monitor finds a rendezvous and hands a copy of the message across. A pair with a missing port number never matches, even when both operations name the identical pair, because an absent port is not a port whose number happens to be blank.

## Boundaries and tradeoffs

This is the matching predicate and the copy, nothing more. There is no pending rendezvous table held across cases, no `RECEIVE ANY` or `SEND FROM ANY`, no timeout for an unmatched half, no table-overflow notification, no restart locations, no site parameter or remote rendezvous site, no `UNIQUE` number allocation, and no protection or capability mechanism. Nothing blocks and nothing is routed. A modelling choice this upgrade added: a run now carries several named cases, each evaluated independently, and ports are opaque bounded identifiers (at most 64 characters, no whitespace, payload at most 4096 bytes) rather than the unique numbers the note assumes. A case whose fields fail that validation is reported in place, as an `error` on that case, so the committed sample can show a rejection on the hosted page; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. An educational exercise on a superseded 1970 proposal, not historical standards compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/rendezvous61 < cmd/rendezvous61/scenario.json
go test -race ./cmd/rendezvous61
go vet ./cmd/rendezvous61
go build ./cmd/rendezvous61
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The original fixed example: both operations name the same pair",
      "sender": {
        "send_port": "s",
        "receive_port": "r"
      },
      "receiver": {
        "send_port": "s",
        "receive_port": "r"
      },
      "payload": "ok",
      "payload_bytes": 2,
      "matched": true,
      "delivered": "ok",
      "reason": "both operations name port \"r\" from port \"s\", so the monitor matches them up and transfers the message"
    },
    {
      "name": "The scanner sends to a port the logger is not awaiting",
      "sender": {
        "send_port": "scanner-out-41",
        "receive_port": "logger-in-17"
      },
      "receiver": {
        "send_port": "scanner-out-41",
        "receive_port": "exec-in-23"
      },
      "payload": "LOGIN",
      "payload_bytes": 5,
      "matched": false,
      "reason": "the SEND is to port \"logger-in-17\" but the RECEIVE is pending at port \"exec-in-23\", so the entries stay unmatched in the rendezvous table"
    },
    {
      "name": "A port with no number is not a port, even on both sides",
      "sender": {
        "send_port": "",
        "receive_port": "file-system-in-9"
      },
      "receiver": {
        "send_port": "",
        "receive_port": "file-system-in-9"
      },
      "payload": "OPEN F001",
      "payload_bytes": 9,
      "matched": false,
      "reason": "the SEND does not name both port numbers, so there is nothing for the monitor to match"
    },
    {
      "name": "Rejected: a port identifier that is not a single token",
      "sender": {
        "send_port": "port 12",
        "receive_port": "port-13"
      },
      "receiver": {
        "send_port": "port 12",
        "receive_port": "port-13"
      },
      "payload": "RUN FORTRAN",
      "payload_bytes": 11,
      "matched": false,
      "reason": "rejected before the rendezvous was evaluated",
      "error": "the SEND from-port \"port 12\" contains whitespace, so it is not one port identifier"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. `TestOriginalFixedExample` pins the input this lab used to hardcode inside `main()` — the pair `s`/`r` on both sides carrying `ok` — and asserts it still delivers `ok` when supplied through the new scenario input. The rest cover every case the pre-upgrade tests covered (matching pairs, a mismatched pair, and empty identities) plus a mismatch in each port position, a missing port number on an otherwise identical pair, an empty payload, that the delivered payload does not alias the sender's buffer, the per-case field rejections and their accepted boundaries, and case independence. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc61/) is static saved Go output, not a live backend.
