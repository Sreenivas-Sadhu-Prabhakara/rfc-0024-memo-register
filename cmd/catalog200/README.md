# RFC 200: RFC list by number

RFC 200 is an August 1971 administrative list of RFC numbers, authors, titles, dates and NIC identifiers. It replaced earlier lists, helping a growing community find documents and distinguish explicit unused numbers from omissions. It is a historical snapshot, not the current RFC catalog. A modern equivalent is an auditable inventory that distinguishes published, unissued and missing records; this also applies to migrations and compliance evidence.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: RFC160, RFC170; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc200.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc200.json) · [RFC information](https://www.rfc-editor.org/info/rfc200)

## Applications

- Audit RFC learning progress without hiding gaps.
- Check sequential banking database migration inventories.
- Check cloud release manifest completeness.

## Selected exercise and tradeoffs

Choose an offline catalog completeness auditor over a caller-supplied inclusive range. Entries have an issued/not-issued disposition; issued entries require a nonblank title, unissued entries must not have one. Duplicate and out-of-range numbers fail; absent numbers become missing findings rather than silently assumed gaps. A 1000-position range bound is a lab policy. It does not scrape or establish authoritative RFC status. Small explicit inventories are easy to audit, while large catalogs need persistent indexing.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/catalog200
go test -race ./cmd/catalog200
go vet ./cmd/catalog200
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
[
  {
    "Number": 199,
    "State": "issued"
  },
  {
    "Number": 200,
    "State": "issued"
  },
  {
    "Number": 201,
    "State": "not-issued"
  },
  {
    "Number": 202,
    "State": "issued"
  }
]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc200/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **201**.
