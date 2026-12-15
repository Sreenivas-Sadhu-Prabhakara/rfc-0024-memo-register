# RFC 115: Some Network Information Center policies on handling documents

R. W. Watson and J. B. North of Stanford Research Institute (ARC) wrote this note on 16 April 1971, and filed it as NIC 5822. It states the Network Information Center's handling policies: everything the NIC holds is available to any Network participant, everything it generates is unclassified and without distribution limitation except as dictated by staff and budget size, and anything sent to it is presumed unclassified and unlimited too. It then describes the serial **NIC number** assigned to every item it records, the coded catalogue statements behind the Master Catalog and the NIC Catalog, the data elements an originator should supply, subcollections, functional documents whose title stays fixed while their contents change, and the page-level conventions for revisions and supersession.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc115.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc115.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, authors R.W. Watson and J.B. North; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Document-register integrity in a records system, where an accession number is only worth having while it identifies exactly one thing; licence and redistribution policy checks across a dependency or asset inventory, where a file's own header asserts terms a hosting policy may or may not honour; and archival accession auditing, where a number nobody used must not be read as a lost document.

Selected exercise: a **NIC document register and policy checker**. It takes catalogued items — each with its NIC number, kind (rfc, report, memo, article, letter), an optional RFC number, an issue date and any distribution-limitation notice the document carries verbatim — and reports four things.

- **Register integrity.** Duplicate NIC numbers across different items, naming every item that shares each number; items carrying no NIC number at all; and two items claiming the same RFC number. These are the register's defects. A unique identifier that is not unique is the one fatal defect, because uniqueness is the whole of the number's job: every later reference to a shared number is ambiguous.
- **Distribution-limitation policy.** Every item carrying a limitation notice, with the notice quoted verbatim and the policy outcome recorded beside it: *presumed not to apply to NIC handling*. This is the lab's centrepiece. The register shows the notice and shows that RFC 115's policy overrides it for NIC purposes.
- **Sequence independence.** How many adjacent pairs, read in NIC-number order, are out of issue order — stated plainly as expected and not a defect, and excluded from the defect count. RFC 115 says the number has no intrinsic meaning, "not even necessarily an indication of sequence of issue", so the point of this section is to demonstrate the policy rather than to flag anything.
- **Coverage.** Items by kind, the NIC number range in use, and runs of numbers inside that range the register does not hold, reported as **unassigned or unknown** rather than as missing documents.

The worked example is real and sits in this same batch. RFC 110, whose lab is `cmd/terminal110`, carries a disclaimer on its own first page: "This material has not been reviewed for public release and is intended only for use with the ARPA network. It should not be quoted or cited in any publication not related to the ARPA network." That is exactly the kind of statement RFC 115 presumes does not bind NIC handling, written three weeks before RFC 115 was issued. The register below quotes it and records the outcome.

RFC 115 describes no wire format, no octet layout and no state machine. It inspires an administrative tool rather than a protocol implementation: this lab audits a register instead of decoding a stream.

Two neighbouring labs audit document collections from different angles and are not duplicated here. `cmd/index84` audits RFC 84's catalogue of NWG/RFCs 1-80 for gaps and repeats within a declared series range. `cmd/guide100` audits RFC 100's categorisation guide for category consistency and index agreement. This lab checks neither a series range nor categories: it checks NIC number assignment and the distribution-limitation policy.

## Boundaries and tradeoffs

**Transcribed entries.** Nine of the twelve items in `scenario.json` are transcribed, their NIC number, RFC number, title and date read from the document's own first page in the archived text: NIC 5809 / RFC 110 (25 March 1971, with its disclaimer quoted verbatim, line breaks joined), NIC 5815 / RFC 111 (31 March 1971), NIC 5816 / RFC 112 (1 April 1971), NIC 5820 / RFC 113 (5 April 1971), NIC 5822 / RFC 115 (16 April 1971), NIC 5825 / RFC 116 (12 April 1971) and NIC 5826 / RFC 117 (7 April 1971). NIC 5480, "An NCP for the ARPA Network", dated 21 December 1970, is transcribed from RFC 115's own worked example of a coded catalogue statement. NIC 5639, "Natural Communication with Computers", is transcribed from the titleword-index example on RFC 115 page 4; that example prints no date, so its issue date of 1 February 1971 is mine.

**One correction to the brief this lab was built from.** That brief gave RFC 110 as NIC 5764. RFC 110's own header line reads `NIC: 5809`, and 5809 is what the register uses. The brief's other three numbers check out against the document headers: RFC 112 is NIC 5816, RFC 115 is NIC 5822, RFC 116 is NIC 5825.

**Constructed entries**, all marked "(constructed)" in their titles, exist so the checks have something to find and are mine, not RFC 115's content:

1. `transmittal-5822`, a letter sharing NIC 5822 with RFC 115. RFC 115 does say that a transmittal letter plus its revision material "constitute a separate document", which would earn its own number; giving it the same number is the deliberate defect.
2. `draft-policies-note` at NIC 5831, a report also claiming RFC 115, which produces the RFC-number clash.
3. `memo-awaiting-number`, a memo with no NIC number, which RFC 115 makes plausible: a number had to be obtained by calling the NIC, so an item could exist before it had one.

The out-of-order pair is **not** constructed. RFC 116 (NIC 5825) is dated 12 April 1971 and RFC 117 (NIC 5826) 7 April 1971: the higher number is the earlier document. That is a real 1971 example of exactly what RFC 115 warns about, and the tool reports it as expected rather than as a fault.

**The tool records a policy outcome and enforces nothing.** It does not redact, withhold, relicense or mark anything restricted. RFC 115 states a presumption about NIC handling in 1971; reproducing that presumption in a report is not legal advice about any document today, and a real inventory tool would have to resolve notices against the licences and agreements that actually govern it.

**A NIC number gap means nothing.** The gaps section reports 342 unheld numbers between 5480 and 5831 purely because this sample catalogues twelve items out of hundreds the NIC filed. RFC 115 assigns the number no meaning beyond uniqueness, so a gap is neither a missing document nor evidence that one existed. It is reported as unassigned or unknown, never as missing, and never as a defect.

**Date handling is pure.** Every date, including the register's as-of date, comes from the input and is parsed as `YYYY-MM-DD` in UTC. No system clock is read, so the same register always produces the same report. Durations, ages and "is this current" questions are therefore out of scope.

Duplicate NIC numbers, limitation notices and out-of-order issue are findings or observations, never errors. `plan` returns an error, and never panics, for: no items; more than 500 items; a blank item identifier; a duplicate item identifier; a blank title; a kind outside rfc, report, memo, article and letter; a NIC number that is zero or negative (omit the field when no number is assigned); an RFC number that is zero or negative where given; and an issue or as-of date that fails to parse. Unknown JSON fields, trailing JSON and input over 64 KiB are rejected by the CLI. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/niccat115 < cmd/niccat115/scenario.json
go test -race ./cmd/niccat115
go vet ./cmd/niccat115
go build ./cmd/niccat115
```

Actual executed Go output:

```json
{
  "as_of": "1971-04-16",
  "items": 12,
  "register": [
    {
      "nic": 5480,
      "nic_text": "5480",
      "id": "nic-5480",
      "kind": "report",
      "title": "An NCP for the ARPA Network",
      "issued": "1970-12-21"
    },
    {
      "nic": 5639,
      "nic_text": "5639",
      "id": "nic-5639",
      "kind": "article",
      "title": "Natural Communication with Computers",
      "issued": "1971-02-01"
    },
    {
      "nic": 5809,
      "nic_text": "5809",
      "id": "nic-5809",
      "kind": "rfc",
      "title": "Conventions for Using an IBM 2741 Terminal as a User Console for Access to Network Server Hosts",
      "rfc": 110,
      "issued": "1971-03-25",
      "notice": "This material has not been reviewed for public release and is intended only for use with the ARPA network. It should not be quoted or cited in any publication not related to the ARPA network.",
      "policy_outcome": "presumed not to apply to NIC handling"
    },
    {
      "nic": 5815,
      "nic_text": "5815",
      "id": "nic-5815",
      "kind": "rfc",
      "title": "Pressure from the Chairman",
      "rfc": 111,
      "issued": "1971-03-31"
    },
    {
      "nic": 5816,
      "nic_text": "5816",
      "id": "nic-5816",
      "kind": "rfc",
      "title": "User/Server Site Protocol Network HOST Questionnaire",
      "rfc": 112,
      "issued": "1971-04-01"
    },
    {
      "nic": 5820,
      "nic_text": "5820",
      "id": "nic-5820",
      "kind": "rfc",
      "title": "Network Activity Report: UCSB \u003c- -\u003e RAND",
      "rfc": 113,
      "issued": "1971-04-05"
    },
    {
      "nic": 5822,
      "nic_text": "5822",
      "id": "nic-5822",
      "kind": "rfc",
      "title": "Some Network Information Center Policies on Handling Documents",
      "rfc": 115,
      "issued": "1971-04-16"
    },
    {
      "nic": 5822,
      "nic_text": "5822",
      "id": "transmittal-5822",
      "kind": "letter",
      "title": "Transmittal letter filed with the handling-policies note (constructed)",
      "issued": "1971-04-16"
    },
    {
      "nic": 5825,
      "nic_text": "5825",
      "id": "nic-5825",
      "kind": "rfc",
      "title": "Structure of the May NWG Mtg.",
      "rfc": 116,
      "issued": "1971-04-12"
    },
    {
      "nic": 5826,
      "nic_text": "5826",
      "id": "nic-5826",
      "kind": "rfc",
      "title": "Some Comments on the Official Protocol",
      "rfc": 117,
      "issued": "1971-04-07"
    },
    {
      "nic": 5831,
      "nic_text": "5831",
      "id": "draft-policies-note",
      "kind": "report",
      "title": "Revised draft of the handling-policies note, circulated before issue (constructed)",
      "rfc": 115,
      "issued": "1971-04-14"
    },
    {
      "nic": null,
      "nic_text": "unassigned",
      "id": "memo-awaiting-number",
      "kind": "memo",
      "title": "Memo to the Network Working Group awaiting a NIC number (constructed)",
      "issued": "1971-04-15"
    }
  ],
  "duplicate_nic_numbers": [
    {
      "nic": 5822,
      "ids": [
        "nic-5822",
        "transmittal-5822"
      ],
      "titles": [
        "Some Network Information Center Policies on Handling Documents",
        "Transmittal letter filed with the handling-policies note (constructed)"
      ]
    }
  ],
  "items_without_a_nic_number": [
    {
      "nic": null,
      "nic_text": "unassigned",
      "id": "memo-awaiting-number",
      "kind": "memo",
      "title": "Memo to the Network Working Group awaiting a NIC number (constructed)",
      "issued": "1971-04-15"
    }
  ],
  "rfc_number_clashes": [
    {
      "rfc": 115,
      "ids": [
        "nic-5822",
        "draft-policies-note"
      ],
      "titles": [
        "Some Network Information Center Policies on Handling Documents",
        "Revised draft of the handling-policies note, circulated before issue (constructed)"
      ]
    }
  ],
  "register_defects": 3,
  "limitation_notices": [
    {
      "nic": "5809",
      "id": "nic-5809",
      "title": "Conventions for Using an IBM 2741 Terminal as a User Console for Access to Network Server Hosts",
      "notice": "This material has not been reviewed for public release and is intended only for use with the ARPA network. It should not be quoted or cited in any publication not related to the ARPA network.",
      "policy_outcome": "presumed not to apply to NIC handling"
    }
  ],
  "policy_note": "RFC 115: any statement carried by a submitted document that seems to imply a limitation on distribution, quotation or citation is presumed not to apply to its handling by the Network Information Center. The register records the notice verbatim and records that outcome. It enforces nothing.",
  "out_of_issue_order": [
    {
      "lower_nic": 5822,
      "lower_title": "Transmittal letter filed with the handling-policies note (constructed)",
      "lower_issued": "1971-04-16",
      "higher_nic": 5825,
      "higher_title": "Structure of the May NWG Mtg.",
      "higher_issued": "1971-04-12"
    },
    {
      "lower_nic": 5825,
      "lower_title": "Structure of the May NWG Mtg.",
      "lower_issued": "1971-04-12",
      "higher_nic": 5826,
      "higher_title": "Some Comments on the Official Protocol",
      "higher_issued": "1971-04-07"
    }
  ],
  "out_of_issue_order_count": 2,
  "out_of_issue_order_note": "Expected, not a defect. RFC 115: the serial number has no intrinsic meaning, not even necessarily an indication of sequence of issue. These pairs are excluded from the register defect count.",
  "items_by_kind": [
    {
      "kind": "article",
      "count": 1
    },
    {
      "kind": "letter",
      "count": 1
    },
    {
      "kind": "memo",
      "count": 1
    },
    {
      "kind": "report",
      "count": 2
    },
    {
      "kind": "rfc",
      "count": 7
    }
  ],
  "lowest_nic": 5480,
  "highest_nic": 5831,
  "nic_number_gaps": [
    {
      "from": 5481,
      "to": 5638,
      "count": 158
    },
    {
      "from": 5640,
      "to": 5808,
      "count": 169
    },
    {
      "from": 5810,
      "to": 5814,
      "count": 5
    },
    {
      "from": 5817,
      "to": 5819,
      "count": 3
    },
    {
      "from": 5821,
      "to": 5821,
      "count": 1
    },
    {
      "from": 5823,
      "to": 5824,
      "count": 2
    },
    {
      "from": 5827,
      "to": 5830,
      "count": 4
    }
  ],
  "nic_numbers_unassigned_or_unknown": 342,
  "nic_number_gap_note": "Unassigned or unknown, not missing documents. A NIC number this register does not hold may never have been assigned, or may belong to an item outside this catalogue; the numbers carry no meaning."
}
```

Twelve items, three register defects: NIC 5822 shared by two items, one item with no NIC number, and RFC 115 claimed by two. Two adjacent pairs are out of issue order and neither is counted as a defect. One limitation notice is quoted with its policy outcome.

Tests are in `model_test.go` and are table-driven: the shared NIC number reported with both titles, the limitation notice quoted verbatim with its outcome recorded and explicitly not counted as a defect, the out-of-order pair counted while the defect count stays zero, gap runs reported as unassigned with a note that refuses to call them missing, counts by kind and numeric filing order with unassigned items last, two items claiming one RFC number, every rejection listed above, 500 items accepted, HTML escaping of a hostile notice and title, and the CLI's unknown-field and JSON paths.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc115/) is static saved Go output, not a live backend. Source, tests and instructions: https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register
