# RFC 53: An Official Protocol Mechanism

Crocker wrote on 9 June 1970 that during the Spring Joint Computer Conference in Atlantic City he, Larry Roberts, Barry Wessler, Cordell Green and Jon Postel had agreed rules for establishing and modifying an official Host-Host protocol. Proposals would be distributed as NWG/RFCs with a cutoff date; after the cutoff, either the community had substantially accepted the proposal or substantial criticism had been generated, in which case the process stopped; an accepted proposal went to the ARPA office for Barry Wessler's approval, and only then was the new protocol sent out. This is governance rather than a wire protocol.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc53.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc53.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations, and UNKNOWN is not a standards-track or current deployment status.

## Applications and exercise

Bank API change review; cloud architecture decision tracking; distributed schema migration approvals. Selected: Evaluate a review gate from a cutoff and explicit acceptance/approval inputs.

The gate reports one of five stages. `review` means the clock has not passed the cutoff, so comment is still open (item 3). `stopped` means substantial criticism was generated, so the process stops and the official protocol is unchanged (item 4). `undecided` means the cutoff passed without substantial acceptance, so neither branch of item 4 has been reached. `awaiting-authority` means the community accepted the proposal and it was forwarded, but the ARPA office has not approved it (item 5). `publish` means it was approved, so the new protocol is sent out (item 6).

## Boundaries and tradeoffs

Boolean acceptance and criticism are supplied by a reviewer; the tool cannot measure community consensus, count responses or weigh them. Integer time has no timezone or calendar interpretation; the clock and the cutoff are plain integers in the same unspecified unit. At the exact cutoff review remains open, because the document says "after the cutoff date". A negative clock reading or cutoff is rejected rather than guessed at.

Modelling choices added in this upgrade: the single case that used to be hardcoded in `main()` is now one named case among several read from stdin, so the hosted page can be pinned by CI. A negative time is reported per case as an `error` field with no outcome, rather than failing the whole run, so a rejected case still appears in the report alongside the valid ones. Structural problems with the input &mdash; no cases, more than fifty, or a blank, untrimmed, oversized or duplicate case name &mdash; reject the whole scenario with a nonzero exit. This is an educational model inspired by a historical document, not standards compliance or a production change-management recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/review53 < cmd/review53/scenario.json
go test -race ./cmd/review53
go vet ./cmd/review53
go build ./cmd/review53
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Approved after the cutoff, so the new protocol is sent out",
      "now": 11,
      "deadline": 10,
      "criticism": false,
      "accepted": true,
      "approved": true,
      "outcome": "publish"
    },
    {
      "name": "At the exact cutoff, comment is still open",
      "now": 10,
      "deadline": 10,
      "criticism": false,
      "accepted": true,
      "approved": true,
      "outcome": "review"
    },
    {
      "name": "Accepted by the community, not yet approved by the ARPA office",
      "now": 11,
      "deadline": 10,
      "criticism": false,
      "accepted": true,
      "approved": false,
      "outcome": "awaiting-authority"
    },
    {
      "name": "Rejected: a negative clock reading",
      "now": -1,
      "deadline": 10,
      "criticism": false,
      "accepted": false,
      "approved": false,
      "error": "invalid time: now and deadline must not be negative"
    }
  ]
}
```

Tests are in model_test.go and cover all five outcomes, the cutoff boundary, criticism outranking a missing approval, a negative clock and a negative cutoff, the empty and oversized case lists, blank, whitespace-only, untrimmed, oversized and duplicate names, the maximum case count, the committed sample's concrete values, HTML rendering and escaping, unknown fields, trailing JSON, oversized input, non-integer times, output write failures and an unexpected argument.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc53/) is static saved Go output, not a live backend.
