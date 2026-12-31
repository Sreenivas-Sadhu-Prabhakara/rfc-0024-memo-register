# RFC 221 — Mail Box Protocol: Version 2

Mailbox Version 2 moves from a separate delivery socket toward an FTP append subset with a shared mailbox naming convention, default printable mailbox zero and other mailbox IDs. It discusses printer flooding but leaves safeguards site-dependent. Modern storage services should make resource limits explicit rather than adopt that historical omission.

## Applications

- Teach bounded banking document intake.
- Model cloud append-storage quotas.
- Explore copy ownership at API boundaries.

## Selected exercise and tradeoffs

Pure in-memory append-only mailbox with IDs 0..255, 4096-byte per-item and 16384-byte per-mailbox limits invented for this lab. Copy input bytes to prevent caller mutation. Reject empty or oversized items atomically. No FTP/NCP wire format, printer controls, network delivery, authentication or durable storage; this is not mail-server software. Limits bound storage but are not access control.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC221",
  "title": "Mail Box Protocol: Version 2",
  "authors": [
    "R.W. Watson"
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
  "pub_date": "August 1971",
  "keywords": [],
  "obsoletes": [
    "RFC196"
  ],
  "obsoleted_by": [
    "RFC278"
  ],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC221",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc221.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc221.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/append221
go test -race ./cmd/append221
go vet ./cmd/append221
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
{"0":16}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc221/). Saved output and explanation only; no live Go backend. Next numerical RFC: **222**.
