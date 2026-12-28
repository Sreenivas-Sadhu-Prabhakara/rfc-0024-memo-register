# RFC 209 — Host/IMP interface documentation

RFC 209 (August 1971) explains why IMP Version 2500 introduced an approximately 30-second startup acceptance delay to prevent spurious Destination Dead messages. Some NCPs assumed a shorter bound, declared the IMP inoperative, and shut down. Cosell argues for an explicit documented interface rather than relying on experimentally observed behavior. This administrative engineering note is not a protocol implementation specification or a modern production standard.

The modern lesson is to distinguish an observed latency from a guaranteed bound. A successful test does not turn an undocumented timing assumption into an interface contract.

## Applications

- Audit payment-provider startup and readiness timeout assumptions.
- Review cloud dependency contracts before setting health-probe thresholds.
- Teach compatibility failures caused by undocumented networking behavior.

## Selected Go exercise

A pure offline contract assessor accepts an optional documented startup bound and a caller timeout. No bound yields unproven; timeout at or below a known bound yields risk; a greater timeout yields within-contract. Requiring a strictly greater timeout is an invented conservative lab policy, not an RFC rule. All durations are integer milliseconds. It performs no sleeping, probes, networking or payment processing. A within-contract result is not evidence of health, availability or production readiness. This small model makes assumptions visible but cannot account for jitter, multiple dependencies, deadlines or runtime failures.

Requires Go 1.22+. From repository root:

```sh
go run ./cmd/contract209
go test -race ./cmd/contract209
go vet ./cmd/contract209
go build -buildvcs=false ./cmd/contract209
```

Tests exercise absent guarantees, below/equal/above boundaries, invalid durations and the maximum integer bound. MIT license inherited from repository root. Educational model, not historical compliance.

Official metadata checked 28 December 2026: status UNKNOWN, source Legacy. No modern standards category listed. updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: None.

[Official text](https://www.rfc-editor.org/rfc/rfc209.txt) · [Metadata](https://www.rfc-editor.org/rfc/rfc209.json).

Next numerical RFC: 210. Batch 209–218 remains incomplete until all source, tests and hosting are verified.
