# RFC 69: Distribution List Change for MIT

A. K. Bhushan wrote one paragraph from M.I.T. on 22 September 1970: delete my name from your distribution list, add Mr. Albert Vezza's, and here is his address at Project MAC. The note changes no protocol. It changes who receives the mail, which in 1970 was how the network's working documents reached the people building it, and its header records that it updates RFC 52, the standing distribution list Postel and Crocker had revised that July.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc69.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc69.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC 52; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank change-notice rosters; cloud on-call contact lists; distributed documentation delivery. Selected: Replace one fictional recipient while preserving roster order and the caller input.

Each case supplies a roster, the entry to delete and the entry to add, and the lab performs that single edit. The replacement lands exactly where the deleted entry was, so every other position is unchanged, and the roster handed in is copied rather than written to. An edit the note's one-for-one wording cannot describe is refused instead of guessed at: a name that is not on the list (`missing old entry`), a name the list holds twice (`duplicate old entry`), a replacement already on the list (`replacement already exists`), or a blank name, or the same name, on both sides (`invalid replacement`).

## Boundaries and tradeoffs

No historical contacts are used and no messages are sent: rosters are fictional team identifiers, so the lab carries no personal data, and it has no mail transport, no acknowledgement that a holder applied the change, and no record of when a roster was last correct. Missing, duplicate or already-present replacement entries fail. Educational model, not historical compliance.

Modelling choices added by this upgrade, mine rather than the RFC's: the formerly hardcoded sample is now data in `scenario.json`, so the hosted page can be regenerated from committed input instead of from source; a scenario envelope that is malformed fails the whole run, while a per-case refusal is recorded in that case's `error` field so the committed sample can show a rejection without the generator exiting nonzero; entries are compared as exact byte strings, with no case folding, nickname matching or address normalisation; and the bounds are 1..20 cases, 1..200 roster entries, case names and roster entries 1..100 bytes with no leading or trailing space, and 64 KiB of input in total. A roster that repeats an entry is accepted by those bounds on purpose, because RFC 69's own ambiguity rule is what should reject it.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/roster69 < cmd/roster69/scenario.json
go test -race ./cmd/roster69
go vet ./cmd/roster69
go build ./cmd/roster69
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The original sample: team-a leaves the list, team-c takes its place",
      "roster": [
        "team-a",
        "team-b"
      ],
      "delete": "team-a",
      "add": "team-c",
      "size": 2,
      "updated": [
        "team-c",
        "team-b"
      ]
    },
    {
      "name": "A replacement in the middle leaves every other position alone",
      "roster": [
        "ops-east",
        "ops-west",
        "records",
        "audit",
        "billing"
      ],
      "delete": "records",
      "add": "records-archive",
      "size": 5,
      "updated": [
        "ops-east",
        "ops-west",
        "records-archive",
        "audit",
        "billing"
      ]
    },
    {
      "name": "Refused: the name to add is already a recipient",
      "roster": [
        "ops-east",
        "ops-west",
        "audit"
      ],
      "delete": "ops-east",
      "add": "audit",
      "size": 3,
      "updated": [],
      "error": "replacement already exists"
    },
    {
      "name": "Refused: the list names the departing recipient twice",
      "roster": [
        "team-a",
        "team-b",
        "team-a"
      ],
      "delete": "team-a",
      "add": "team-c",
      "size": 3,
      "updated": [],
      "error": "duplicate old entry"
    }
  ]
}
```

Regenerate the hosted page with `go run ./cmd/roster69 -html < cmd/roster69/scenario.json > docs/rfc69/index.html`; CI checks that the committed page still matches.

Tests are in `model_test.go` and cover the original hardcoded sample, replacement at the first, middle and last position, order preservation, the caller's roster left unmutated, every refusal the pre-upgrade tests covered, roster and case-name bounds, and case independence. `main_test.go` covers the CLI: the committed sample, unknown fields, trailing JSON, oversized input, HTML escaping and output errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc69/) is static saved Go output, not a live backend.
