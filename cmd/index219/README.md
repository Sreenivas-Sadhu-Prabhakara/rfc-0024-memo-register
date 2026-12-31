# RFC 219 — User's View of the Datacomputer

The September 1971 Datacomputer design separates descriptions from stored records, exposes named fields and record streams, and emphasizes selecting small subsets near the data instead of transmitting huge files over narrow links. Index maintenance must track changed records. Modern databases and APIs still benefit from predicate pushdown and structure-independent access.

## Applications

- Filter banking records near storage.
- Demonstrate cloud API predicate pushdown.
- Test stale-index prevention in a cache.

## Selected exercise and tradeoffs

In-memory indexed record store with stable string IDs and a single indexed State field. Upsert removes stale index entries before replacing records; querying returns sorted IDs. Validate nonblank IDs/state before mutation. Limit 1000 distinct records; no persistence, query language, access control or full DCAM implementation. An index speeds matching but consumes memory and needs consistent updates.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC219",
  "title": "User's View of the Datacomputer",
  "authors": [
    "R. Winter"
  ],
  "format": [
    "TEXT",
    "HTML"
  ],
  "page_count": "7",
  "pub_status": "UNKNOWN",
  "status": "UNKNOWN",
  "source": "Legacy",
  "abstract": "",
  "pub_date": "September 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC219",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc219.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc219.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/index219
go test -race ./cmd/index219
go vet ./cmd/index219
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
["payment-demo-1"]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc219/). Saved output and explanation only; no live Go backend. Next numerical RFC: **220**.
