# RFC 87: Topic for Discussion at the Next Network Working Group Meeting

A. Vezza of Project MAC wrote one page on 12 January 1971 asking the Network Working Group to spend part of its February meeting in Urbana settling the length, format, structure and content of a network graphics meeting planned for April. The note sets out Project MAC's present ideas: two full days, a working paper from every organization represented, prepared oral presentations with discussion after each, about three hours of open discussion at the end of the second day, and four kinds of paper the organizers wanted to hear.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc87.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc87.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Conference programme packing against a fixed room booking; sprint-review and demo-day time budgeting where a retrospective block must survive; workshop readiness checks that confirm every invited team actually submitted something. Selected: an agenda feasibility planner that packs submitted working papers into the available days, protects the reserved open-discussion block at the end of the final day, and reports the organizations that submitted no paper. RFC 87 inspires an administrative tool rather than a wire protocol: there is nothing here to put on a link, only a meeting plan to check with arithmetic.

## Boundaries and tradeoffs

RFC 87 says "two FULL days" and "about three hours", neither of which is a number a program can use; the concrete day length (usable hours per day) and the exact reserved block come from the input and are documented choices, not quantities the memo states. Papers are packed in submission order and never reordered; optimal packing is deliberately not attempted, so a different submission order can produce a different outcome. A paper too long for any single day is reported unplaced rather than split across a day boundary. Overflow and silent organizations are findings, not errors. Only the four content categories RFC 87 names are accepted — `present or future facilities`, `desired facility`, `protocol proposal`, `historic moments` — with no "other" category: an unrecognised category is a rejection. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/agenda87 < cmd/agenda87/agenda.json
go test -race ./cmd/agenda87
go vet ./cmd/agenda87
go build ./cmd/agenda87
```

Actual executed Go output:

```json
{
  "days": 2,
  "day_minutes": 480,
  "reserved_minutes": 180,
  "usable_minutes": 780,
  "schedule": [
    {
      "title": "Graphics on the Multics console: what a network user sees",
      "organization": "MIT Project MAC",
      "category": "present or future facilities",
      "day": 1,
      "start_minute": 0,
      "end_minute": 65,
      "presentation_minutes": 45,
      "discussion_minutes": 20
    },
    {
      "title": "A first cut at a network graphic protocol, offered to smoke out issues",
      "organization": "MIT Project MAC",
      "category": "protocol proposal",
      "day": 1,
      "start_minute": 65,
      "end_minute": 125,
      "presentation_minutes": 40,
      "discussion_minutes": 20
    },
    {
      "title": "Display facilities at UCLA and how they will attach to the network",
      "organization": "UCLA",
      "category": "present or future facilities",
      "day": 1,
      "start_minute": 125,
      "end_minute": 200,
      "presentation_minutes": 50,
      "discussion_minutes": 25
    },
    {
      "title": "The SRI on-line system display: present function, planned function",
      "organization": "SRI",
      "category": "present or future facilities",
      "day": 1,
      "start_minute": 200,
      "end_minute": 265,
      "presentation_minutes": 45,
      "discussion_minutes": 20
    },
    {
      "title": "A remote plotting service we would like the network to support",
      "organization": "RAND",
      "category": "desired facility",
      "day": 1,
      "start_minute": 265,
      "end_minute": 325,
      "presentation_minutes": 40,
      "discussion_minutes": 20
    },
    {
      "title": "Historic moments with the PLATO terminals: what broke and what we lived with",
      "organization": "UI-CAC",
      "category": "historic moments",
      "day": 1,
      "start_minute": 325,
      "end_minute": 375,
      "presentation_minutes": 35,
      "discussion_minutes": 15
    },
    {
      "title": "Device-independent picture descriptions as a protocol layer",
      "organization": "MITRE",
      "category": "protocol proposal",
      "day": 1,
      "start_minute": 375,
      "end_minute": 445,
      "presentation_minutes": 45,
      "discussion_minutes": 25
    },
    {
      "title": "Two years of cross-host display experiments, and the questions still open",
      "organization": "Harvard",
      "category": "historic moments",
      "day": 2,
      "start_minute": 0,
      "end_minute": 45,
      "presentation_minutes": 30,
      "discussion_minutes": 15
    },
    {
      "title": "A shared graphical scratchpad the network does not yet offer",
      "organization": "Lincoln Laboratory",
      "category": "desired facility",
      "day": 2,
      "start_minute": 45,
      "end_minute": 105,
      "presentation_minutes": 40,
      "discussion_minutes": 20
    },
    {
      "title": "Echo, attention and interrupt handling in a graphics protocol",
      "organization": "UCLA",
      "category": "protocol proposal",
      "day": 2,
      "start_minute": 105,
      "end_minute": 180,
      "presentation_minutes": 50,
      "discussion_minutes": 25
    }
  ],
  "presentation_minutes": 420,
  "discussion_minutes": 205,
  "scheduled_minutes": 625,
  "remaining_minutes": 155,
  "overflow_minutes": 0,
  "overflows": false,
  "reserved_block_intact": true,
  "organizations_without_a_paper": [
    "System Development Corporation",
    "University of Utah"
  ],
  "papers_by_organization": [
    {
      "organization": "MIT Project MAC",
      "papers": 2
    },
    {
      "organization": "UCLA",
      "papers": 2
    },
    {
      "organization": "SRI",
      "papers": 1
    },
    {
      "organization": "RAND",
      "papers": 1
    },
    {
      "organization": "UI-CAC",
      "papers": 1
    },
    {
      "organization": "MITRE",
      "papers": 1
    },
    {
      "organization": "Harvard",
      "papers": 1
    },
    {
      "organization": "Lincoln Laboratory",
      "papers": 1
    },
    {
      "organization": "System Development Corporation",
      "papers": 0
    },
    {
      "organization": "University of Utah",
      "papers": 0
    }
  ],
  "categories_covered": [
    "present or future facilities",
    "desired facility",
    "protocol proposal",
    "historic moments"
  ],
  "categories_missing": [],
  "unplaced_papers": []
}
```

Tests are in model_test.go and exercise valid and invalid decisions: exact fills, a known 60-minute overflow, a paper too long for any single day, the reserved block surviving a paper that would have run into it, day-boundary arithmetic at an exact day end, silent organizations, missing categories, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc87/) is static saved Go output, not a live backend.
