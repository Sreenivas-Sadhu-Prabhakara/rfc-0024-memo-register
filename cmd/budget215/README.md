# RFC 215 — NCP, ICP, and Telnet: The Terminal IMP implementation

The Terminal IMP implementation supported up to 64 terminals with only 8K 16-bit words shared by code and buffers, motivating documented deviations in buffering, timeouts and allocation accounting. It describes choices and noncompliance rather than endorsing them as general protocol rules. The modern lesson is to budget per-connection memory and expose tradeoffs instead of silently weakening semantics.

## Applications

- Estimate banking gateway connection state.
- Compare edge-device buffer budgets.
- Explain how small per-session costs multiply.

## Selected exercise and tradeoffs

Offline memory budget calculator: integer words for code, per-terminal buffers and per-simplex-connection state. Each terminal uses two connections as a fictional capacity model inspired by the document. Accept at most 64 terminals; reject negative values and checked arithmetic overflow. Return required words and whether it fits 8192 words. No allocation of actual memory, terminal emulator or historical deviations. A static budget omits allocator and runtime overhead.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. 

```json
{
  "draft": null,
  "doc_id": "RFC215",
  "title": "NCP, ICP, and Telnet: The Terminal IMP implementation",
  "authors": [
    "A.M. McKenzie"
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
  "pub_date": "August 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC215",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc215.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc215.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/budget215
go test -race ./cmd/budget215
go vet ./cmd/budget215
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
{"RequiredWords":8192,"Fits":true}
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc215/). This is saved output and explanation, not a live backend. Next numerical RFC: **216**.
