# RFC 222 — Subject: System programmer's workshop

The system programmer workshop sought operational TELNET participants, stable hosts, support personnel on call and systematic exercise of the connection matrix. It combines exploratory use with specific reports feeding later review sessions. The historical page footer incorrectly says RFC220; the document is RFC222. Modern interoperability workshops benefit from explicit directional coverage.

## Applications

- Plan banking partner API interoperability checks.
- Audit cloud region connectivity test coverage.
- Coordinate a networking workshop test matrix.

## Selected exercise and tradeoffs

Offline directed-pair coverage auditor. For unique nonblank host IDs, enumerate all non-self source/destination pairs and report those absent from supplied success evidence. Reject unknown endpoints and self-pairs, deduplicate evidence. At most 100 hosts. A success record is caller evidence, not an executed probe or availability guarantee. The audit is quadratic and intentionally small.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC222",
  "title": "Subject: System programmer's workshop",
  "authors": [
    "R.M. Metcalfe"
  ],
  "format": [
    "TEXT",
    "HTML"
  ],
  "page_count": "2",
  "pub_status": "UNKNOWN",
  "status": "UNKNOWN",
  "source": "Legacy",
  "abstract": "",
  "pub_date": "September 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [
    "RFC212"
  ],
  "updated_by": [
    "RFC234"
  ],
  "see_also": [],
  "doi": "10.17487/RFC222",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc222.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc222.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/matrix222
go test -race ./cmd/matrix222
go vet ./cmd/matrix222
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
[{"From":"cloud-demo","To":"bank-demo"}]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc222/). Saved output and explanation only; no live Go backend. Next numerical RFC: **223**.
