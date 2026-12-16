# RFC 81: Request for Reference Information

J. Bouknight, writing from the University of Illinois Center for Advanced Computation in December 1970, asked each site to have its Technical Liaison Contact post him as many references as he could in the subject areas of data communications and communications theory. The note is one paragraph and a mailing address in Urbana.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc81.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc81.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, category Informational; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Literature-review intake for a research team; call-for-papers triage against the tracks a conference actually declared; vendor-questionnaire chase-up where the work is knowing who has not answered. Selected: a reference-request intake register that assigns each contributed bibliographic entry to a declared subject area or flags it as out of scope, detects the same reference sent in by more than one site, tallies entries per site and per area, and lists the invited sites that have not replied at all.

RFC 81 specifies no protocol. There is no message format, no state machine and nothing on the wire; it inspires an administrative tool, not a wire protocol, and this lab does not pretend otherwise.

## Boundaries and tradeoffs

Two entries are treated as the same reference when their titles are equal after lower-casing and collapsing runs of whitespace, and their years are equal. Nothing else is normalised: no punctuation stripping, no subtitle trimming, no author comparison. That rule produces false positives (two genuinely different works that share a title and a year are reported as one duplicate) and false negatives (a title transcribed with a typo, a different subtitle, or a different year for the same work does not match); both outcomes are for a human to settle, so duplicates are reported rather than merged. A duplicate is only counted when more than one site sent it; one site listing the same title twice is its own filing.

Declared subject areas are matched by the same normalisation, so "Data Communications" lands in "data communications". Entry years are accepted only in 1900..1971: RFC 81 was posted in December 1970, so a reference could still be in press for 1971, but nothing later could have been mailed to Urbana in answer to it. A missing year is therefore rejected rather than defaulted. Out-of-scope subject areas and duplicates are findings, not errors. Rejections are: no declared subject areas, no invited sites, more than 200 entries, a contribution from an uninvited site, a blank site or liaison name, a blank entry title, and a year outside the bound. Site identity is compared exactly, so an invited site misspelled in a contribution is rejected as uninvited rather than silently matched.

Educational model, not historical compliance: the sites, liaisons and bibliographic entries in `requests.json` are illustrative sample input, not a record of the replies Bouknight received. Sample inputs can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/references81 < cmd/references81/requests.json
go test -race ./cmd/references81
go vet ./cmd/references81
go build ./cmd/references81
```

Actual executed Go output:

```json
{
  "subject_areas": [
    "data communications",
    "communications theory"
  ],
  "invited_sites": 5,
  "responding_sites": 3,
  "non_responding_sites": [
    "Site D",
    "Site E"
  ],
  "total_entries": 6,
  "out_of_scope_entries": 1,
  "duplicate_titles": 1,
  "entries": [
    {
      "site": "Site A",
      "liaison": "Technical Liaison Contact, Site A",
      "title": "Error control on packet-switched links",
      "author": "J. Hale",
      "year": 1969,
      "identifier": "CAC-TR-11",
      "declared_subject_area": "data communications",
      "assigned_subject_area": "data communications",
      "in_scope": true,
      "match_key": "error control on packet-switched links|1969",
      "duplicate": true
    },
    {
      "site": "Site A",
      "liaison": "Technical Liaison Contact, Site A",
      "title": "A survey of channel capacity bounds",
      "author": "M. Ferris",
      "year": 1968,
      "declared_subject_area": "communications theory",
      "assigned_subject_area": "communications theory",
      "in_scope": true,
      "match_key": "a survey of channel capacity bounds|1968",
      "duplicate": false
    },
    {
      "site": "Site B",
      "liaison": "Technical Liaison Contact, Site B",
      "title": "  Error Control On   Packet-Switched Links ",
      "author": "J. Hale",
      "year": 1969,
      "identifier": "reprint, no number",
      "declared_subject_area": "Data Communications",
      "assigned_subject_area": "data communications",
      "in_scope": true,
      "match_key": "error control on packet-switched links|1969",
      "duplicate": true
    },
    {
      "site": "Site B",
      "liaison": "Technical Liaison Contact, Site B",
      "title": "Line disciplines for terminal concentrators",
      "author": "P. Varga",
      "year": 1970,
      "declared_subject_area": "data communications",
      "assigned_subject_area": "data communications",
      "in_scope": true,
      "match_key": "line disciplines for terminal concentrators|1970",
      "duplicate": false
    },
    {
      "site": "Site C",
      "liaison": "Technical Liaison Contact, Site C",
      "title": "Noise and coding on leased telephone circuits",
      "author": "S. Idowu",
      "year": 1966,
      "identifier": "ERL-66-4",
      "declared_subject_area": "communications theory",
      "assigned_subject_area": "communications theory",
      "in_scope": true,
      "match_key": "noise and coding on leased telephone circuits|1966",
      "duplicate": false
    },
    {
      "site": "Site C",
      "liaison": "Technical Liaison Contact, Site C",
      "title": "Time-sharing executive design notes",
      "author": "L. Boateng",
      "year": 1967,
      "declared_subject_area": "operating systems",
      "in_scope": false,
      "match_key": "time-sharing executive design notes|1967",
      "duplicate": false
    }
  ],
  "duplicates": [
    {
      "match_key": "error control on packet-switched links|1969",
      "title": "Error control on packet-switched links",
      "year": 1969,
      "sites": [
        "Site A",
        "Site B"
      ],
      "copies": 2
    }
  ],
  "per_site": [
    {
      "site": "Site A",
      "liaison": "Technical Liaison Contact, Site A",
      "responded": true,
      "entries": 2,
      "in_scope": 2,
      "out_of_scope": 0
    },
    {
      "site": "Site B",
      "liaison": "Technical Liaison Contact, Site B",
      "responded": true,
      "entries": 2,
      "in_scope": 2,
      "out_of_scope": 0
    },
    {
      "site": "Site C",
      "liaison": "Technical Liaison Contact, Site C",
      "responded": true,
      "entries": 2,
      "in_scope": 1,
      "out_of_scope": 1
    },
    {
      "site": "Site D",
      "responded": false,
      "entries": 0,
      "in_scope": 0,
      "out_of_scope": 0
    },
    {
      "site": "Site E",
      "responded": false,
      "entries": 0,
      "in_scope": 0,
      "out_of_scope": 0
    }
  ],
  "per_subject_area": [
    {
      "subject_area": "data communications",
      "entries": 3
    },
    {
      "subject_area": "communications theory",
      "entries": 2
    }
  ]
}
```

Regenerate the page with `go run ./cmd/references81 -html < cmd/references81/requests.json > docs/rfc81/index.html`. Tests are in model_test.go and exercise cross-site duplicate matching across case and whitespace, out-of-scope flagging, non-responding sites, per-site and per-area tallies, boundary years and entry counts, every rejection above, HTML escaping and CLI input errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc81/) is static saved Go output, not a live backend.
