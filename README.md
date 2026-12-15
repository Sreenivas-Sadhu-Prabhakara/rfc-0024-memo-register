# RFC 24 memo register

RFC 24 revised the early Network Working Group's memo-writing and circulation procedures. Its dispatch rule called for one copy per listed recipient from the author's site, leaving further reproduction to recipients.

This Go lab applies that rule to a fictional payments API cutover memo. It is an offline educational audit of recorded dispatches. A ledger entry represents a recorded copy and supplies no receipt confirmation. The lab makes no network requests.

RFC Editor metadata lists RFC 24 under Legacy with status Unknown. It updates RFCs 10 and 16, is updated by RFCs 27 and 30, and has no listed obsoleting relationships. [RFC 24 metadata and text](https://www.rfc-editor.org/info/rfc24)

## Run locally

Requires Go 1.22 or later.

```sh
go run ./cmd/memo24 < examples/distribution.json
go run ./cmd/memo24 -html < examples/distribution.json > report.html
```

The input is one JSON object with a title, a roster of unique recipient IDs, and a copies array with one entry per recorded dispatch. IDs use lowercase letters and digits, with hyphens separating words. An empty copies array records no dispatches. The output lists roster entries in input order and then unexpected recipients in alphabetical order. Counts describe recipients in each category. The example has one matched, one missing, one duplicate, and one unexpected recipient.

The command exits successfully for any valid register, including registers with discrepancies, so its output can feed other reporting tools. Invalid input returns an error.

## Verification

```sh
go test -race ./...
go vet ./...
go build ./...
go run ./cmd/memo24 -html < examples/distribution.json | diff -u docs/index.html -
```

The HTML report under `docs/` is generated from the example. [Open the hosted sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/).

MIT licensed. Next in the series is [RFC 25, No High Link Numbers](https://www.rfc-editor.org/info/rfc25).

## RFC 25 companion lab

[Link budget lab](cmd/linkbudget25) compares three direct-index table sizes against one synthetic trace. [Open the hosted sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc25/).

## RFC 27 companion lab

[Memo circulation planner](cmd/memo27) shows who still needs a copy of the current revision. [Open the hosted sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc27/).

## RFC 28 companion lab

[Clock accuracy lab](cmd/clock28) checks a latency budget using timestamp error bounds. [Open the static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc28/).

## RFC 29 companion lab

[Clock resolution lab](cmd/resolution29) compares identical synthetic RTTs across three clock tick sizes. [Open the static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc29/).

## RFC 30 companion lab

[Memo directory checker](cmd/directory30) reconciles roster contacts with directory records before planning a circulation. [Open the static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc30/).

## RFC 31 companion lab

[Symbolic binary fields lab](cmd/fields31) encodes named unsigned fields, shows offsets and emitted bits, and decodes the packed bytes. [Open the static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc31/).

## RFC 32 companion lab

[Host tracing lab](cmd/trace32) compares local host spans with timestamp differences across unsynchronized clocks. [Open the static sample](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc32/).

## RFC 33 — Socket label inspector

Covered RFC 33; next RFC 34. [Go source, tests, and run instructions](cmd/sockets33/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc33/).

Educational naming and direction inspector; no NCP implementation or live backend. RFC 33 has Unknown status, obsoletes RFC 11, and is updated by RFCs 36 and 47. Standalone repository creation remains pending GitHub browser sign-in; source is preserved here under MIT.

## RFC 34 — Counter rollover lab

Covered RFC 34; next RFC 35. [Go source, tests, and run instructions](cmd/rollover34/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc34/).

Educational 24-bit counter model: bounded reconstruction, ambiguous wraps, and contradictory assumptions. No hardware emulation or live backend. Source is MIT-licensed; standalone repository creation remains pending unavailable creation access.

## RFC 35 — Review readiness checker

Covered RFC 35; next RFC 36. [Go source, tests, and run instructions](cmd/review35/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc35/).

An educational tool inspired by an administrative meeting notice: checks representation, current draft review, and blocker records. It defines no historical protocol and grants no approval. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a create-repository operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 36 — Handshake readiness lab

Covered RFC 36; next RFC 37. [Go source, tests, and run instructions](cmd/handshake36/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc36/).

Educational establishment trace model with separate request receipt and acknowledgment observations. Checks local readiness and premature send probes; implements no complete NCP or live backend. Source is MIT-licensed. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 37 — Extension registry checker

Covered RFC 37; next RFC 38. [Go source, tests, and run instructions](cmd/registry37/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc37/).

Educational checker for duplicate codes, lifecycle ranges, and reserved space in an 8-bit toy registry. Exact allocations are teaching choices, not an RFC protocol implementation. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 38 — Multiplexing and pause scope

Covered RFC 38; next RFC 39. [Go source, tests, and run instructions](cmd/multiplex38/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc38/).

Educational inspector for shared-link destination ambiguity and whole-link versus per-connection pause scope. Implements no historical protocol or live backend. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 39 — Error diagnostics lab

Covered RFC 39; next RFC 40. [Go source, tests, and run instructions](cmd/diagnostics39/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc39/).

Educational classifier for content, status, and resource errors in independent connection snapshots. Implements no historical wire protocol or live backend. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 40 — Error envelope inspector

Covered RFC 40; next RFC 41. [Go source, tests, and run instructions](cmd/envelope40/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc40/).

Educational inspector for explicit error-code assignments and declared command bit lengths. Documents an inconsistent resource-range line in the source; implements no historical wire format or live backend. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 41 — Message freshness inspector

Covered RFC 41; next RFC 42. [Go source, tests, and run instructions](cmd/freshness41/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc41/).

Educational inspector for dated timezone-aware message timestamps and a supplied freshness window. Implements no historical teletype format or live backend. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 42 — Message type namespaces

Covered RFC 42; next RFC 43. [Go source, tests, and run instructions](cmd/types42/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc42/).

Educational inspector for shared-example, sender-local and receiver-local type prefixes, preserving payload bytes and distinguishing unchecked from validated data. Implements no complete historical translator or live backend. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in.

## RFC 43 — Workshop pre-read checker

Covered RFC 43; next RFC 44. [Go source, tests and run instructions](cmd/workshop43/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc43/).

An educational tool inspired by an administrative notice: checks recorded dispatch times and document revisions against an explicit lead-time policy. Implements no LIL interpreter or historical protocol, sends no mail and grants no approval. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out.

## RFC 44 — Block versus close

Covered RFC 44; next RFC 45. [Go source, tests and run instructions](cmd/lifecycle44/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc44/).

Educational local lifecycle inspector distinguishing reversible blocking from terminal closure. Explicit resume, idempotence and byte-accounting rules are teaching choices; no NCP implementation, actual transmission or live backend. Source is MIT-licensed. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out.

## RFC 45 — Release-plan date claims

Covered RFC 45; next RFC 46. [Go source, tests and run instructions](cmd/release45/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc45/).

Educational checker inspired by an administrative announcement: preserves supplied milestone date claims, flags conflicts and checks pairwise minimum-day gaps only when both endpoints are unambiguous. No historical protocol, automatic date correction, scheduling or live backend. Source is MIT-licensed. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out.

## RFC 46 — Bounded request queue

Covered RFC 46; next RFC 47. [Go source, tests and run instructions](cmd/queue46/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc46/).

Educational local connection-request queue model: disclosure retains requests, reject removes the earliest, accept connects the earliest and rejects remaining queued requests, and overflow is reported. No full NCP/UCC implementation, real notifications or live backend. Source is MIT-licensed. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out.

## RFC 47 — Burst headroom and queue wait

Covered RFC 47; next RFC 48. [Go source, tests and run instructions](cmd/burst47/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc47/).

Educational slotted FIFO model comparing burst shape, spare buffer capacity, overflow and served-message wait ticks. Drop-on-full, service-before-arrival order and all timing choices are teaching conventions, not IMP/RFNM emulation or production recommendations. Source is MIT-licensed; hosting is static. Standalone repository creation remains pending: the connector lacks a creation operation and the CLI is signed out.

## RFC 78 — NCP checkout register

Covered RFC 78; next RFC 79. [Go source, tests and run instructions](cmd/checkout78/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc78/).

Educational cross-site register of NCP validation exercises: records which site pairs validated against a named protocol document, keeps RFC 78's distinction between an NCP defect and an NSP defect intact, and reports which pairs remain untested. An administrative register, not an NCP implementation. Source is MIT-licensed; hosting is static.

## RFC 79 — Allocate-before-open rule checker

Covered RFC 79; next RFC 80. [Go source, tests and run instructions](cmd/allocate79/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc79/).

Educational connection-state checker for the conflict RFC 79 reports: an ALL sent before a connection is open violates Protocol Document 1, which is what the RFC 66 logger ordering does. Only the subset of the state machine RFC 79 discusses is modelled; what opens a connection is a stated teaching convention. Source is MIT-licensed; hosting is static.

## RFC 80 — ICP socket assignment validator

Covered RFC 80; next RFC 81. [Go source, tests and run instructions](cmd/icp80/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc80/).

Educational validator for the Initial Connection Protocol restatement and its shorter variant: checks that SS is an even 32-bit number, that the reserved (SS, SS+1) and (US, US+1) pairs do not collide, that SERV=0 is the logger special case, and that no ALL precedes establishment. RFC 80 was obsoleted by RFC 123; no NCP is implemented. Source is MIT-licensed; hosting is static.

## RFC 81 — Reference request intake register

Covered RFC 81; next RFC 82. [Go source, tests and run instructions](cmd/references81/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc81/).

Educational intake register for a call for references: assigns entries to declared subject areas or flags them out of scope, reports references sent by more than one site, and names invited sites that never replied. RFC 81 specifies no protocol; the sample entries are illustrative, not a record of what was received. Source is MIT-licensed; hosting is static.

## RFC 82 — Meeting attendance register

Covered RFC 82; next RFC 83. [Go source, tests and run instructions](cmd/roster82/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc82/).

Educational multi-session attendance register reporting per-session headcount and organizations, continuity of representation across sessions, and data-quality findings. RFC 82 prints only one roster, so the other two sessions are reconstructed from who is shown speaking and are a floor, not a count. Source is MIT-licensed; hosting is static.

## RFC 83 — Form Machine rule interpreter

Covered RFC 83; next RFC 84. [Go source, tests and run instructions](cmd/forms83/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc83/).

Educational implementation of RFC 83's Form Machine control loop: success returns control to the highest-priority rule, failure drops exactly one level, and the form ends when the lowest-priority rule fails, the output fills, or a step guard fires. Only a scoped subset of the term grammar is implemented; the step guard is a teaching addition, not in the RFC. Source is MIT-licensed; hosting is static.

## RFC 84 — Catalogue integrity auditor

Covered RFC 84; next RFC 85. [Go source, tests and run instructions](cmd/index84/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc84/).

Educational index auditor over the whole printed RFC 84 catalogue, 78 entries across a declared range of 1 to 80: finds gaps, repeated numbers, out-of-range numbers and NIC accession numbers claimed twice. RFC 14 and RFC 26 are printed as never issued and surface as the only gaps. The date check is a neighbour heuristic and double-flags one inversion. Source is MIT-licensed; hosting is static.

## RFC 85 — Meeting cadence planner

Covered RFC 85; next RFC 86. [Go source, tests and run instructions](cmd/cadence85/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc85/).

Educational scheduler for RFC 85's policy: projects meetings at a target interval, snaps Spring and Fall slots to supplied conference anchors while reporting drift, derives RSVP deadlines, and spreads hosting to the least-recent host. The as-of date is an input, never the system clock, so results are reproducible. Source is MIT-licensed; hosting is static.

## RFC 86 — Network graphics stream decoder

Covered RFC 86; next RFC 87. [Go source, tests and run instructions](cmd/graphics86/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc86/).

Educational decoder for the NGDS stream RFC 86 proposes: Erase and Replace commands in prefix form, the five display item types, chief list zero, and positions as unsigned 16-bit screen fractions. Reports structure and rejects malformed input; it does not execute the display list and draws nothing. Source is MIT-licensed; hosting is static.

## RFC 87 — Graphics meeting agenda planner

Covered RFC 87; next RFC 88. [Go source, tests and run instructions](cmd/agenda87/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc87/).

Educational agenda planner for the April network graphics meeting: packs working papers into two full days in submission order, protects the three-hour open-discussion block at the end of the final day, and names represented organizations that submitted nothing. Packing is in-order, not optimal. Source is MIT-licensed; hosting is static.
