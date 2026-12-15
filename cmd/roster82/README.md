# RFC 82: Network Meeting Notes

Edwin W. Meyer, Jr. of MIT Project MAC circulated his own notes from three network meetings held in Houston during the 1970 Fall Joint Computer Conference, published 9 December 1970. The note prints an attendee roster for the Monday meeting and records the discussion of logger protocol, half-duplex terminals, file transmission and the Network Information Center across all three evenings.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc82.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc82.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Working-group continuity tracking across a standards series; conference or training attendance analysis; committee quorum and representation auditing. Selected: a multi-session attendance register that reports per-session headcount, distinct organizations and shared-organization groups, then cross-session continuity of organizations and people, attendance counts, and two data-quality findings (a person listed twice in one session, and a person listed under conflicting organizations). RFC 82 inspires an administrative tool rather than a wire protocol: it records who met, not how bits move.

## Boundaries and tradeoffs

Person and organization names are compared after trimming, collapsing internal whitespace and case-folding; the first spelling encountered is displayed. That rule merges two genuinely different people who share a name, and will not merge one person recorded under two spellings; a conflicting organization is reported and never resolved, because the register has no basis for choosing. The roster itself is transcribed from a note whose author warns that it "present[s] a biased view of the meetings" and that "the import of some may have been twisted". Only the Monday meeting carries a written roster: the Tuesday and Wednesday sessions are modelled from the people the note shows speaking, with affiliations taken from the Monday roster, so those headcounts are a floor, not an attendance count. Attributions to "--", "?", "Various", "UI", "Illinois" and "MITRE" name no person and are excluded. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/roster82 < cmd/roster82/roster.json
go test -race ./cmd/roster82
go vet ./cmd/roster82
go build ./cmd/roster82
```

Actual executed Go output:

```json
{
  "normalisation_rule": "Person and organization names are compared after trimming, collapsing internal whitespace and case-folding; the first spelling encountered is displayed.",
  "session_count": 3,
  "total_attendee_records": 47,
  "sessions": [
    {
      "name": "Monday 16 November 1970, 8:05 PM (roster as printed)",
      "headcount": 26,
      "distinct_people": 26,
      "distinct_organizations": 14,
      "organizations_with_more_than_one_attendee": [
        {
          "organization": "MIT-MAC",
          "attendees": 5
        },
        {
          "organization": "MITRE",
          "attendees": 3
        },
        {
          "organization": "SDC",
          "attendees": 2
        },
        {
          "organization": "UCLA",
          "attendees": 4
        },
        {
          "organization": "UI-CAC",
          "attendees": 3
        }
      ],
      "people_listed_more_than_once": []
    },
    {
      "name": "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
      "headcount": 11,
      "distinct_people": 11,
      "distinct_organizations": 9,
      "organizations_with_more_than_one_attendee": [
        {
          "organization": "MIT-MAC",
          "attendees": 2
        },
        {
          "organization": "UCLA",
          "attendees": 2
        }
      ],
      "people_listed_more_than_once": []
    },
    {
      "name": "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)",
      "headcount": 10,
      "distinct_people": 10,
      "distinct_organizations": 8,
      "organizations_with_more_than_one_attendee": [
        {
          "organization": "MIT-MAC",
          "attendees": 2
        },
        {
          "organization": "UCLA",
          "attendees": 2
        }
      ],
      "people_listed_more_than_once": []
    }
  ],
  "organizations": [
    {
      "organization": "BBN",
      "attendee_records": 3,
      "distinct_people": 1,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "CMU",
      "attendee_records": 3,
      "distinct_people": 1,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "Harvard",
      "attendee_records": 2,
      "distinct_people": 1,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)"
      ],
      "at_every_session": false
    },
    {
      "organization": "MIRUT",
      "attendee_records": 1,
      "distinct_people": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "at_every_session": false
    },
    {
      "organization": "MIT-MAC",
      "attendee_records": 9,
      "distinct_people": 5,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "MITRE",
      "attendee_records": 4,
      "distinct_people": 3,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": false
    },
    {
      "organization": "ORNL (Oak Ridge)",
      "attendee_records": 1,
      "distinct_people": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "at_every_session": false
    },
    {
      "organization": "RAND",
      "attendee_records": 3,
      "distinct_people": 1,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "Raytheon",
      "attendee_records": 3,
      "distinct_people": 1,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "SDC",
      "attendee_records": 3,
      "distinct_people": 2,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)"
      ],
      "at_every_session": false
    },
    {
      "organization": "SRI",
      "attendee_records": 3,
      "distinct_people": 1,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "UCAL-CCN",
      "attendee_records": 1,
      "distinct_people": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "at_every_session": false
    },
    {
      "organization": "UCLA",
      "attendee_records": 8,
      "distinct_people": 4,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "at_every_session": true
    },
    {
      "organization": "UI-CAC",
      "attendee_records": 3,
      "distinct_people": 3,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "at_every_session": false
    }
  ],
  "people": [
    {
      "person": "Al Cocanower",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MIRUT"
      ],
      "at_every_session": false
    },
    {
      "person": "Albert Vezza",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "MIT-MAC"
      ],
      "at_every_session": true
    },
    {
      "person": "Alfred H. Vorhaus",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MITRE"
      ],
      "at_every_session": false
    },
    {
      "person": "Allen Joseph",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "ORNL (Oak Ridge)"
      ],
      "at_every_session": false
    },
    {
      "person": "Ari Ollikainen",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UCLA"
      ],
      "at_every_session": false
    },
    {
      "person": "Bob Long",
      "attendee_records": 2,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)"
      ],
      "organizations": [
        "SDC"
      ],
      "at_every_session": false
    },
    {
      "person": "Bob Metcalfe",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MIT-MAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Bob Sundberg",
      "attendee_records": 2,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)"
      ],
      "organizations": [
        "Harvard"
      ],
      "at_every_session": false
    },
    {
      "person": "Chris Reeve",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MIT-MAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Clark Weissman",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "SDC"
      ],
      "at_every_session": false
    },
    {
      "person": "Dick Benjamin",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MITRE"
      ],
      "at_every_session": false
    },
    {
      "person": "Dough Engelbart",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "SRI"
      ],
      "at_every_session": true
    },
    {
      "person": "Edwin Meyer",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "MIT-MAC"
      ],
      "at_every_session": true
    },
    {
      "person": "Eric Harslem",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "RAND"
      ],
      "at_every_session": true
    },
    {
      "person": "Frank Heart",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "BBN"
      ],
      "at_every_session": true
    },
    {
      "person": "Hal van Zoeren",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "CMU"
      ],
      "at_every_session": true
    },
    {
      "person": "Jack Bouknight",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UI-CAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Jim Madden",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UI-CAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Jon Postel",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "UCLA"
      ],
      "at_every_session": true
    },
    {
      "person": "Michael S. Sher",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UI-CAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Peggy Karp",
      "attendee_records": 2,
      "sessions_attended": 2,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "MITRE"
      ],
      "at_every_session": false
    },
    {
      "person": "Richard Greenblatt",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "MIT-MAC"
      ],
      "at_every_session": false
    },
    {
      "person": "Steve Crocker",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "UCLA"
      ],
      "at_every_session": true
    },
    {
      "person": "Tjaart Schipper",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UCAL-CCN"
      ],
      "at_every_session": false
    },
    {
      "person": "Tom O'Sullivan",
      "attendee_records": 3,
      "sessions_attended": 3,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)",
        "Tuesday 17 November 1970, 9:15 AM (no roster printed; speakers only)",
        "Wednesday 18 November 1970, 8:20 PM (no roster printed; speakers only)"
      ],
      "organizations": [
        "Raytheon"
      ],
      "at_every_session": true
    },
    {
      "person": "William B. Kehl",
      "attendee_records": 1,
      "sessions_attended": 1,
      "session_names": [
        "Monday 16 November 1970, 8:05 PM (roster as printed)"
      ],
      "organizations": [
        "UCLA"
      ],
      "at_every_session": false
    }
  ],
  "organizations_at_every_session": [
    "BBN",
    "CMU",
    "MIT-MAC",
    "RAND",
    "Raytheon",
    "SRI",
    "UCLA"
  ],
  "organizations_at_some_sessions": [
    "Harvard",
    "MIRUT",
    "MITRE",
    "ORNL (Oak Ridge)",
    "SDC",
    "UCAL-CCN",
    "UI-CAC"
  ],
  "organizations_at_exactly_one_session": [
    "MIRUT",
    "ORNL (Oak Ridge)",
    "UCAL-CCN",
    "UI-CAC"
  ],
  "people_at_every_session": [
    "Albert Vezza",
    "Dough Engelbart",
    "Edwin Meyer",
    "Eric Harslem",
    "Frank Heart",
    "Hal van Zoeren",
    "Jon Postel",
    "Steve Crocker",
    "Tom O'Sullivan"
  ],
  "people_with_conflicting_organizations": []
}
```

Tests are in model_test.go and are table-driven: continuity of organizations and people, per-organization counts, the conflicting-organization and within-session-duplicate findings, case and whitespace folding, every rejection in `plan`, the real roster's expected values, and HTML escaping.

Regenerate the page with `go run ./cmd/roster82 -html < cmd/roster82/roster.json > docs/rfc82/index.html`.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc82/) is static saved Go output, not a live backend.
