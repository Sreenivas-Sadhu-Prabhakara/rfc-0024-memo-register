# RFC 106: User/Server Site Protocol Network Host Questionnaire

T.C. O'Sullivan of RDS circulated this note on 3 March 1971 for the USER/SERVER SITE PROTOCOL Committee. It carries a blank ten-question form to the Technical Liaison contact at each HOST site, asking how that system handles keyboard terminals, so that implementers of early versions of TELNET and the committee drafting a full TELNET protocol specification would know what the hosts actually did. A committee member -- Bob Long (SDC), John Melvin (SRI/ARC), Ed Meyer (MIT/MAC) or O'Sullivan himself -- would telephone each site within days to record the answers, and a separate questionnaire was to be filled out for each HOST directly interfaced to an IMP. The note states that the results will be tabulated and distributed as an RFC.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc106.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc106.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

Author attribution agrees between the two records, with a difference only in the form of the name: the RFC Editor's authors field gives **T.C. O'Sullivan**, while the document's own header signs **Thomas O'Sullivan / RDS**, dated 3 March 1971 under NIC 5776. The same O'Sullivan appears in the note's own list of committee members, alongside Bob Long, John Melvin and Ed Meyer, who are credited as committee members rather than as authors. No other name is attached to the document, and the archived machine-readable copy adds only a 5/97 transcription note by S.M.H.

## Applications and exercise

A capability survey across a fleet of machines, where each returned form has to be checked for gaps before the fleet picture means anything; a terminal or client compatibility matrix, where the useful output is which combinations are implemented and which are simply not available; a compliance or readiness questionnaire whose administrator needs a chase list more than a summary.

Selected: the tabulator the note promises. It takes the invited sites, each with the HOSTs it was asked about, and the forms returned, then reports per form whether it is complete and which required answers are missing, tabulates the four structured questions across all forms, and lists the invited HOSTs that have not replied at all.

The four questions modelled are question 1 (keyboard input handled a line at a time, a character at a time, or both, with an explanation required when "both" is chosen), question 2 (maximum buffer size in characters for input of a physical line and for output to a terminal, printer or screen), question 3 (for each of CR, LF, NL and CR,LF, whether the convention is implemented, the key is not available, or the key is available but has no meaning, recorded against the terminal type the form names), and question 4 (the special character or characters used to awaken a process during data entry). Questions 5 to 10 ask for free prose and are not modelled.

RFC 106 inspires an administrative tool rather than a wire protocol: it specifies no bits on any line, only a form and a promise to tabulate it, so the lab implements survey bookkeeping, not TELNET.

## Boundaries and tradeoffs

**The answers in `scenario.json` are illustrative, not historical.** RFC 106 contains the blank questionnaire only; it carries no site's replies, and the promised tabulation RFC is not this document. The installation and system names are the era's, but every answer -- every buffer size, keying status, wake-up character and preparer line -- was invented for this lab and is not a record of what any installation reported.

Median rule: for an even number of responses the median is the lower of the two middle values, which keeps the statistic an exact character count that some system actually reported rather than a half character. All buffer statistics use integer arithmetic; there is no mean.

Completeness is judged structurally. The tool sees that an answer is absent, not whether an answer that is present is true, consistent with the system it describes, or what the site would have said on the telephone. A blank keying status is the form's own "leave it blank" and counts as not answered; "not available" and "no meaning" are answers, not gaps. Incomplete forms and silent HOSTs are findings, not errors, because chasing them is the work the survey exists to produce.

Mine, not the document's: the status vocabulary `implemented` / `unavailable` / `meaningless` / blank, the mode values `line` / `character` / `both`, the 1..65535 character bound on a buffer size, the limits of 100 invited sites, 20 HOSTs per site and 100 responses, the decision to treat a blank terminal type as a missing question 3 answer, and the lower-median rule. RFC 106 states none of these. The model also records one terminal type per form, where the paper form invites further terminal types on the back of the page.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/survey106 < cmd/survey106/scenario.json
go test -race ./cmd/survey106
go vet ./cmd/survey106
go build ./cmd/survey106
```

Actual executed Go output:

```json
{
  "invited_hosts": 7,
  "responses_received": 5,
  "incomplete_responses": 1,
  "findings": [
    {
      "site": "UCLA",
      "host": "SIGMA 7",
      "prepared_by": "Technical Liaison, UCLA",
      "complete": true,
      "missing": []
    },
    {
      "site": "SRI",
      "host": "SDS 940",
      "prepared_by": "Technical Liaison, SRI",
      "complete": true,
      "missing": []
    },
    {
      "site": "UCSB",
      "host": "IBM 360/75",
      "prepared_by": "Technical Liaison, UCSB",
      "complete": true,
      "missing": []
    },
    {
      "site": "Utah",
      "host": "PDP-10",
      "prepared_by": "Technical Liaison, Utah",
      "complete": true,
      "missing": []
    },
    {
      "site": "BBN",
      "host": "PDP-10 (TENEX)",
      "prepared_by": "Technical Liaison, BBN",
      "complete": false,
      "missing": [
        "question 1 explanation for a both answer",
        "question 3 NL",
        "question 4 wake-up characters"
      ]
    }
  ],
  "question_1_modes": {
    "line_at_a_time": 2,
    "character_at_a_time": 2,
    "both": 1
  },
  "question_2_input_buffer": {
    "min_chars": 80,
    "max_chars": 200,
    "median_chars": 150
  },
  "question_2_output_buffer": {
    "min_chars": 72,
    "max_chars": 255,
    "median_chars": 132
  },
  "question_3_keying": [
    {
      "key": "CR",
      "implemented": 5,
      "unavailable": 0,
      "meaningless": 0,
      "not_answered": 0
    },
    {
      "key": "LF",
      "implemented": 3,
      "unavailable": 1,
      "meaningless": 1,
      "not_answered": 0
    },
    {
      "key": "NL",
      "implemented": 1,
      "unavailable": 3,
      "meaningless": 0,
      "not_answered": 1
    },
    {
      "key": "CR,LF",
      "implemented": 3,
      "unavailable": 1,
      "meaningless": 1,
      "not_answered": 0
    }
  ],
  "question_4_wake_up_characters": [
    {
      "character": "ATTN",
      "sites": [
        "UCSB"
      ]
    },
    {
      "character": "break",
      "sites": [
        "UCLA"
      ]
    },
    {
      "character": "control C",
      "sites": [
        "SRI",
        "Utah"
      ]
    },
    {
      "character": "control Z",
      "sites": [
        "Utah"
      ]
    }
  ],
  "hosts_not_responded": [
    {
      "site": "UCLA",
      "host": "IBM 360/91"
    },
    {
      "site": "MIT",
      "host": "GE 645 (Multics)"
    }
  ]
}
```

Regenerate the page with `go run ./cmd/survey106 -html < cmd/survey106/scenario.json > docs/rfc106/index.html`.

Tests are in model_test.go and cover a "both" answer with and without its explanation, the median over even, odd and single response counts, a site with two HOSTs where only one replied, keying counts split across implemented, unavailable, meaningless and not answered, two sites sharing a wake-up character, a missing terminal type and wake-up list reported as findings, the maximum accepted response count, HTML escaping, and every rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc106/) is static saved Go output, not a live backend.
