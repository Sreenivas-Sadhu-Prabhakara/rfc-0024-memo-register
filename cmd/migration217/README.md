# RFC 217 — Specifications changes for OLS, RJE/RJOR, and SMFS

The September 1971 revision ends support for the older RFC 74 interface, removes leading message-type zeros from RJE/RJOR, changes listening sockets for standard ICP and clarifies duplex and byte-size behavior. A current migration needs coordinated schema and endpoint changes rather than a single changed number. The printed header and modern RFC Editor relationship metadata differ; both are documented below.

## Applications

- Audit banking integration revision manifests.
- Check cloud connector migration prerequisites.
- Teach coordinated protocol metadata changes.

## Selected exercise and tradeoffs

Offline migration checklist evaluator with a fictional old/new revision profile. A new profile requires no leading type byte, full duplex and the revised RJE/RJOR socket IDs. This uses historical numbers solely as data examples, never as current ports or endpoints. Report mismatches, reject unknown service/revision. Does not convert traffic, validate byte-size negotiation or implement callbacks. Checklist validation is useful but not interoperability proof.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Printed header says obsoletes RFC74 and updates 105/122; current metadata records updates RFC74, RFC105 and RFC122, with obsoletes empty. The text itself explicitly terminates the RFC74 software.

```json
{
  "draft": null,
  "doc_id": "RFC217",
  "title": "Specifications changes for OLS, RJE/RJOR, and SMFS",
  "authors": [
    "J.E. White"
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
    "RFC74",
    "RFC105",
    "RFC122"
  ],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC217",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc217.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc217.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/migration217
go test -race ./cmd/migration217
go vet ./cmd/migration217
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
["socket mismatch","leading type mismatch","duplex mismatch"]
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc217/). This is saved output and explanation, not a live backend. Next numerical RFC: **218**.
