# RFC 208: Address tables

RFC 208 circulates a prospective ARPANET address table because sites were expanding and some hosts required destinations in local tables before allowing communication. It describes a BBN host-address swap and cautions against treating an absent local-table entry as grounds to discard otherwise valid traffic. The address format used six IMP bits and two host bits. The modern lesson is to separate planned configuration, active configuration and reachability evidence; a planned address is not a reachable or authorized service.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc208.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc208.json) · [RFC information](https://www.rfc-editor.org/info/rfc208)

## Applications

- Rehearse banking endpoint cutover plans offline.
- Check cloud address inventory overlaps before rollout.
- Explore the difference between planned, active and reachable network entries.

## Selected exercise and tradeoffs

Choose a time-effective address-table validator for fictional cutovers. Encode only the historical two-bit host/six-bit IMP arithmetic as an educational function, then validate bindings with half-open integer time ranges. Reject overlapping periods for the same name or numeric address. A bounded 500-entry table is a lab policy; zero IMP is rejected as unused in this exercise, not a universal historical validity claim. Active bindings at a chosen time are sorted; absence means no recorded binding, not deny-traffic policy. No routing, DNS, access control or live reachability. Atomic configuration planning helps detect collisions but real deployments need independent health checks and rollback.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/cutover208
go test -race ./cmd/cutover208
go vet ./cmd/cutover208
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
[
  {
    "Name": "audit-demo",
    "Address": 5
  },
  {
    "Name": "ledger-demo",
    "Address": 69
  }
]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc208/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **209**.
