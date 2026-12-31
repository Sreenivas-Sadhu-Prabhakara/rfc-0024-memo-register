# RFC 227 — Data transfer rates (Rand/UCLA)

Rand/UCLA transfer observations show roughly doubled sending throughput with larger blocks and describe host-side disk contention, scheduling, interrupt handling and spooling as bottlenecks. Measurements were taken under particular nighttime conditions and some receive byte counts were estimated. Modern performance comparisons must preserve assumptions and distinguish application goodput from link capacity.

## Applications

- Compare banking batch payload goodput.
- Normalize cloud transfer benchmark units.
- Explore blocking and host overhead effects.

## Selected exercise and tradeoffs

Offline exact rational payload-goodput calculator: records times bytes per record times eight divided by elapsed milliseconds, converted to bits/second. Reject nonpositive inputs and record/byte counts over one billion as resource policies. Use math/big to avoid multiplication overflow. This is payload goodput, not wire throughput or a live benchmark. A rational result avoids rounding but cannot remove measurement uncertainty.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC227",
  "title": "Data transfer rates (Rand/UCLA)",
  "authors": [
    "J.F. Heafner",
    "E. Harslem"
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
    "RFC113"
  ],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC227",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc227.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc227.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/rates227
go test -race ./cmd/rates227
go vet ./cmd/rates227
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
"16288"
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc227/). Saved output and explanation only; no live Go backend. Next numerical RFC: **228**.
