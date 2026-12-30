# RFC 211 — ARPA Network Mailing Lists

This August 1971 administrative directory separates initial liaison distribution (A), additional NIC participants (B), and NIC station agents (C). Sites send their own documents to A; NIC handles the wider distribution. Station agents received periodic collections. It reflects the operational need to distinguish immediate technical coordination from wider archival distribution as ARPANET grew. Its postal names and addresses are historical, not current contact recommendations.

Applications: bank API change stakeholder planning; cloud release audience auditing; networking documentation distribution exercises.

Selected exercise: a pure offline audience planner using fictional recipient IDs. Site-origin documents select A; a simplified NIC-wide distribution selects A/B/C. This merges NIC audiences for the exercise and does not model document-specific timing, catalog selection, aliases, postal addresses or delivery. Exact recipient IDs are deduplicated and sorted. All records are validated, even excluded groups; a 1000-record limit is a lab resource policy. Explicit audience groups make omissions visible, but real deployments require ownership, consent, access controls and delivery evidence. The tool sends no messages and makes no network calls. This is not a new protocol, historical compliance or production mailing software. MIT license inherited from repository root.

Go 1.22+, standard library only. From repository root:

```sh
go run ./cmd/distribution211
go test -race ./cmd/distribution211
go vet ./cmd/distribution211
go build -buildvcs=false ./cmd/distribution211
```

Expected demo: ["bank-liaison","cloud-liaison"]. Tests cover role selection, deduplication, ordering, invalid records in excluded lists, limits and empty input. Static report only; no live Go backend.

Official metadata checked 31 December 2026:

{
  "draft": null,
  "doc_id": "RFC211",
  "title": "ARPA Network Mailing Lists",
  "authors": [
    "J.B. North"
  ],
  "format": [
    "TEXT",
    "HTML",
    "PDF"
  ],
  "page_count": "13",
  "pub_status": "UNKNOWN",
  "status": "UNKNOWN",
  "source": "Legacy",
  "abstract": "",
  "pub_date": "August 1971",
  "keywords": [],
  "obsoletes": [
    "RFC168"
  ],
  "obsoleted_by": [
    "RFC300"
  ],
  "updates": [],
  "updated_by": [],
  "see_also": [],
  "doi": "10.17487/RFC211",
  "errata_url": null
}

Legacy source and UNKNOWN status; no modern standards category listed. The metadata above preserves all update and obsoleting relationships and the errata URL.

[Official text](https://www.rfc-editor.org/rfc/rfc211.txt) · [Metadata](https://www.rfc-editor.org/rfc/rfc211.json).

Next numerical RFC: 212. Batch 209–218 remains incomplete.
