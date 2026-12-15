# RFC 75: Network Meeting

Crocker wrote on 14 October 1970, from UCLA, to announce a Network Working Group meeting. Taking advantage of the FJCC in Houston, he scheduled it for 8:00 p.m. on Monday 16 November 1970 in room Astro VII of the Astroworld Hotel, to discuss several topics related to the practical use of the network, and listed four he had in mind. Attendees were invited to raise other topics, and he expected the meeting to spawn smaller subsidiary meetings during the FJCC. Prospective attendees were asked to notify his secretary so the room could be sized; unexpected attendees were invited anyway. Administrative coordination of this kind sat alongside the protocol notes and supported practical network use.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc75.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc75.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank architecture review agendas; cloud platform readiness workshops; distributed service governance. Selected: Audit a fictional agenda for those four topic categories.

RFC 75 names four topics: `(a)` accounting mechanisms, `(b)` documentation distribution, `(c)` person-to-person message sending and message storing, and `(d)` access to systems by foreign users. Because the notice then invites attendees to raise other topics, the four are a floor rather than a closed list. This lab audits a proposed agenda against that floor. For each named agenda it reports which of the four are covered, which are missing, and which further topics were raised. Missing topics are listed in the order the notice gives them.

## Boundaries and tradeoffs

This is an administrative checklist, not a protocol implementation. RFC 75 specifies no formats, no messages and no behaviour to implement, so there is nothing here to be compliant with: it is a modern checklist inspired by a meeting notice, not mandatory RFC policy. Additional topics are allowed and reported separately; empty and duplicate topic labels are refused. Educational model, not historical compliance.

Several modelling choices in this lab are mine rather than the RFC's. The four short topic keys (`accounting`, `documentation`, `messaging`, `access`) are my handles for items the notice states only in prose; matching is by exact key, so the lab cannot tell that two differently worded entries mean the same subject, and it does not judge whether a listed topic was actually discussed. The `(a)`-`(d)` labels are the notice's own. The limits of 100 topics per agenda and 100 bytes per topic are mine, as input bounds.

Two further choices came with this upgrade. The formerly hardcoded input now arrives as data: a run carries up to twenty named cases, so one report can compare agendas, and each case is audited independently. An agenda the validation refuses is reported in place, as an `error` on that case, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page.

The audit is pure and clock-free. The meeting's date and time are quoted from the notice as text and are never compared against the system clock, so the committed sample and the hosted page cannot drift with time.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/agenda75 < cmd/agenda75/scenario.json
go test -race ./cmd/agenda75
go vet ./cmd/agenda75
go build ./cmd/agenda75
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The formerly hardcoded agenda: only the notice's first two topics",
      "topics": [
        "accounting",
        "documentation"
      ],
      "coverage": [
        {
          "label": "a",
          "topic": "accounting",
          "description": "accounting mechanisms",
          "covered": true
        },
        {
          "label": "b",
          "topic": "documentation",
          "description": "documentation distribution",
          "covered": true
        },
        {
          "label": "c",
          "topic": "messaging",
          "description": "person-to-person message sending and message storing",
          "covered": false
        },
        {
          "label": "d",
          "topic": "access",
          "description": "access to systems by foreign users",
          "covered": false
        }
      ],
      "missing": [
        "messaging",
        "access"
      ],
      "extra": []
    },
    {
      "name": "All four topics, plus one raised from the floor as the notice invites",
      "topics": [
        "accounting",
        "documentation",
        "messaging",
        "access",
        "subsidiary meetings during the FJCC"
      ],
      "coverage": [
        {
          "label": "a",
          "topic": "accounting",
          "description": "accounting mechanisms",
          "covered": true
        },
        {
          "label": "b",
          "topic": "documentation",
          "description": "documentation distribution",
          "covered": true
        },
        {
          "label": "c",
          "topic": "messaging",
          "description": "person-to-person message sending and message storing",
          "covered": true
        },
        {
          "label": "d",
          "topic": "access",
          "description": "access to systems by foreign users",
          "covered": true
        }
      ],
      "missing": [],
      "extra": [
        "subsidiary meetings during the FJCC"
      ]
    },
    {
      "name": "An empty agenda omits every topic the notice names",
      "topics": [],
      "coverage": [
        {
          "label": "a",
          "topic": "accounting",
          "description": "accounting mechanisms",
          "covered": false
        },
        {
          "label": "b",
          "topic": "documentation",
          "description": "documentation distribution",
          "covered": false
        },
        {
          "label": "c",
          "topic": "messaging",
          "description": "person-to-person message sending and message storing",
          "covered": false
        },
        {
          "label": "d",
          "topic": "access",
          "description": "access to systems by foreign users",
          "covered": false
        }
      ],
      "missing": [
        "accounting",
        "documentation",
        "messaging",
        "access"
      ],
      "extra": []
    },
    {
      "name": "Rejected: documentation distribution is listed twice",
      "topics": [
        "documentation",
        "messaging",
        "documentation"
      ],
      "coverage": [],
      "missing": [],
      "extra": [],
      "error": "empty or duplicate topic"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. `TestFormerlyHardcodedCase` pins the input that used to be compiled into `main()`, checking both `missing()` directly and the same input supplied through the new `Scenario`. The model tests also cover an empty agenda, all four topics covered, extra topics raised beyond the four, an extra topic that does not substitute for a missing one, gap ordering, case independence, and every rejection the pre-upgrade test covered: duplicate topic and empty topic, plus the new topic-count and topic-length bounds with their accepted boundaries. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc75/) is static saved Go output, not a live backend.
