# RFC 100: Categorization and Guide to NWG/RFCs

Peggy Karp of MITRE wrote RFC 100 on 26 February 1971, when the NWG/RFC series had reached 102 notes and no one could say which of them still described the network. The Guide partitions the notes into nine categories and their subcategories; for each category it names the official document, if any, the unresolved issues and the documents still to be published; it marks every note current, obsolete or superseded; it identifies a minimum subset of notes to read to become familiar with the current status of each topic; and it lists the notes twice, once grouped by category and once by number with a cross-reference back to the relevant categories. Karp circulated it as an RFC specifically to collect corrections, and promised an official version on 26 March.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc100.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc100.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Documentation-index integrity checking, where a hand-maintained table of contents and the pages it points at drift apart; deprecation tracking across a library or API surface, where every superseded symbol should name its replacement and the replacement should exist; and onboarding-path review, where a curated "read these first" list has to stay made of documents that are still true.

Selected exercise: a **categorisation guide auditor**. It takes a guide of the shape RFC 100 describes, categories with an optional official document and their member notes, every note's status, the declared minimum subset, and the separate by-number index, then reports where the guide disagrees with itself.

- **Subset integrity.** Any note in the minimum subset not marked current. The subset exists to define current status, so an obsolete or superseded member sends a newcomer to a note the guide itself has retired. Also any category with no note in the subset at all.
- **Bidirectional index agreement.** The central check. A note listed under a category by the by-category listing but not mapped to that category by the by-number index, and the reverse, reported separately so the direction is visible. Both listings were typed by hand from the same knowledge, which is exactly the pair that drifts.
- **Cross-listed notes.** Notes appearing in more than one category, with the categories. Normal in a guide like this, but every extra listing is another place the two indexes must be kept in step.
- **Category health.** Categories with no official document identified, and categories in which every note is obsolete or superseded.
- **Supersession chains.** Each superseded note followed to what replaced it, reporting chains that end at a note the guide does not hold, and cycles. The walk is bounded by the size of the note register, so a cycle is reported rather than followed forever.
- **Counts by status.**

RFC 100 inspires an administrative tool rather than a wire protocol: it defines no message, no octet layout and no state machine, only a way of describing a body of documents, so the lab audits a catalogue instead of decoding a stream.

## Boundaries and tradeoffs

The sample guide in `scenario.json` transcribes from RFC 100: the nine category names, the official documents (only B and C have one; the note says "none" outright for D, E and G and names none for A, F, H and I), real NWG/RFC numbers, the statuses the note's own prose states (95 supersedes the earlier distribution lists, 64 has been superseded by 102, 18 is obsolete, 11 supersedes 9, 85 is an obsolete meeting announcement), and the minimum subset from page 23 intersected with the notes the sample carries.

Four things in the sample are mine, constructed so the audit has something to find, and are not RFC 100's own content:

1. **E. Measurement on Network carries only its obsolete Clock notes (28 and 34).** RFC 100 also lists notes 77 and 82 under E.1; the sample drops them, which gives the audit a category with no current note and no subset coverage.
2. **The by-number index maps note 32 to E. Measurement, which the by-category listing does not list.** One direction of index disagreement.
3. **Note 89 is listed under F. Network Experience, but its index entry records only D. Subsystem Level Protocol.** The other direction.
4. **Note 84 is placed in the minimum subset although note 100 superseded it**, giving a defective subset member. RFC 100's real page-23 subset does not include 84.

Note 36's successor, note 54, is deliberately left out of the register so a broken chain appears; the real guide does hold 54. The sample's chain 9 to 11 to 33 is built from RFC 100's prose that 11 supersedes 9 and that 33 is the basis for the current protocol, but the second hop is my reading, not a statement in the note. Where RFC 100 says a note was superseded by two others (25 by both 37 and 48) the sample records one successor, because the model carries a single `superseded_by`. The sample flattens RFC 100's subcategories (A.1, C.4, D.6) to their nine top-level categories; the real by-number listing cross-references subcategories. No cycle appears in the sample, because none appears in RFC 100; cycles are covered by the tests.

The audit judges internal consistency only. It cannot tell whether a status is factually right: a note marked current that was in fact overtaken by a hallway conversation looks perfectly healthy here, and a guide that is wrong about everything but wrong consistently reports zero defects. It does not read RFC texts, does not check dates, authors or publication order, and makes no network requests.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/guide100 < cmd/guide100/scenario.json
go test -race ./cmd/guide100
go vet ./cmd/guide100
go build ./cmd/guide100
```

Input is one JSON object, at most 64 KiB, with unknown fields and trailing JSON rejected. The auditor rejects, rather than reports: a guide with no categories or more than 20; more than 500 notes; a blank or padded category or note name; a category listing the same note twice or listing a note the register does not hold; a duplicated category or note name; a minimum subset naming an unregistered note; a by-number index entry naming an unknown category or unknown note; a status that is not `current`, `obsolete` or `superseded`; a `superseded` note that does not say what superseded it; and a `current` or `obsolete` note that names one anyway. Index disagreements, defective subset members, missing official documents and broken or cyclic chains are findings, not errors: they are what the tool exists to report.

Actual executed Go output:

```json
{
  "status_counts": {
    "current": 14,
    "obsolete": 4,
    "superseded": 7,
    "total": 25
  },
  "minimum_subset_size": 15,
  "subset_defects": [
    {
      "note": "NWG/RFC 84",
      "status": "superseded",
      "superseded_by": "NWG/RFC 100"
    }
  ],
  "categories_absent_from_subset": [
    "E. Measurement on Network"
  ],
  "listed_by_category_not_in_index": [
    {
      "note": "NWG/RFC 89",
      "category": "F. Network Experience"
    }
  ],
  "in_index_not_listed_by_category": [
    {
      "note": "NWG/RFC 32",
      "category": "E. Measurement on Network"
    }
  ],
  "cross_listed_notes": [
    {
      "note": "NWG/RFC 33",
      "categories": [
        "B. Host/IMP Protocol (Level 1)",
        "C. Host/Host Protocol (Level 2)",
        "D. Subsystem Level Protocol (Level 3)"
      ]
    },
    {
      "note": "NWG/RFC 36",
      "categories": [
        "B. Host/IMP Protocol (Level 1)",
        "C. Host/Host Protocol (Level 2)"
      ]
    },
    {
      "note": "NWG/RFC 47",
      "categories": [
        "B. Host/IMP Protocol (Level 1)",
        "C. Host/Host Protocol (Level 2)"
      ]
    },
    {
      "note": "NWG/RFC 48",
      "categories": [
        "A. Administrative",
        "B. Host/IMP Protocol (Level 1)",
        "C. Host/Host Protocol (Level 2)"
      ]
    },
    {
      "note": "NWG/RFC 64",
      "categories": [
        "B. Host/IMP Protocol (Level 1)",
        "I. Other"
      ]
    },
    {
      "note": "NWG/RFC 74",
      "categories": [
        "C. Host/Host Protocol (Level 2)",
        "D. Subsystem Level Protocol (Level 3)",
        "G. Site Documentation"
      ]
    },
    {
      "note": "NWG/RFC 77",
      "categories": [
        "A. Administrative",
        "D. Subsystem Level Protocol (Level 3)",
        "G. Site Documentation",
        "H. Accounting"
      ]
    },
    {
      "note": "NWG/RFC 82",
      "categories": [
        "A. Administrative",
        "D. Subsystem Level Protocol (Level 3)",
        "G. Site Documentation",
        "H. Accounting"
      ]
    },
    {
      "note": "NWG/RFC 89",
      "categories": [
        "D. Subsystem Level Protocol (Level 3)",
        "F. Network Experience"
      ]
    },
    {
      "note": "NWG/RFC 102",
      "categories": [
        "A. Administrative",
        "B. Host/IMP Protocol (Level 1)",
        "C. Host/Host Protocol (Level 2)"
      ]
    }
  ],
  "categories_without_official_document": [
    "A. Administrative",
    "D. Subsystem Level Protocol (Level 3)",
    "E. Measurement on Network",
    "F. Network Experience",
    "G. Site Documentation",
    "H. Accounting",
    "I. Other"
  ],
  "categories_with_no_current_note": [
    "E. Measurement on Network"
  ],
  "supersession_chains": [
    {
      "note": "NWG/RFC 9",
      "path": [
        "NWG/RFC 9",
        "NWG/RFC 11",
        "NWG/RFC 33"
      ],
      "resolves_to": "NWG/RFC 33"
    },
    {
      "note": "NWG/RFC 11",
      "path": [
        "NWG/RFC 11",
        "NWG/RFC 33"
      ],
      "resolves_to": "NWG/RFC 33"
    },
    {
      "note": "NWG/RFC 25",
      "path": [
        "NWG/RFC 25",
        "NWG/RFC 48"
      ],
      "resolves_to": "NWG/RFC 48"
    },
    {
      "note": "NWG/RFC 36",
      "path": [
        "NWG/RFC 36"
      ],
      "missing_note": "NWG/RFC 54"
    },
    {
      "note": "NWG/RFC 64",
      "path": [
        "NWG/RFC 64",
        "NWG/RFC 102"
      ],
      "resolves_to": "NWG/RFC 102"
    },
    {
      "note": "NWG/RFC 69",
      "path": [
        "NWG/RFC 69",
        "NWG/RFC 95"
      ],
      "resolves_to": "NWG/RFC 95"
    },
    {
      "note": "NWG/RFC 84",
      "path": [
        "NWG/RFC 84",
        "NWG/RFC 100"
      ],
      "resolves_to": "NWG/RFC 100"
    }
  ],
  "finding_count": 13
}
```

Thirteen defects across 25 notes: one superseded note (84) kept in the minimum subset, one category (E) absent from the subset, one note listed but not indexed (89 under F), one note indexed but not listed (32 under E), seven categories with no official document, one category with no current note (E), and one broken supersession chain (36 points at 54, which the sample's register does not hold). Ten cross-listed notes are reported but are not counted as defects. Tests are in `model_test.go` and cover each finding class, both directions of index disagreement separately, a chain of three, a broken chain, a two-note cycle and a self-cycle (the walk returning at all is the assertion), the status counts, a clean guide producing nothing, every rejection above, HTML escaping and output-write failure.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc100/) is static saved Go output, not a live backend; run the CLI for custom input.
