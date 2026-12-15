# RFC 108: Attendance list at the Urbana NWG meeting, February 17-19, 1971

R. Watson of SRI-ARC published this one-item addendum on 25 March 1971, under the heading "Addendum to NWG Meeting Notes, NIC (5762)". The Network Working Group had met at Urbana, Illinois on 17-19 February 1971 and the notes of that meeting went out without the attendance list; RFC 108 supplies it. The whole document is thirty-five people grouped under eighteen organizations, and nothing else: no protocol, no proposal, no discussion. It is the kind of record a working group keeps so that later readers can tell who was in the room when a decision was taken.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc108.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc108.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC 101; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Working-group participation tracking across a standards series; roster reconciliation between a membership register and an event sign-in sheet; committee quorum and representation auditing before a vote. Selected: an attendance-versus-roster reconciler that takes the attendance list grouped by organization, a roster of the organizations the network expected to take part (each a connected site, a planned site, or an invited non-site participant), and optionally an earlier meeting's attendance list, then reports which rostered organizations sent nobody, which attending organizations are missing from the roster, delegation sizes and concentration, continuity of organizations and people against the earlier meeting, and two data-quality findings. RFC 108 inspires an administrative tool rather than a wire protocol: it records who was present, not how bits move.

A rostered organization sending nobody, an unrostered organization attending, a person listed twice, and a person listed under two organizations are findings, not errors. The reconciler reports them and exits zero. It rejects only input it cannot reconcile at all: no attendees, more than 500 attendees, a blank organization or person name, an empty roster, a roster kind outside the three allowed values, a repeated roster organization, and a prior-meeting block that is present but carries no attendees.

The sibling lab `cmd/roster82` reconciles attendance across the three sessions of one meeting for RFC 82, and its transcribed Monday roster is reused here as this lab's earlier meeting. This lab asks a different question: attendance against an expected roster, not continuity across sessions. Its per-session and conflicting-organization checks are not repeated here.

## Boundaries and tradeoffs

**Name normalisation.** Person and organization names are compared after trimming surrounding whitespace and case-folding; the first spelling encountered is displayed. Nothing else is reconciled. Two genuinely different people who share a name are therefore merged and reported as a duplicate, which is a false positive a human has to clear. The converse is worse and shows up in the real data below: the earlier meeting's "Peggy Karp", "Albert Vezza", "Bob Long", "Jack Bouknight", "Jim Madden" and "Edwin Meyer" are almost certainly the Urbana list's "P. M. Karp", "A. Vezza", "Robert E. Long", "J. Bouknight", "J. Madden" and "Edwin W. Meyer, Jr.", and the reconciler reports every one of them as dropped and newly present. Resolving abbreviated forms would mean guessing; the lab reports the literal comparison and leaves the guessing to a reader. Internal double spacing is likewise not collapsed. Counts rely on it: `attendee_records` counts rows, `delegation_size` counts distinct people within one organization, and because a person listed under two organizations holds a place in both, `counted_attendance` can exceed `distinct_people`.

**Delegation ties.** Ties are not broken. Every organization sharing the largest or the smallest delegation size is listed, ordered case-insensitively by name. At Urbana nine organizations sent exactly one person, so `smallest_delegations` has nine rows; picking one of them would have been an invention. `top_organizations_share` covers the three largest delegations, or all of them when fewer than three organizations attended.

**The ambiguous indentation around Raytheon.** In the archived text the RAND block reads:

```
   RAND
      John Heafner
      Raytheon
      Tom O'Sullivan
```

"Raytheon" sits at the same six-space indentation as the attendee names, so a naive reading makes Raytheon a person at RAND, or files Tom O'Sullivan under RAND. Raytheon is an organization and its own heading; every other organization heading in the note sits three spaces in, and the archive's own transcription note ("put into machine readable form ... by Via Genie 3/99") marks the text as a retyping, where an indentation level is exactly what gets lost. The reading is corroborated by RFC 82, which prints Tom O'Sullivan under Raytheon in its Houston roster. `scenario.json` therefore gives Raytheon its own entry with Tom O'Sullivan as its sole attendee, and RAND one attendee, John Heafner. A test asserts both delegations are size one so a future edit cannot silently merge them.

**Transcribed versus constructed.** The `attendees` block of `scenario.json` is transcribed from RFC 108: all eighteen organizations and all thirty-five people, spellings and abbreviations as printed, including "Robt. K. Walker" and "Dough Engelbart" in the earlier list. The `prior_meeting` block is transcribed from the Monday roster that RFC 82 prints, which this repository already holds in `cmd/roster82/roster.json`; RFC 108 says nothing about an earlier meeting and pairing the two is mine. The `roster` block is **entirely constructed by me** and is not history: it lists the eighteen organizations the note names, less MIT-MAC, plus Burroughs, Carnegie-Mellon, NASA Ames and Stanford, and assigns each a kind. The site/planned/invited kinds and the four non-attending additions are chosen to make the headline finding visible, not researched against ARPANET connection records; treat them as sample data. MIT-MAC is left off deliberately, because a roster that lists "MIT" and not the separate MIT-MAC host is exactly the roster gap this tool is meant to surface. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/attendance108 < cmd/attendance108/scenario.json
go test -race ./cmd/attendance108
go vet ./cmd/attendance108
go build ./cmd/attendance108
```

Actual executed Go output:

```json
{
  "meeting": "NWG meeting, Urbana, Illinois, 17-19 February 1971",
  "normalisation_rule": "Person and organization names are compared after trimming surrounding whitespace and case-folding; the first spelling encountered is displayed. Internal spacing and abbreviated forms are not reconciled.",
  "delegation_tie_rule": "Ties are not broken: every organization sharing the largest or smallest delegation size is listed, ordered case-insensitively by name.",
  "attendee_records": 35,
  "distinct_people": 35,
  "roster_organizations": 21,
  "counted_attendance": 35,
  "sending_organizations": [
    {
      "organization": "ILLINOIS",
      "kind": "connected",
      "attendee_records": 7,
      "delegation_size": 7,
      "share_of_counted_attendance": 0.2
    },
    {
      "organization": "BBN",
      "kind": "connected",
      "attendee_records": 3,
      "delegation_size": 3,
      "share_of_counted_attendance": 0.0857
    },
    {
      "organization": "LINCOLN LAB",
      "kind": "connected",
      "attendee_records": 3,
      "delegation_size": 3,
      "share_of_counted_attendance": 0.0857
    },
    {
      "organization": "MIT-MAC",
      "kind": "not on roster",
      "attendee_records": 3,
      "delegation_size": 3,
      "share_of_counted_attendance": 0.0857
    },
    {
      "organization": "IBM Research",
      "kind": "invited",
      "attendee_records": 2,
      "delegation_size": 2,
      "share_of_counted_attendance": 0.0571
    },
    {
      "organization": "RADC",
      "kind": "invited",
      "attendee_records": 2,
      "delegation_size": 2,
      "share_of_counted_attendance": 0.0571
    },
    {
      "organization": "SDC",
      "kind": "connected",
      "attendee_records": 2,
      "delegation_size": 2,
      "share_of_counted_attendance": 0.0571
    },
    {
      "organization": "SRI",
      "kind": "connected",
      "attendee_records": 2,
      "delegation_size": 2,
      "share_of_counted_attendance": 0.0571
    },
    {
      "organization": "UCLA",
      "kind": "connected",
      "attendee_records": 2,
      "delegation_size": 2,
      "share_of_counted_attendance": 0.0571
    },
    {
      "organization": "Case",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "CCA",
      "kind": "planned",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Harvard",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "MIT",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "MITRE",
      "kind": "invited",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "RAND",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Raytheon",
      "kind": "invited",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "UCSB",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Utah",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    }
  ],
  "rostered_organizations_that_sent_nobody": [
    {
      "organization": "Burroughs",
      "kind": "planned"
    },
    {
      "organization": "Carnegie-Mellon",
      "kind": "connected"
    },
    {
      "organization": "NASA Ames",
      "kind": "planned"
    },
    {
      "organization": "Stanford",
      "kind": "connected"
    }
  ],
  "attending_organizations_not_on_the_roster": [
    {
      "organization": "MIT-MAC",
      "kind": "not on roster",
      "attendee_records": 3,
      "delegation_size": 3,
      "share_of_counted_attendance": 0.0857
    }
  ],
  "largest_delegations": [
    {
      "organization": "ILLINOIS",
      "kind": "connected",
      "attendee_records": 7,
      "delegation_size": 7,
      "share_of_counted_attendance": 0.2
    }
  ],
  "smallest_delegations": [
    {
      "organization": "Case",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "CCA",
      "kind": "planned",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Harvard",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "MIT",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "MITRE",
      "kind": "invited",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "RAND",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Raytheon",
      "kind": "invited",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "UCSB",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    },
    {
      "organization": "Utah",
      "kind": "connected",
      "attendee_records": 1,
      "delegation_size": 1,
      "share_of_counted_attendance": 0.0286
    }
  ],
  "top_organizations_counted": 3,
  "top_organizations_share": 0.3714,
  "people_listed_twice_in_one_organization": [],
  "people_under_two_organizations": [],
  "continuity": {
    "prior_meeting": "the Monday network meeting at the 1970 Fall Joint Computer Conference, Houston, whose roster RFC 82 prints",
    "prior_attendee_records": 26,
    "organizations_at_both": [
      "BBN",
      "Harvard",
      "MIT-MAC",
      "MITRE",
      "RAND",
      "Raytheon",
      "SDC",
      "SRI",
      "UCLA"
    ],
    "organizations_newly_present": [
      "Case",
      "CCA",
      "IBM Research",
      "ILLINOIS",
      "LINCOLN LAB",
      "MIT",
      "RADC",
      "UCSB",
      "Utah"
    ],
    "organizations_dropped": [
      "CMU",
      "MIRUT",
      "ORNL (Oak Ridge)",
      "UCAL-CCN",
      "UI-CAC"
    ],
    "people_at_both": [
      "Bob Metcalfe",
      "Jon Postel",
      "Michael S. Sher",
      "Steve Crocker",
      "Tom O'Sullivan"
    ],
    "people_newly_present": [
      "A. Vezza",
      "Alex McKenzie",
      "Barry Wessler",
      "Bob Bressler",
      "Bob Skinner",
      "Carlton Mills",
      "David Grothe",
      "Dick Watson",
      "Douglas McKay",
      "Edwin W. Meyer, Jr.",
      "Gary R. Grossman",
      "Hans Schlaeppi",
      "J. Bouknight",
      "J. Madden",
      "Jerry Cole",
      "Jim White",
      "Joel Winett",
      "John Heafner",
      "John Melvin",
      "P. M. Karp",
      "Patrick Foulk",
      "Ray Tomlinson",
      "Richard Kalin",
      "Richard Winter",
      "Robert E. Long",
      "Robert Kahn",
      "Robt. K. Walker",
      "Stewart Denenberg",
      "Tom Barkalow",
      "Tom Lawrence"
    ],
    "people_dropped": [
      "Al Cocanower",
      "Albert Vezza",
      "Alfred H. Vorhaus",
      "Allen Joseph",
      "Ari Ollikainen",
      "Bob Long",
      "Bob Sundberg",
      "Chris Reeve",
      "Clark Weissman",
      "Dick Benjamin",
      "Dough Engelbart",
      "Edwin Meyer",
      "Eric Harslem",
      "Frank Heart",
      "Hal van Zoeren",
      "Jack Bouknight",
      "Jim Madden",
      "Peggy Karp",
      "Richard Greenblatt",
      "Tjaart Schipper",
      "William B. Kehl"
    ]
  }
}
```

Reading the result: four of twenty-one rostered organizations sent nobody to Urbana, and MIT-MAC attended without being on the roster at all. ILLINOIS, the host, brought seven of the thirty-five and the three largest delegations hold 37.1% between them; nine organizations sent one person each. Against the Houston roster, nine organizations returned, nine are new and five did not come back, while only five people are matched at both meetings -- a figure to read against the abbreviation limit above, not as the real overlap. The transcribed note contains no duplicate and nobody under two organizations; those checks have teeth only on messier input, and the tests exercise them directly.

Tests are in model_test.go and are table-driven. They cover a rostered organization sending nobody, an attending organization missing from the roster, delegation ordering, a tie at the largest and at the smallest size, a person listed three times in one organization, a person under two organizations, case and whitespace folding, continuity lists with a prior meeting, a well-formed report without one, exactly 500 attendees accepted, HTML escaping of attendee names, the transcribed scenario file reproducing the note, and every rejection listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc108/) is static saved Go output, not a live backend; custom inputs run through the CLI. MIT licensed under the repository LICENSE.
