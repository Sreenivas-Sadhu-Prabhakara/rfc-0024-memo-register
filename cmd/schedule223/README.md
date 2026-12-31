# RFC 223 — Network Information Center schedule for network users

The NIC announced a temporary weekday schedule with a Tuesday morning exception, a midday outage, irregular evening service and irregular weekends. It distinguishes advertised windows from dependable availability. This administrative historical schedule is not a current service promise; the useful modern pattern is explicit regular/irregular/closed classification.

## Applications

- Model banking sandbox support windows.
- Explain cloud maintenance exceptions.
- Test service-calendar boundary behavior.

## Selected exercise and tradeoffs

Offline wall-clock schedule classifier taking a weekday and minute-of-day in the historical schedule’s local clock. Tuesday 08:00 opening overrides the other weekday 05:00 opening. Half-open intervals classify regular, irregular or closed. No timezone conversion, DST inference, live health, credentials or login automation. Classification describes the historical plan only.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC223",
  "title": "Network Information Center schedule for network users",
  "authors": [
    "J.T. Melvin",
    "R.W. Watson"
  ],
  "format": [
    "TEXT",
    "HTML"
  ],
  "page_count": "4",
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
  "doi": "10.17487/RFC223",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc223.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc223.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/schedule223
go test -race ./cmd/schedule223
go vet ./cmd/schedule223
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
"closed"
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc223/). Saved output and explanation only; no live Go backend. Next numerical RFC: **224**.
