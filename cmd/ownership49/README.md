# RFC 49: Conversations with S. Crocker (UCLA)

Edwin W. Meyer, Jr. of MIT Project MAC wrote up two telephone conversations he and Thomas P. Skinner had with Steve Crocker at UCLA on 21 and 23 April 1970, reviewing the host-host protocol proposal of RFC 46. The note is a record of an argument in progress: dynamic reconnection deferred for lack of consensus, support for the INT interrupt command, disagreement over an instance tag in the socket identifier, agreement that the NCP should impose no structure on transmitted data, and a long exchange about how a user should log in to a foreign host. In the course of objecting to a login scheme that would have let a logger process borrow a user's own sockets, Meyer states one point as a law rather than a proposal.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc49.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc49.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank tenant ownership exercises; cloud resource policy review; process-to-connection ownership experiments. Selected: Compare supplied actor and owner labels for four operations.

RFC 49 item 7(e) reads: "I think that it should be a basic protocol law that NO PROCESS WHATSOEVER may request or accept connections or transmit or receive data over a socket having a user code not its own." Those four acts are the lab's four operations, `connect`, `accept`, `send` and `receive`. Meyer reaches the rule from a concrete attack: if a logger must be reached over sockets 0 and 1 belonging to the user being logged in, a malicious process can issue simultaneous requests, tie up those sockets, and be interrogated in a real user's place. The check is therefore the whole policy: the actor's user code must equal the socket's owner, for every one of the four operations, with no operation treated more leniently than another.

## Boundaries and tradeoffs

Labels are caller supplied and unauthenticated; a matching pair proves only that two strings are equal. Equality illustrates a policy only; it provides no authentication, no authorization service, and no historical NCP implementation. RFC 49 attaches two exceptions to its law, an NCP process that has responsibility for the transmission and a privileged process closing or rejecting a connection between a foreign process and another local process; neither is modelled, so both are reported as denied, and the sample scenario shows that boundary rather than hiding it. Comparison is exact and byte-wise, so case and surrounding whitespace distinguish labels. A request with a missing label or an operation outside the four is reported as rejected on its own row instead of aborting the run, which keeps a rejection visible on the hosted page. This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/ownership49 < cmd/ownership49/scenario.json
go test -race ./cmd/ownership49
go vet ./cmd/ownership49
go build ./cmd/ownership49
```

Actual executed Go output:

```json
{
  "cases": [
    {
      "name": "A process using a socket with its own user code",
      "results": [
        {
          "actor": "alice",
          "owner": "alice",
          "operation": "connect",
          "allowed": true,
          "reason": "matching owner"
        },
        {
          "actor": "alice",
          "owner": "alice",
          "operation": "accept",
          "allowed": true,
          "reason": "matching owner"
        },
        {
          "actor": "alice",
          "owner": "alice",
          "operation": "send",
          "allowed": true,
          "reason": "matching owner"
        },
        {
          "actor": "alice",
          "owner": "alice",
          "operation": "receive",
          "allowed": true,
          "reason": "matching owner"
        }
      ],
      "allowed": 4,
      "denied": 0,
      "rejected": 0
    },
    {
      "name": "The masquerade RFC 49 calls a dangerous security breach",
      "results": [
        {
          "actor": "bob",
          "owner": "alice",
          "operation": "connect",
          "allowed": false,
          "reason": "owner mismatch"
        },
        {
          "actor": "bob",
          "owner": "alice",
          "operation": "accept",
          "allowed": false,
          "reason": "owner mismatch"
        },
        {
          "actor": "bob",
          "owner": "alice",
          "operation": "send",
          "allowed": false,
          "reason": "owner mismatch"
        },
        {
          "actor": "bob",
          "owner": "alice",
          "operation": "receive",
          "allowed": false,
          "reason": "owner mismatch"
        }
      ],
      "allowed": 0,
      "denied": 4,
      "rejected": 0
    },
    {
      "name": "Unmodelled: the NCP and privileged-process exceptions are denied too",
      "results": [
        {
          "actor": "ncp",
          "owner": "alice",
          "operation": "send",
          "allowed": false,
          "reason": "owner mismatch"
        },
        {
          "actor": "privileged",
          "owner": "alice",
          "operation": "accept",
          "allowed": false,
          "reason": "owner mismatch"
        }
      ],
      "allowed": 0,
      "denied": 2,
      "rejected": 0
    },
    {
      "name": "Rejected: a missing label and an operation outside the four",
      "results": [
        {
          "actor": "",
          "owner": "alice",
          "operation": "send",
          "allowed": false,
          "reason": "rejected before the ownership check",
          "error": "actor and owner required"
        },
        {
          "actor": "alice",
          "owner": "",
          "operation": "send",
          "allowed": false,
          "reason": "rejected before the ownership check",
          "error": "actor and owner required"
        },
        {
          "actor": "alice",
          "owner": "alice",
          "operation": "close",
          "allowed": false,
          "reason": "rejected before the ownership check",
          "error": "unsupported operation"
        }
      ],
      "allowed": 0,
      "denied": 0,
      "rejected": 3
    }
  ]
}
```

Tests are in model_test.go and main_test.go. They cover matching and mismatching owners across all four operations, case and whitespace sensitivity, every rejection the old lab rejected (missing actor, missing owner, unsupported operation) now asserted by message, mixed-verdict counters, case independence and ordering, the scenario bounds, the committed sample's per-case counts, HTML escaping, and the CLI's refusal of unknown fields, trailing JSON, oversized input, a positional argument and the lab's own earlier flat-object input shape.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc49/) is static saved Go output, not a live backend.
