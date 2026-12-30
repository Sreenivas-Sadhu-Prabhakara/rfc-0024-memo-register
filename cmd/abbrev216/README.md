# RFC 216 — Telnet Access to UCSB's On-Line System

NETOLS adapted UCSB OLS to the virtual teletype, losing graphical output while translating special keys and commands. It allowed unique abbreviations and a configurable prefix, with doubled prefixes representing a literal prefix. Modern command interfaces also need ambiguity handling and explicit escape conventions. Historical TELNET access is not a production recommendation.

## Applications

- Lint banking operator CLI abbreviations.
- Test cloud console command ambiguity.
- Teach adapter command discovery without remote login.

## Selected exercise and tradeoffs

Offline unique-prefix command resolver over a caller-supplied dictionary. Case-insensitive ASCII command names, max 100 names of max 32 letters; reject duplicates and ambiguous/unknown queries. The query must be a nonempty ASCII-letter prefix. This is deliberately a general subset: no streaming character recovery, key codes, literal-prefix handling, full keyboard mapping or execution. Exact names that also prefix another name remain ambiguous under this lab policy. Small dictionaries are easy to inspect; adding names may invalidate older abbreviations.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. 

```json
{
  "draft": null,
  "doc_id": "RFC216",
  "title": "Telnet Access to UCSB's On-Line System",
  "authors": [
    "J.E. White"
  ],
  "format": [
    "TEXT",
    "HTML",
    "PDF"
  ],
  "page_count": "16",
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
  "doi": "10.17487/RFC216",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc216.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc216.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/abbrev216
go test -race ./cmd/abbrev216
go vet ./cmd/abbrev216
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
"SIN"
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc216/). This is saved output and explanation, not a live backend. Next numerical RFC: **217**.
