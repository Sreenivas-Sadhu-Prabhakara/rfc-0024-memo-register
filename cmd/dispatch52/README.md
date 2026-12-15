# RFC 52: Updated Distribution List

Postel and Crocker revised the June 1970 distribution list on 1 July 1970. The note is a list of people: eighteen named recipients, the rule that one copy only will be sent from the author's site to each of them, then the most current addresses the authors held, with a request to correct them as necessary. Keeping one authoritative list, current because its readers corrected it, addressed a real coordination cost of early network development.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc52.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc52.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC 69; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents and not production protocol recommendations; UNKNOWN is neither a standards-track status nor a current deployment recommendation.

## Applications and exercise

Bank change-notice reconciliation; cloud release distribution audit; incident bulletin delivery audit. Selected: Reconcile a fictional recipient roster with recorded deliveries.

Each case supplies a roster of recipients who should each receive exactly one copy, and the identifiers a delivery log actually recorded. The audit reports every roster recipient whose recorded count is not one, and every delivered identifier that was never on the roster. Findings are sorted, so output is stable regardless of input order.

## Boundaries and tradeoffs

An offline audit can find missing, duplicate and unexpected records but cannot prove receipt and sends no notifications. Recipients are fictional team identifiers rather than the historical names and contact details in the document, so the lab carries no personal data. An educational model inspired by a historical note, not standards compliance or a production protocol recommendation.

Modelling choices added by this upgrade: a roster entry that is blank or repeated is rejected for the whole run rather than audited, because "one copy only" has no meaning for a list that names someone twice; delivery logs may be empty, since an audit of a bulletin nobody delivered is a useful result; and identifiers are compared as exact byte strings, with no case folding, aliasing or address normalisation. Bounds are 1..20 cases, 1..200 roster entries and at most 1000 deliveries per case, identifiers and case names 1..100 bytes with no leading or trailing space, and 64 KiB of input in total.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/dispatch52 < cmd/dispatch52/scenario.json
go test -race ./cmd/dispatch52
go vet ./cmd/dispatch52
go build ./cmd/dispatch52
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Release notice to the API and cloud teams",
      "roster": [
        "api",
        "cloud"
      ],
      "deliveries": [
        "api",
        "api",
        "extra"
      ],
      "expected": 2,
      "recorded": 3,
      "findings": [
        "api: expected 1, got 2",
        "cloud: expected 1, got 0",
        "extra: unexpected"
      ],
      "reconciled": false
    },
    {
      "name": "Incident bulletin reconciled exactly, out of order",
      "roster": [
        "api",
        "cloud",
        "ledger"
      ],
      "deliveries": [
        "cloud",
        "ledger",
        "api"
      ],
      "expected": 3,
      "recorded": 3,
      "findings": [],
      "reconciled": true
    },
    {
      "name": "Courier log missed two recipients and triple-logged another",
      "roster": [
        "api",
        "cloud",
        "ledger",
        "treasury"
      ],
      "deliveries": [
        "api",
        "api",
        "api",
        "ledger",
        "mailroom"
      ],
      "expected": 4,
      "recorded": 5,
      "findings": [
        "api: expected 1, got 3",
        "cloud: expected 1, got 0",
        "mailroom: unexpected",
        "treasury: expected 1, got 0"
      ],
      "reconciled": false
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They cover missing, duplicate and unexpected deliveries, exact sets in and out of roster order, an empty delivery log, case independence, the maximum roster and delivery counts, every input-validation rejection including a duplicate roster entry, and CLI concerns: the committed sample, the HTML report, HTML escaping, unknown fields, trailing JSON, oversized input, output write failures and unexpected arguments.

The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc52/) is static saved Go output, not a live backend. Run the CLI for custom input.
