# RFC 50: Comments on the Meyer Proposal

Harslem and Heafner of Rand wrote on 30 April 1970 to back Ed Meyer's connection proposal (Note 46) as the most acceptable so far, precisely because it is simple, suffices for most planned uses of the network, and can be extended later. They then answered the seven issues raised in Note 47, holding that the missing features were not worth delaying the specification over.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc50.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc50.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank session scope review; cloud worker identity; distributed task ownership. Selected: Compare user-wide versus instance-specific identity.

Item 3 of the letter is what this lab models. Harslem and Heafner favour a separate sub-field for an instance tag identifier, because the network needs both cases: one where multiple processes of a user should appear indistinguishable, and one where a user owning multiple processes must distinguish among them. Program parts that should not distinguish, they write, should simply ignore the instance tag. They reject Tom's alternative of taking the tag out of the user-number sub-field, since that merely reduces the combined sub-fields from 32 bits to 24 and leaves the problem standing. The lab therefore takes two endpoints, each a user identifier plus an optional instance tag, and reports whether they denote the same identity under user scope (instance tag ignored) and under instance scope (both sub-fields must agree).

## Boundaries and tradeoffs

User scope permits cooperating instances to share identity; instance scope isolates them but requires lifecycle management of each tag. The comparison authenticates neither identity: it decides only whether two already-trusted identifiers denote the same thing. A missing instance tag is rejected rather than treated as a wildcard or an empty match, and a rejection is recorded per case so the report still renders the cases around it. Identifiers are compared as exact byte strings, with no normalisation, case folding or hierarchy. Scopes are evaluated in the order given and a case stops at its first rejected scope, so earlier verdicts in that case are still reported and later ones are absent rather than guessed. This is an educational model inspired by a historical document, not the NCP sub-field layout, a socket-numbering scheme, standards compliance, or a production identity or authorization recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/identity50 < cmd/identity50/scenario.json
go test -race ./cmd/identity50
go vet ./cmd/identity50
go build ./cmd/identity50
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "One user, two worker instances",
      "a": {
        "user": "alice",
        "instance": "worker-1"
      },
      "b": {
        "user": "alice",
        "instance": "worker-2"
      },
      "verdicts": [
        {
          "scope": "user",
          "match": true
        },
        {
          "scope": "instance",
          "match": false
        }
      ]
    },
    {
      "name": "The same worker instance twice",
      "a": {
        "user": "alice",
        "instance": "worker-1"
      },
      "b": {
        "user": "alice",
        "instance": "worker-1"
      },
      "verdicts": [
        {
          "scope": "user",
          "match": true
        },
        {
          "scope": "instance",
          "match": true
        }
      ]
    },
    {
      "name": "Two users that reused one instance tag",
      "a": {
        "user": "alice",
        "instance": "worker-1"
      },
      "b": {
        "user": "bob",
        "instance": "worker-1"
      },
      "verdicts": [
        {
          "scope": "user",
          "match": false
        },
        {
          "scope": "instance",
          "match": false
        }
      ]
    },
    {
      "name": "Rejected: instance scope asked of an untagged endpoint",
      "a": {
        "user": "alice",
        "instance": "worker-1"
      },
      "b": {
        "user": "alice",
        "instance": ""
      },
      "verdicts": [
        {
          "scope": "user",
          "match": true
        }
      ],
      "error": "scope \"instance\": instance required"
    }
  ]
}
```

Input is one JSON object holding 1..20 named cases, each with endpoints `a` and `b` and 1..2 distinct scopes. Unknown fields, trailing JSON, input over 64 KiB, an empty or oversized case list, a blank, untrimmed, overlong or duplicate case name, a missing, duplicated or oversized scope list, and sub-fields over 100 bytes are all rejected with a nonzero exit. Tests are table-driven in `model_test.go` (both scopes, cross-user mismatch, missing instance, unknown scope, blank user, case independence and every validation rejection) and `main_test.go` (CLI decoding, pinned sample results, HTML escaping and output errors).

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc50/) is static saved Go output, not a live backend.
