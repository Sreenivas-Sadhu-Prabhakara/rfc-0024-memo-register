# RFC 51: Proposal for a Network Interchange Language

M. Elie circulated this memo on 4 May 1970, proposing NIL, a high level programming language for the ARPA network. Its central idea is an abstract Network Machine: a HOST always talks to the Network Machine in the same language, however the real remote HOST is configured. Elie compares the idea to UNCOL, proposed in 1958 and never implemented, and divides NIL into four sublanguages. Section 1.2.4 then states the rule this lab checks: a complete "program descriptor" contains four distinct sections, environment, data declaration, control and operation. A fifth, identification, section is deliberately omitted because it belongs to the log-in and socket-grabbing part of initialization.

## Official record

[Official text (PDF)](https://www.rfc-editor.org/rfc/rfc51.pdf); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc51.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed.

RFC 51 is PDF-only: the RFC Editor publishes no plain-text rendering, so the memo exists only as a scan of the 1970 typescript. All 19 rendered pages were inspected as page images for this upgrade, in addition to the OCR transcript. The scan is legible throughout. OCR mangles the hand-drawn metalanguage on pages 12, 14, 17 and 19 — circled operators, braces, subscripts and superscripts — but those pages read clearly as images; only a few hand-inked symbols in the floating-point and packed-decimal rules remain genuinely ambiguous.

These are historical documents and not production protocol recommendations.

## Applications and exercise

Bank API contract checklists; cloud workload descriptors; distributed front-end placement documentation. Selected: check that a program descriptor includes all four nonblank sections named in section 1.2.4.

The lab now reports over a set of named descriptors in one run, so the hosted page shows a complete descriptor beside several incomplete ones rather than a single verdict.

## Boundaries and tradeoffs

Completeness of prose is easy to check, but does not establish semantic correctness. No NIL parser, interpreter, bead encoding or portable execution is implemented: the memo's beads, control fields, VECTOR and PLEX structures, metalanguage and worked SQUARE object are all read for grounding and none of them are modelled. No binary grammar is inferred from the scan, both because the bit-level rules on pages 11, 12 and 19 carry hand-inked symbols that cannot be read with confidence, and because inferring a grammar is outside this exercise.

Modelling choices added by this upgrade: a section counts as present only when it holds non-whitespace text, which is the rule the original lab already applied and is now visible on the page as a named case; descriptor names must be unique, trimmed and 1..100 bytes, and a run carries 1..20 descriptors, matching the other labs in this repository. The four section names are reported in the order RFC 51 lists them.

This is an educational model inspired by a historical document, not standards compliance or a production protocol recommendation.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/descriptor51 < cmd/descriptor51/scenario.json
go test -race ./cmd/descriptor51
go vet ./cmd/descriptor51
go build ./cmd/descriptor51
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Complete descriptor offered by a server HOST",
      "present_sections": [
        "environment",
        "data",
        "control",
        "operations"
      ],
      "missing_sections": [],
      "complete": true
    },
    {
      "name": "Front-End transfer, operation section omitted",
      "present_sections": [
        "environment",
        "data",
        "control"
      ],
      "missing_sections": [
        "operations"
      ],
      "complete": false
    },
    {
      "name": "Network Machine is server, so it defines only data and environment",
      "present_sections": [
        "environment",
        "data"
      ],
      "missing_sections": [
        "control",
        "operations"
      ],
      "complete": false
    },
    {
      "name": "Reserved headings with no content are not sections",
      "present_sections": [
        "data",
        "operations"
      ],
      "missing_sections": [
        "environment",
        "control"
      ],
      "complete": false
    }
  ],
  "total": 4,
  "complete_count": 1
}
```

Regenerate the hosted page with:

```sh
go run ./cmd/descriptor51 -html < cmd/descriptor51/scenario.json > docs/rfc51/index.html
```

Tests live in `model_test.go` (section classification in memo order, whitespace-only sections, descriptor independence, totals, and every rejected name and count) and `main_test.go` (the committed sample's computed values, the `-html` report, malformed JSON, a bare array, unknown fields, trailing JSON, the 64 KiB bound, a stray positional argument, output write failure and HTML escaping).

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc51/) is static saved Go output, not a live backend.
