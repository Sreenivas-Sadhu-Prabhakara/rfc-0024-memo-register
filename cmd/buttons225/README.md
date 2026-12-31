# RFC 225 — Rand/UCSB network graphics experiment

The Rand/UCSB experiment connected tablet-driven graphical consoles to OLS, separating feedback/output areas from connection controls, operator buttons and character input. It reports an experiment still being refined, not a finalized graphics protocol. Modern adapters need clear coordinate and action boundaries before invoking any remote function.

## Applications

- Test banking operations console button geometry.
- Lint cloud dashboard action maps.
- Teach tablet-to-command adapters.

## Selected exercise and tradeoffs

Offline rectangular button hit tester over a fictional 1000 by 1000 coordinate canvas. Validate every nonempty unique button and all nonoverlapping half-open rectangles before selecting the action at a point. Reject out-of-bounds points and overlapping layouts. No display generation, tablet driver, OLS byte mapping or network actions. Rejecting overlap avoids order-dependent action selection but disallows layered UI controls.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC225",
  "title": "Rand/UCSB network graphics experiment",
  "authors": [
    "E. Harslem",
    "R. Stoughton"
  ],
  "format": [
    "TEXT",
    "HTML"
  ],
  "page_count": "5",
  "pub_status": "UNKNOWN",
  "status": "UNKNOWN",
  "source": "Legacy",
  "abstract": "",
  "pub_date": "September 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [
    "RFC74"
  ],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC225",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc225.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc225.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/buttons225
go test -race ./cmd/buttons225
go vet ./cmd/buttons225
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
"CONNECT-DEMO"
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc225/). Saved output and explanation only; no live Go backend. Next numerical RFC: **226**.
