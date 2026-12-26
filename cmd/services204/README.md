# RFC 204: Sockets in use

RFC 204 asks sites to report which sockets their standard service programs listen on and asks how assignments and future reservations should be managed. It cites the logger convention and a proposed mailbox socket; RFC Editor records RFC 234 as updating it. This is a coordination request, not a current transport port registry. The durable idea is to separate observed local usage, proposed assignments and reserved identifiers so independent services do not collide.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: RFC234; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc204.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc204.json) · [RFC information](https://www.rfc-editor.org/info/rfc204)

## Applications

- Lint service IDs for banking integration sandboxes.
- Audit a cloud team namespace registry.
- Plan reserved test identifiers before parallel service rollout.

## Selected exercise and tradeoffs

Choose a fictional namespace-scoped service registry validator. Validate assigned or reserved records, unique names and unique numeric identifiers within each namespace, and sort a copy for deterministic output. Identifiers 1..65535 are a lab configuration domain, not an interpretation of historical NCP socket width or current IANA assignments. The same ID can occur in different namespaces. No listeners, reservations in an OS, traffic or authoritative port assignments. Explicit namespace ownership makes local collisions visible but cannot detect unrecorded deployments.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/services204
go test -race ./cmd/services204
go vet ./cmd/services204
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
[
  {
    "Namespace": "cloud-lab",
    "Name": "metrics",
    "State": "assigned",
    "ID": 8001
  },
  {
    "Namespace": "payments-lab",
    "Name": "ledger",
    "State": "assigned",
    "ID": 8001
  },
  {
    "Namespace": "payments-lab",
    "Name": "future-audit",
    "State": "reserved",
    "ID": 8002
  }
]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc204/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **205**.
