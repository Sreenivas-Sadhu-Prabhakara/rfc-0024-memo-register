# RFC 226 — Standardization of host mnemonics

Different TELNET implementations used incompatible host mnemonic lists. RFC 226 proposes shared designators of up to six characters to reduce confusion when chaining through hosts. It was superseded by RFC247. Modern service catalogs still need unique canonical names and conflict checking; the historical table is not DNS or a current host directory.

## Applications

- Lint bank integration service aliases.
- Normalize cloud lab inventories.
- Demonstrate ambiguous naming across adapters.

## Selected exercise and tradeoffs

Offline mnemonic registry builder. Normalize ASCII alphanumeric names to uppercase, require length 1..6, unique canonical names and unique numeric addresses in 0..255. These character and uniqueness rules are explicit lab policies inspired by the list, not full historic requirements or DNS compliance. Return sorted canonical mappings, no resolver, network access or current host assignments. Canonicalization prevents case collisions but cannot reconcile external registries.

Educational offline exercise, not standards compliance or a production recommendation. All examples are fictional. MIT license inherited from repository root. No external messages, jobs or network sessions are created.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Full current RFC Editor relationships follow. No errata URL is listed. Absence of an obsoleting relationship is not evidence of modern suitability.

```json
{
  "draft": null,
  "doc_id": "RFC226",
  "title": "Standardization of host mnemonics",
  "authors": [
    "P.M. Karp"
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
  "pub_date": "September 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [
    "RFC247"
  ],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC226",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc226.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc226.json).

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/mnemonic226
go test -race ./cmd/mnemonic226
go vet ./cmd/mnemonic226
bash scripts/check-batch-0219-0228.sh
```

The CLI runs demo(); edit demo inputs to explore alternatives. Tests cover valid behavior, invalid inputs and meaningful boundaries. Saved executable output:

```json
[{"Name":"BANK1","Address":1},{"Name":"CLOUD1","Address":2}]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc226/). Saved output and explanation only; no live Go backend. Next numerical RFC: **227**.
