# RFC 78: NCP Status Report: UCSB/RAND

Harslem, Heafner and White reported in 1970 that UCSB and RAND had run console-to-console validation of their Network Control Programs against the Document #1 protocol. Both NCPs responded as specified. The few problems uncovered belonged to RAND's Network Services Program, the layer joining its video graphics consoles to the NCP, and concerned data format conversion and the human-factors side of displaying status information. Both sites offered to verify NCPs with other sites and planned further exercises in data reconfiguration and file transmission.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc78.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc78.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank inter-branch interface certification registers; cloud cross-region interoperability matrices; partner API conformance tracking across vendors. Selected: a cross-site NCP checkout register that records validation exercises between site pairs, states whether each NCP conformed, files every defect against the component that owns it (ncp / nsp / other), and shows which named site pairs remain untested.

## Boundaries and tradeoffs

Administrative register only; it implements no part of NCP, opens no connection and contacts no host. Site, document, component and category labels are unauthenticated input, and no conformance test is executed, so "conformed" means only that the input recorded no NCP defect for that exercise. An untested pair means no exercise was supplied for it, never that a site is faulty. Pairs are unordered and keyed with the document, so the same two sites may appear once per document. Does not model Document #1 message formats, console or NSP behaviour, defect severity, dates or remediation workflow. Educational model, not historical compliance or a reconstruction of what UCSB and RAND actually logged. Sample input in `exercises.json` can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/checkout78 < cmd/checkout78/exercises.json
go test -race ./cmd/checkout78
go vet ./cmd/checkout78
go build ./cmd/checkout78
```

Actual executed Go output:

```json
{
  "results": [
    {
      "pair": "RAND / UCSB",
      "document": "Document #1",
      "outcome": "Console-to-console validation; both NCPs responded as specified.",
      "defects": [
        {
          "summary": "NSP mishandled data format conversion for console input",
          "component": "nsp",
          "category": "data format conversion"
        },
        {
          "summary": "Status information display confused the console operator",
          "component": "nsp",
          "category": "human factors"
        }
      ],
      "ncp_defects": 0,
      "nsp_defects": 2,
      "other_defects": 0,
      "ncp_conformed": true
    },
    {
      "pair": "RAND / SRI",
      "document": "Document #1",
      "outcome": "Connection established; one NCP control command handled out of specification.",
      "defects": [
        {
          "summary": "NCP accepted a control command with a reserved opcode",
          "component": "ncp",
          "category": "protocol conformance"
        },
        {
          "summary": "Operator log lacked the socket numbers needed to trace the failure",
          "component": "other",
          "category": "human factors"
        }
      ],
      "ncp_defects": 1,
      "nsp_defects": 0,
      "other_defects": 1,
      "ncp_conformed": false
    },
    {
      "pair": "UCLA / UCSB",
      "document": "Document #1",
      "outcome": "Clean run; no defects observed on either side.",
      "defects": [],
      "ncp_defects": 0,
      "nsp_defects": 0,
      "other_defects": 0,
      "ncp_conformed": true
    },
    {
      "pair": "RAND / UCSB",
      "document": "Data reconfiguration exercise",
      "outcome": "Planned follow-up exercise; NCPs conformed, reconfiguration service incomplete.",
      "defects": [
        {
          "summary": "Reconfiguration service rejected a declared record descriptor",
          "component": "other",
          "category": "data format conversion"
        }
      ],
      "ncp_defects": 0,
      "nsp_defects": 0,
      "other_defects": 1,
      "ncp_conformed": true
    }
  ],
  "sites": [
    "RAND",
    "SRI",
    "UCLA",
    "UCSB"
  ],
  "validated_pairs": [
    "RAND / SRI",
    "RAND / UCSB",
    "UCLA / UCSB"
  ],
  "untested_pairs": [
    "RAND / UCLA",
    "SRI / UCLA",
    "SRI / UCSB"
  ],
  "defects_by_component": [
    {
      "label": "ncp",
      "count": 1
    },
    {
      "label": "nsp",
      "count": 2
    },
    {
      "label": "other",
      "count": 2
    }
  ],
  "defects_by_category": [
    {
      "label": "data format conversion",
      "count": 2
    },
    {
      "label": "human factors",
      "count": 2
    },
    {
      "label": "protocol conformance",
      "count": 1
    }
  ],
  "total_defects": 5,
  "ncp_conforming_exercises": 3
}
```

Tests are in model_test.go and exercise valid aggregation, unordered-pair order independence and every rejection: empty or oversized exercise lists, a site paired with itself, blank or padded names, unknown defect components, and duplicate exercises for the same pair and document. Regenerate the page with `go run ./cmd/checkout78 -html < cmd/checkout78/exercises.json > docs/rfc78/index.html`; CI checks the committed page still matches.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc78/) is static saved Go output, not a live backend.
