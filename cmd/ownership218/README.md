# RFC 218 — Changing the IMP status reporting facility

The September 1971 notice removes redundant textual status reports after binary reporting to the NCC superseded them. It also separates status reports from host-controlled parameter changes so hosts cannot inadvertently interfere with NCC operations. Modern observability configuration benefits from explicit ownership boundaries and deliberate retirement of redundant outputs.

## Applications

- Model bank platform telemetry ownership.
- Test cloud control-plane configuration boundaries.
- Explore independent status-report lifecycle management.

## Selected exercise and tradeoffs

Offline configuration reducer with host and ncc actors. Hosts may alter sampling interval; only ncc may toggle status reporting. Values are validated and denied updates leave state unchanged. This invented permission policy illustrates separation of ownership; RFC 218 does not specify these actors or this API. No authentication, networking or actual telemetry. Pure policy tests cannot establish security of an external deployment.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. 

```json
{
  "draft": null,
  "doc_id": "RFC218",
  "title": "Changing the IMP status reporting facility",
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
  "pub_date": "September 1971",
  "keywords": [],
  "obsoletes": [],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC218",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc218.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc218.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/ownership218
go test -race ./cmd/ownership218
go vet ./cmd/ownership218
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
{"Interval":20,"Status":true}
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc218/). This is saved output and explanation, not a live backend. Next numerical RFC: **219**.
