# RFC 57: Thoughts and Reflections on NWG/RFC #54

Kraley and Newkirk of Harvard wrote on 19 June 1970 to set down ideas that had come up while writing NWG/RFC 54 but were left out of the official protocol proffering as too new or too imprecise. Their central argument is that a real error from a broken NCP and an overflow from exhausted resources are different events and should not share one reply: RFC 54 answered both with `CLS`, so a caller who had merely overtaxed the foreign host was told it had been refused. They propose an eight bit error type field on `ERR` (types 0 through 9), a separate `OVF` command for overflow, and `RST`/`RSR` to re-synchronise after a hard crash.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc57.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc57.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC 54; updated_by: none; obsoletes: none; obsoleted_by: none. An [errata page](https://www.rfc-editor.org/errata/rfc57) is listed; its two entries (1781 and 1782, both editorial and Held for Document Update, for "singify" and "wre") change nothing in this exercise. These are historical documents, not production protocol recommendations, and RFC 57 presents itself as subjects for discussion rather than a specification.

## Applications and exercise

Bank API failure taxonomy; cloud overload handling; distributed recovery dashboards. Selected: Classify protocol failure, capacity exhaustion, policy refusal and success; demonstrate a bounded retry budget.

Each named case supplies three facts about one connection request — whether it was well formed, whether the foreign host had resources for its tables and queues, and whether the process accepted it. The first fact that fails decides the outcome, in that order: `protocol-error`, `resource-overflow`, `refused`, otherwise `accepted`. Only `resource-overflow` is retryable, which is exactly the distinction RFC 57 argues for. A retryable case also carries an attempt number, spent against a budget of seven attempts with doubling delays (1, 2, 4 … 64 units); beyond that the budget is exhausted and no delay is reported.

## Boundaries and tradeoffs

Retryable capacity exhaustion is kept distinct from refusal; the capped exponential delay is a modern educational addition, not specified by this RFC. No payment or connection retry is executed: real retries need idempotency, jitter and an overall deadline. No wire protocol is implemented — no `OVF`, widened `ERR`, `RST` or `RSR` message is encoded, and the note's unresolved question of messages still in flight across a crash is not modelled.

Added in this revision: the single case that used to be hardcoded in `main()` is now data, so the same classification runs over a set of named cases read from stdin. An attempt number outside 0..20 is rejected as invalid input, while an attempt inside that bound but past the budget of seven is reported as the outcome `retry budget exhausted` rather than an error, so the hosted page can show that condition. The attempt is a given, not a counter the lab increments. This is an educational model inspired by a historical document, not standards compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/failure57 < cmd/failure57/scenario.json
go test -race ./cmd/failure57
go vet ./cmd/failure57
go build ./cmd/failure57
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "No room for the tables and queues an RFC needs",
      "valid": true,
      "capacity": false,
      "accepted": true,
      "attempt": 0,
      "kind": "resource-overflow",
      "retry": true,
      "delay_units": 1
    },
    {
      "name": "Broken NCP: an RFC composed of two send sockets",
      "valid": false,
      "capacity": false,
      "accepted": false,
      "attempt": 0,
      "kind": "protocol-error",
      "retry": false
    },
    {
      "name": "The foreign process really did refuse",
      "valid": true,
      "capacity": true,
      "accepted": false,
      "attempt": 0,
      "kind": "refused",
      "retry": false
    },
    {
      "name": "Still overflowing after seven attempts",
      "valid": true,
      "capacity": false,
      "accepted": true,
      "attempt": 7,
      "kind": "resource-overflow",
      "retry": true,
      "note": "retry budget exhausted"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`: classification precedence over all eight input combinations, every decision outcome, retry-budget bounds and exponential delay values, delay rendering for non-retryable and exhausted cases, case independence, input rejection (no cases, too many, blank, untrimmed, overlong or duplicate names, out-of-range attempt), and at harness level the committed scenario's computed values, unknown fields, trailing JSON, oversized input, output write failures and HTML escaping.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc57/) is static saved Go output, not a live backend.
