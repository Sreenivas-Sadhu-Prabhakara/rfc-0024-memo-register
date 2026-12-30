# RFC 214 — Network checkpoint

The August 1971 checkout matrix distinguishes verified, unverified, not-applicable and commented capabilities. It explicitly disclaims continuous availability and warns that the NCP column checks only a small subset. This is historical evidence reporting, not a certification standard. Modern readiness reviews likewise need scope, time and caveats rather than a blanket green badge.

## Applications

- Audit banking integration readiness evidence.
- Summarize cloud migration checkpoints.
- Teach capability versus availability distinctions.

## Selected exercise and tradeoffs

Offline snapshot summarizer. Each named capability has verified/unverified/not-applicable/comment state; comments require a note. Snapshot needs a date and nonblank scope. Output counts states, and always declares continuous availability unproven. No probes or certification are performed. Counting evidence is transparent but does not establish coverage or current health.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Printed text says obsoletes 193 and 198; current RFC Editor metadata lists only RFC198 in obsoletes. Do not conflate the two sources.

```json
{
  "draft": null,
  "doc_id": "RFC214",
  "title": "Network checkpoint",
  "authors": [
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
  "pub_date": "August 1971",
  "keywords": [],
  "obsoletes": [
    "RFC198"
  ],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC214",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc214.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc214.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/checkpoint214
go test -race ./cmd/checkpoint214
go vet ./cmd/checkpoint214
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
{"Counts":{"unverified":1,"verified":1},"ContinuousAvailability":"unproven"}
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc214/). This is saved output and explanation, not a live backend. Next numerical RFC: **215**.
