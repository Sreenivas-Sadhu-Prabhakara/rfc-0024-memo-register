# RFC 213 — IMP System change notification

IMP Version 2505 expanded host capacity from three to four, added richer host statistics and changed round-trip statistics from 100 to 800 microsecond units. Even a change intended to be transparent can break telemetry consumers that assume units or fixed record length. Today schema and unit versioning matter in cloud observability.

## Applications

- Normalize banking API telemetry.
- Check cloud monitoring unit migrations.
- Teach versioned statistic interpretation.

## Selected exercise and tradeoffs

Offline version-aware conversion of a nonnegative statistic to integer microseconds. Lab versions old/new represent the two units, not a full IMP release parser. Check multiplication overflow; reject unknown versions. No inference of latency percentiles, live measurement or packet decoding. Explicit units prevent an eightfold interpretation error but cannot validate measurement quality.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. 

```json
{
  "draft": null,
  "doc_id": "RFC213",
  "title": "IMP System change notification",
  "authors": [
    "B. Cosell"
  ],
  "format": [
    "TEXT",
    "HTML"
  ],
  "page_count": "1",
  "pub_status": "UNKNOWN",
  "status": "UNKNOWN",
  "source": "Legacy",
  "abstract": "",
  "pub_date": "August 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC213",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc213.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc213.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/units213
go test -race ./cmd/units213
go vet ./cmd/units213
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
4000
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc213/). This is saved output and explanation, not a live backend. Next numerical RFC: **214**.
