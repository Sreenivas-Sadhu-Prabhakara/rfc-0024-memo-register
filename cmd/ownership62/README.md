# RFC 62: A System for Interprocess Communication in a Resource Sharing Computer Network

D. C. Walden of BBN wrote this on 3 August 1970, having spent two years helping build an actual network and then setting out how he thought an ideal one should work. The note's own header says it supersedes NWG/RFC 61, the first version of the same study; this is the revision. It proposes a network-wide system for resource sharing in which every resource is reached by talking to a process, so the fundamental problem becomes interprocess communication.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc62.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc62.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: RFC 61; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations. This repository's lab for the obsoleted RFC 61 is `cmd/rendezvous61`.

## Applications and exercise

Bank worker ownership handoff; cloud resource lease teaching; distributed stale-owner rejection. Selected: Transfer symbolic ownership using actor and generation checks.

RFC 62 builds communication out of *ports*: a process does a SEND from one port and a RECEIVE into another, and a connection exists once a SEND port and a RECEIVE port are matched. Walden separates two acts that look alike. Passing a port *number* only tells another process which port to name. Passing the *port* moves the right to use it, and of that he writes that it is crucial that, once a process transfers a port to some other process, the first process no longer use the port. His worked example is a teletype whose SEND port stays in the scanner-process while the RECEIVE port travels from the logger-process to an executive-process, safe only while the numbers reach one copy of the executive at a time. He suggests a protected object system of capabilities, with exactly one capability for a port in existence at any moment, as one mechanism that would enforce the rule, and observes that without such a mechanism a port moves implicitly whenever processes merely use it at disjoint times.

This lab computes that single-holder rule. Each named case starts a port held by a named process at a generation number and makes an ordered series of handoff attempts. An attempt is accepted only when the acting process is the current holder and names the generation the port actually stands at; the port then moves and the generation advances by one. A process that has already given the port away, a generation the port has left behind, a missing actor or receiver, or an exhausted counter is refused, and the port is left exactly as it was.

## Boundaries and tradeoffs

Generation counters are a modern educational addition, not something RFC 62 specifies. No distributed consensus, durable fencing, authenticated capabilities or full IPC implementation: there are no SEND or RECEIVE system calls, no rendezvous of SEND and RECEIVE ports, no messages, no process-driven flow control or mobility, no well-known permanent ports and no RECEIVE ANY. Single-threaded model only, and an educational exercise rather than historical standards compliance.

Two modelling choices were added in this upgrade. The single case this lab used to hardcode inside `main()` is now data: a run carries several named cases read from stdin, each with its own port and its own ordered attempts, scheduled independently. A case whose own fields the validation refuses is reported in place, as an `error` on that case, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, over-long or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page. A refused handoff is not such a rejection: it is the exercise's own answer, recorded as a row with `accepted` false.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/ownership62 < cmd/ownership62/scenario.json
go test -race ./cmd/ownership62
go vet ./cmd/ownership62
go build ./cmd/ownership62
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The lab's original fixed example: worker-a hands the port to worker-b",
      "initial_owner": "worker-a",
      "initial_generation": 0,
      "steps": [
        {
          "attempt": 1,
          "actor": "worker-a",
          "next": "worker-b",
          "generation": 0,
          "accepted": true,
          "reason": "\"worker-a\" held the port at generation 0, so it passes to \"worker-b\"",
          "owner_after": "worker-b",
          "generation_after": 1
        }
      ],
      "accepted": 1,
      "refused": 0,
      "final_owner": "worker-b",
      "final_generation": 1
    },
    {
      "name": "A teletype RECEIVE port travels, and the previous holder tries to use it again",
      "initial_owner": "logger-process",
      "initial_generation": 0,
      "steps": [
        {
          "attempt": 1,
          "actor": "logger-process",
          "next": "executive-process",
          "generation": 0,
          "accepted": true,
          "reason": "\"logger-process\" held the port at generation 0, so it passes to \"executive-process\"",
          "owner_after": "executive-process",
          "generation_after": 1
        },
        {
          "attempt": 2,
          "actor": "logger-process",
          "next": "fortran-process",
          "generation": 1,
          "accepted": false,
          "reason": "stale or unauthorized handoff: \"logger-process\" does not hold the port, \"executive-process\" does",
          "owner_after": "executive-process",
          "generation_after": 1
        },
        {
          "attempt": 3,
          "actor": "executive-process",
          "next": "fortran-process",
          "generation": 1,
          "accepted": true,
          "reason": "\"executive-process\" held the port at generation 1, so it passes to \"fortran-process\"",
          "owner_after": "fortran-process",
          "generation_after": 2
        },
        {
          "attempt": 4,
          "actor": "fortran-process",
          "next": "executive-process",
          "generation": 1,
          "accepted": false,
          "reason": "stale or unauthorized handoff: generation 1 is stale, the port stands at generation 2",
          "owner_after": "fortran-process",
          "generation_after": 2
        },
        {
          "attempt": 5,
          "actor": "fortran-process",
          "next": "",
          "generation": 2,
          "accepted": false,
          "reason": "stale or unauthorized handoff: the attempt names no receiving process",
          "owner_after": "fortran-process",
          "generation_after": 2
        }
      ],
      "accepted": 2,
      "refused": 3,
      "final_owner": "fortran-process",
      "final_generation": 2
    },
    {
      "name": "A port whose generation counter is exhausted cannot move again",
      "initial_owner": "scanner-process",
      "initial_generation": 18446744073709551615,
      "steps": [
        {
          "attempt": 1,
          "actor": "scanner-process",
          "next": "logger-process",
          "generation": 18446744073709551615,
          "accepted": false,
          "reason": "stale or unauthorized handoff: the generation counter is exhausted and cannot advance",
          "owner_after": "scanner-process",
          "generation_after": 18446744073709551615
        }
      ],
      "accepted": 0,
      "refused": 1,
      "final_owner": "scanner-process",
      "final_generation": 18446744073709551615
    },
    {
      "name": "Rejected: a port that starts out held by nobody",
      "initial_owner": "",
      "initial_generation": 0,
      "steps": [],
      "accepted": 0,
      "refused": 0,
      "final_owner": "",
      "final_generation": 0,
      "error": "a port must start out held by some process, but the owner is blank"
    }
  ]
}
```

Tests are in `model_test.go` and cover accepted transfers, the stale actor and stale generation refusals the original tests exercised, unchanged state on every refusal, the exhausted counter, case independence, the case-level rejections (blank or over-long owner, no handoffs, too many handoffs, over-long process names) and the envelope rejections. `main_test.go` keeps the harness tests: the committed sample's computed values, HTML escaping, and the invalid invocations. A test named for the original fixed example pins that `worker-a` handing the port to `worker-b` at generation 0 still yields `worker-b` at generation 1, as the hardcoded version printed.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc62/) is static saved Go output, not a live backend.
