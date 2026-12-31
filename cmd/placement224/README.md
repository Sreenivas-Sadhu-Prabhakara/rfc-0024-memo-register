# RFC 224 — Comments on Mailbox Protocol

The Terminal IMP could not store incoming mail, act as a server or implement arbitrary transfer/format processing. McKenzie proposes hosting mailboxes on a larger host and letting constrained terminal users read through TELNET, rather than dedicating printers everywhere. Modern edge/cloud systems similarly place state and adapters where capabilities exist.

## Applications

- Plan bank branch-to-central-service storage.
- Select cloud adapters for constrained edge clients.
- Teach capability-based workload placement.

## Selected exercise and tradeoffs

Offline placement evaluator. A candidate mailbox host must declare storage, server and formatting capabilities. Return all eligible unique site IDs sorted; reject blank or duplicate IDs. These three booleans are an invented capability abstraction, not a protocol negotiation. No message routing, credential handling, tenancy guarantee or remote services. Declaration is not verification; real placement also needs capacity and isolation.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC224",
  "title": "Comments on Mailbox Protocol",
  "authors": [
    "A.M. McKenzie"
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
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC224",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc224.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc224.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/placement224
go test -race ./cmd/placement224
go vet ./cmd/placement224
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
["central-demo"]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc224/). Saved output and explanation only; no live Go backend. Next numerical RFC: **225**.
