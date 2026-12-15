# RFC 118: Recommendations for facility documentation

Richard Watson of the Stanford Research Institute Augmentation Research Center wrote this note on 16 April 1971, as NIC 5830. It is not a protocol. It is an editorial standard: for every service a site offered the Network, the site owed the Network a *functional document* in the sense RFC 115 had just defined, and the note lists what had to be in it. Two classes of information, the second of them in three types, plus instructions on how to get help, plus one line that still catches documentation out today.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc118.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc118.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author R.W. Watson; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

RFC 118 cites, with their NIC numbers, RFC 115 (NIC 5822) for functional documents and their update procedures, RFC 74 (NIC 5417) and RFC 105 (NIC 5775) as examples of system-programmer information, and the *ARPA Network Current Guides to Network Facilities* (NIC 5148), which BBN was collecting, as the right home for administrative access information such as charge numbers. The RFC 105 lab in this repository is [`cmd/rje105`](../rje105) and the RFC 115 lab is [`cmd/niccat115`](../niccat115).

## Applications and exercise

API documentation completeness gates, where an endpoint reference is accepted in place of an inlined schema but a missing auth section is not; onboarding-document audits that have to tell "we deliberately have no staging environment" from nobody having written the section; runbook and service-catalogue reviews that check each service has an owner, an escalation path and a stated "nothing special here" where that is the truth. Selected: a facility documentation completeness checker. It takes a list of facilities, each with its server site and the sections its functional document actually contains, and reports what is present, what is present by reference, and what is missing.

RFC 118 inspires an administrative tool rather than a wire protocol: there is nothing here to encode, decode or transmit, and the only thing being checked is whether a document says what the Network was promised it would say.

The system-programmer part (class i) may be written out in full or supplied by reference to a protocol document common to several facilities, but all information required &mdash; connection socket numbers, message formats and character set information &mdash; must be reachable one way or the other. The checker therefore keeps three states apart: `present`, `by_reference` (naming the document) and `missing`. A reference is compliance; a gap is not. Where a facility references a document, the checker verifies that document is among those supplied and reports a *dangling reference* when it is not.

The user part (class ii) comes in three types: (a) unique to Network users, (b) shared between Network users and the server site's own users, (c) unique to one Network user site. RFC 118 assigns type (c) to the *user site*, which prepares it from what the server site provides &mdash; its example is the keying conventions needed to send certain codes. A missing type (c) is therefore reported in its own category, with a note saying whose work it is: it is not a server omission the way a missing socket number is.

The subtle check is the last paragraph of the note's first section. Even where nothing about the facility differs for a Network user as opposed to a server site user, *that fact must be stated explicitly*, to avoid confusion or uncertainty. So a facility claiming no special conventions is compliant only if it says so; a facility that is simply silent is not, and the two land in different categories. Across facilities the checker also reports a completeness score, the elements most often missing, and every dangling reference.

## Boundaries and tradeoffs

The checker judges presence, never quality or truth. It cannot read a section, so it cannot tell a correct socket number from a wrong one, a current message format from one two revisions stale, or a help instruction that reaches a staffed desk from one naming somebody who left. A facility can score 100% on a document that is wholly wrong. Presence is the only claim made.

The required-element list comes from the input rather than being hard-coded, so the same tool can check a modern document set; the sample uses the seven elements RFC 118 names. An element key absent from a facility's map counts as missing, so a sparse input is not silently treated as compliant. The completeness score counts present plus by-reference over the required count, which means a missing type (c) does lower the score even though it is reported apart from the server's own gaps; the alternative, excluding it, would have made two facilities with different documents score identically. The cross-facility missing tally covers only server-side gaps, with type (c) counted separately. Ties in that tally are broken by element name ascending, so the ranking never depends on Go's map order.

The sample facilities: *Remote job entry and output retrieval* at UCSB is drawn from RFC 105, which RFC 118 names as an example of system-programmer information, and the *On-line system* at UCSB is drawn from RFC 74, cited the same way; their element states are my reading, not a line-by-line audit of either note. The document list quotes the four documents RFC 118 itself cites, with the NIC numbers it gives. The *Logger service* at SRI-ARC, the *Batch service* at UCLA-NMC and the *Interactive terminal service* at Utah are constructed by me to exercise the dangling reference, the silent facility and the ordinary gap; so is the "Common host-host protocol document" the logger entry points at, which deliberately does not exist. No scores, verdicts or compliance states in the sample are historical facts about those sites. This is an educational model, not a survey of 1971 documentation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/facdoc118 < cmd/facdoc118/scenario.json
go test -race ./cmd/facdoc118
go vet ./cmd/facdoc118
go build ./cmd/facdoc118
```

Actual executed Go output:

```json
{
  "required_elements": [
    "connection socket numbers",
    "message formats",
    "character set information",
    "user information type (a)",
    "user information type (b)",
    "user information type (c)",
    "instructions for help"
  ],
  "documents": [
    "RFC 74, NIC (5417)",
    "RFC 105, NIC (5775)",
    "RFC 115, NIC (5822)",
    "ARPA Network Current Guides to Network Facilities, NIC (5148)"
  ],
  "facilities": [
    {
      "name": "Remote job entry and output retrieval",
      "site": "University of California, Santa Barbara",
      "present": [
        "connection socket numbers",
        "message formats",
        "character set information",
        "user information type (a)",
        "user information type (b)",
        "instructions for help"
      ],
      "present_by_reference": [],
      "missing": [],
      "user_site_gaps": [
        "user information type (c)"
      ],
      "user_site_note": "type (c) is the user site's responsibility to prepare from what the server site supplies; its absence from the server document is not a server omission",
      "dangling_references": [],
      "network_conventions": "documented",
      "network_conventions_verdict": "documents conventions unique to Network users",
      "network_conventions_satisfied": true,
      "required_elements": 7,
      "covered_elements": 6,
      "completeness_score": 0.8571428571428571
    },
    {
      "name": "On-line system",
      "site": "University of California, Santa Barbara",
      "present": [
        "user information type (a)",
        "user information type (b)",
        "user information type (c)",
        "instructions for help"
      ],
      "present_by_reference": [
        {
          "element": "connection socket numbers",
          "document": "RFC 74, NIC (5417)"
        },
        {
          "element": "message formats",
          "document": "RFC 74, NIC (5417)"
        },
        {
          "element": "character set information",
          "document": "RFC 74, NIC (5417)"
        }
      ],
      "missing": [],
      "user_site_gaps": [],
      "dangling_references": [],
      "network_conventions": "documented",
      "network_conventions_verdict": "documents conventions unique to Network users",
      "network_conventions_satisfied": true,
      "required_elements": 7,
      "covered_elements": 7,
      "completeness_score": 1
    },
    {
      "name": "Logger service",
      "site": "Stanford Research Institute, Augmentation Research Center",
      "present": [
        "message formats",
        "user information type (b)",
        "user information type (c)",
        "instructions for help"
      ],
      "present_by_reference": [
        {
          "element": "connection socket numbers",
          "document": "Common host-host protocol document",
          "dangling": true
        }
      ],
      "missing": [
        "character set information",
        "user information type (a)"
      ],
      "user_site_gaps": [],
      "dangling_references": [
        {
          "facility": "Logger service",
          "element": "connection socket numbers",
          "document": "Common host-host protocol document"
        }
      ],
      "network_conventions": "none_stated",
      "network_conventions_verdict": "explicitly states there are no special conventions for a Network user",
      "network_conventions_satisfied": true,
      "required_elements": 7,
      "covered_elements": 5,
      "completeness_score": 0.7142857142857143
    },
    {
      "name": "Batch service",
      "site": "University of California, Los Angeles, Network Measurement Center",
      "present": [
        "connection socket numbers",
        "message formats",
        "user information type (a)",
        "user information type (b)",
        "user information type (c)"
      ],
      "present_by_reference": [],
      "missing": [
        "character set information",
        "instructions for help"
      ],
      "user_site_gaps": [],
      "dangling_references": [],
      "network_conventions": "silent",
      "network_conventions_verdict": "silent on special Network-user conventions; RFC 118 asks that the absence of any be stated explicitly",
      "network_conventions_satisfied": false,
      "required_elements": 7,
      "covered_elements": 5,
      "completeness_score": 0.7142857142857143
    },
    {
      "name": "Interactive terminal service",
      "site": "University of Utah",
      "present": [
        "connection socket numbers",
        "character set information",
        "user information type (a)",
        "user information type (b)",
        "user information type (c)"
      ],
      "present_by_reference": [],
      "missing": [
        "message formats",
        "instructions for help"
      ],
      "user_site_gaps": [],
      "dangling_references": [],
      "network_conventions": "none_stated",
      "network_conventions_verdict": "explicitly states there are no special conventions for a Network user",
      "network_conventions_satisfied": true,
      "required_elements": 7,
      "covered_elements": 5,
      "completeness_score": 0.7142857142857143
    }
  ],
  "most_often_missing": [
    {
      "element": "character set information",
      "facilities_missing_it": 2
    },
    {
      "element": "instructions for help",
      "facilities_missing_it": 2
    },
    {
      "element": "message formats",
      "facilities_missing_it": 1
    },
    {
      "element": "user information type (a)",
      "facilities_missing_it": 1
    }
  ],
  "dangling_references": [
    {
      "facility": "Logger service",
      "element": "connection socket numbers",
      "document": "Common host-host protocol document"
    }
  ],
  "silent_on_network_conventions": [
    "Batch service"
  ],
  "awaiting_user_site_type_c": [
    "Remote job entry and output retrieval"
  ]
}
```

The `-html` flag renders the same report as a page: `go run ./cmd/facdoc118 -html < cmd/facdoc118/scenario.json > docs/rfc118/index.html`. Tests are in `model_test.go` and cover a reference counted as compliant yet kept distinct from present-in-full, a dangling reference naming the document it cannot find, silence distinguished from an explicit statement that there are no special conventions, a type (c) gap in its own category with the responsibility note, an exact completeness score, the most-often-missing ranking including a tie, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc118/) is static saved Go output, not a live backend.
