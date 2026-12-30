# RFC 212 — NWG meeting on network usage

The August 1971 announcement moves the NWG meeting two weeks because of conflicts and shifts attention from protocol implementation to network usage, demonstrations, tutorials and service access. It retains three phases. The printed text contains a weekday/date inconsistency; a modern planner should surface inconsistent records rather than silently infer a correction. Administrative announcements are not protocols. Versioned schedules remain useful in cloud rollout coordination.

## Applications

- Validate banking release notices.
- Lint cloud workshop agendas.
- Audit historical meeting transcriptions.

## Selected exercise and tradeoffs

Offline date/weekday consistency lint. Accept ISO dates and explicit English weekdays; reject malformed dates and report mismatches. No historical schedule is silently corrected. No timezone, invitations or calendar integration; fictional examples use exact dates. Gregorian date validation uses Go time, not free-form language interpretation.

Educational model, not historical compliance or production recommendation. MIT license inherited from root. All examples are fictional.

## Official status

Checked 31 December 2026: UNKNOWN / Legacy; no modern standards-track category listed. Printed text says Updates 207, whereas current metadata records obsoletes RFC207 and updated_by RFC222. The weekday/date inconsistency is preserved as an exercise, not silently resolved.

```json
{
  "draft": null,
  "doc_id": "RFC212",
  "title": "NWG meeting on network usage",
  "authors": [
    "Information Sciences Institute University of Southern California"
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
    "RFC207"
  ],
  "obsoleted_by": [],
  "updates": [],
  "updated_by": [
    "RFC222"
  ],
  "see_also": [],
  "doi": "10.17487/RFC212",
  "errata_url": null
}
```

[Official text](https://www.rfc-editor.org/rfc/rfc212.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc212.json). No errata URL is listed.

## Run

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/revision212
go test -race ./cmd/revision212
go vet ./cmd/revision212
```

The CLI runs a fixed example. Modify demo() for alternatives. Tests cover valid cases and invalid boundaries. Saved executable output:

```json
["1971-10-14: expected Thursday, recorded Wednesday"]
```

[Static hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc212/). This is saved output and explanation, not a live backend. Next numerical RFC: **213**.
