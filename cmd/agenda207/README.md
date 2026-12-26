# RFC 207: September Network Working Group meeting

RFC 207 announces a September 1971 Network Working Group meeting at MIT Project MAC. Its three phases served different audiences: implementation demonstrations, small invited workshops and an open plenary reporting their results. RFC 212 supersedes the announcement. This is historical administration, not a network protocol or a current event. Its useful modern pattern is to plan focused workshops and then share conclusions, with explicit attendance and scheduling constraints.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: RFC212. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc207.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc207.json) · [RFC information](https://www.rfc-editor.org/info/rfc207)

## Applications

- Plan bank API migration workshops across teams.
- Detect shared engineer conflicts in cloud readiness reviews.
- Coordinate a networking lab workshop and plenary.

## Selected exercise and tradeoffs

Choose an offline agenda overlap checker. Sessions have unique IDs, start/end minutes from a common caller-defined epoch and required attendees. For each pair of half-open intervals, report sorted common attendees if they overlap. Adjacent sessions are allowed. Reject duplicate session IDs, blank or duplicate attendees, negative times and nonpositive durations. Limit 200 sessions and 100 attendees each. The epoch and schedule are fictional; no calendar/timezone conversion, invitations, messages or registration. Pairwise checking is transparent but quadratic.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/agenda207
go test -race ./cmd/agenda207
go vet ./cmd/agenda207
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
[
  {
    "A": "implementation",
    "B": "cloud-review",
    "Attendees": [
      "network"
    ]
  }
]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc207/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **208**.
