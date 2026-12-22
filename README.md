> **Verified series progress — 22 December 2026:** complete through number 168. RFC 159 is **Not Issued** and explicitly counted; nine Go labs cover 160–168. Next RFC **169**, next batch **169–178**. [Current progress](research/series-progress.json) · [RFC 159–168 ledger](research/batch-0159-0168.md). Historical “next” statements below describe earlier snapshots.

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

## RFC 88 — NETRJS channel and block validator

Covered RFC 88; next RFC 89. [Go source, tests and run instructions](cmd/netrjs88/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc88/).

Educational validator for the NETRJS third-level protocol: computes the five-channel CCN socket table from a base aen, checks each block against the 900-byte limit or the 130-byte operator limit for its channel class, and checks buffer allocations and the multiple-of-8 marking. RFC 88 was obsoleted by RFC 189. The aen field width is a stated lab assumption, and A+4 is reported as allocated but unassigned because RFC 88 assigns it nothing. Source is MIT-licensed; hosting is static.

## RFC 89 — Network ASCII codec and RUBOUT canonicaliser

Covered RFC 89; next RFC 90. [Go source, tests and run instructions](cmd/netascii89/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc89/).

Educational codec for the network ASCII the MIT and Multics task force agreed: 7-bit characters right-adjusted in 8-bit fields with the most significant bit set, so A becomes 0xC1. Flags any decoded octet with a clear high bit, checks the LINE FEED terminator, and performs local RUBOUT editing during line assembly. One site pair's 1971 local agreement, not a network standard. Source is MIT-licensed; hosting is static.

## RFC 90 — CCN batch admission and charging

Covered RFC 90; next RFC 91. [Go source, tests and run instructions](cmd/batch90/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc90/).

Educational admission and charging model for a service centre: applies the 600K prime-time region limit and the 3 million byte ceiling, then prices admitted jobs from CPU time, I/O requests and region size. The rate schedule is supplied as input because RFC 90 withholds it; the sample rates are illustrative placeholders, not CCN's 1971 prices. Money is integer millicents, never floating point. Source is MIT-licensed; hosting is static.

## RFC 91 — USER-USER flag stream validator

Covered RFC 91; next RFC 93. [Go source, tests and run instructions](cmd/flags91/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc91/).

Educational decoder for the proposed USER-USER protocol's sixteen four-bit operations, tracking the byte size the last SIZE flag set and recomputing the bit count EOM restates. Reports the errors RFC 91 itself names: a block flag with no preceding SIZE (ASCII excepted), a missing EOM where no ESC appeared, an EOM count that disagrees with the recomputed total, and the reserved operation. Flags are a structured list, not packed bits. Source is MIT-licensed; hosting is static.

## RFC 93 — ICP message data type disambiguator

Covered RFC 93; next RFC 94. [Go source, tests and run instructions](cmd/datatype93/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc93/).

Educational decoder for the ambiguity RFC 93 corrects: the message from Server socket #1 is an even 32-bit number, but it was unclear whether an eight-bit message data type code precedes it. Decodes each message under both readings and shows where the same octets yield different sockets. RFC 93 updates RFC 66 and RFC 80; the octet order and the trailing-octet tolerance are stated lab conventions. Source is MIT-licensed; hosting is static.

## RFC 94 — Graphics capability and instancing economy

Covered RFC 94; next RFC 95. [Go source, tests and run instructions](cmd/capability94/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc94/).

Educational analyser for RFC 94's criticism of RFC 86: reports which nodes a proposed display language restricts, the union of declared hardware features and what the proposal omits from it, and the byte cost of a drawing sent fully expanded against one definition plus instances, with the break-even use count. Byte costs are supplied input, not measurements of real display hardware. Source is MIT-licensed; hosting is static.

## RFC 95 — NWG note distribution resolver

Covered RFC 95; next RFC 96. [Go source, tests and run instructions](cmd/distribution95/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc95/).

Educational resolver for RFC 95's four distribution rules: the liaison fallback to a site's current note receiver, the recipient list restricted to liaisons and non-site people, the Enterprise and Zenith dialling groups, and the airmail or first class split. Reports sites with no contact at all, people dropped from the old mailing list, and one person covering two sites. RFC 95 was obsoleted by RFC 155. Source is MIT-licensed; hosting is static.

## RFC 96 — Terminal character economy and response time

Covered RFC 96; next RFC 97. [Go source, tests and run instructions](cmd/response96/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc96/).

Educational model of the question RFC 96's experiment asks: what first-character command recognition is worth at 10 characters per second against 30. Computes keystrokes saved per command and prices the saving in milliseconds across terminal speeds and the three access approaches. The per-approach overheads are illustrative input; RFC 96 proposes to collect such statistics and reports none. Source is MIT-licensed; hosting is static.

## RFC 97 — Telnet input convention translator

Covered RFC 97; next RFC 98. [Go source, tests and run instructions](cmd/keys97/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc97/).

Educational translator for the first cut at Telnet: applies the default case of a single-case terminal, a case-shift character and a control-escape character to turn struck keys into the ASCII codes a server receives. This is not the Telnet of RFC 854 and implements no option negotiation. Reaching all 128 codes is the RFC's goal, not something one shift and one escape character achieve, and the lab says so. Source is MIT-licensed; hosting is static.

## RFC 98 — Three-phase network login walker

Covered RFC 98; next RFC 99. [Go source, tests and run instructions](cmd/login98/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc98/).

Educational walker for RFC 98's connection, dialog and admission phases: enforces the ordering, honours a declared minimal or absent dialog and a conceptual admission, and makes abandonment an event so a user acceptance arriving after the deadline is rejected rather than joining a session the logger gave up on. RFC 98 is updated by RFC 123. No NCP, no sockets, no authentication. Source is MIT-licensed; hosting is static.

## RFC 48 — Possible protocol plateau

Covered RFC 48; next RFC 49. [Go source, tests and run instructions](cmd/scheduler48/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc48/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/scheduler48/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 49 — Conversations with S. Crocker (UCLA)

Covered RFC 49; next RFC 50. [Go source, tests and run instructions](cmd/ownership49/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc49/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/ownership49/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 50 — Comments on the Meyer Proposal

Covered RFC 50; next RFC 51. [Go source, tests and run instructions](cmd/identity50/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc50/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/identity50/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 51 — Proposal for a Network Interchange Language

Covered RFC 51; next RFC 52. [Go source, tests and run instructions](cmd/descriptor51/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc51/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/descriptor51/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 52 — Updated distribution list

Covered RFC 52; next RFC 53. [Go source, tests and run instructions](cmd/dispatch52/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc52/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/dispatch52/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updated by rfc69. Source is MIT-licensed; hosting is static.

## RFC 53 — Official protocol mechanism

Covered RFC 53; next RFC 54. [Go source, tests and run instructions](cmd/review53/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc53/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/review53/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 54 — Official Protocol Proffering

Covered RFC 54; next RFC 55. [Go source, tests and run instructions](cmd/credit54/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc54/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/credit54/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updated by rfc57. Source is MIT-licensed; hosting is static.

## RFC 55 — Prototypical implementation of the NCP

Covered RFC 55; next RFC 56. [Go source, tests and run instructions](cmd/drain55/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc55/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/drain55/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 56 — Third Level Protocol: Logger Protocol

Covered RFC 56; next RFC 57. [Go source, tests and run instructions](cmd/logger56/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc56/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/logger56/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 57 — Thoughts and Reflections on NWG/RFC 54

Covered RFC 57; next RFC 58. [Go source, tests and run instructions](cmd/failure57/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc57/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/failure57/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updates rfc54; an errata page is listed. Source is MIT-licensed; hosting is static.

## RFC 58 — Logical Message Synchronization

Covered RFC 58; next RFC 59. [Go source, tests and run instructions](cmd/framing58/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc58/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/framing58/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 59 — Flow Control - Fixed Versus Demand Allocation

Covered RFC 59; next RFC 60. [Go source, tests and run instructions](cmd/buffer59/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc59/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/buffer59/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. An errata page is listed. Source is MIT-licensed; hosting is static.

## RFC 60 — A Simplified NCP Protocol

Covered RFC 60; next RFC 61. [Go source, tests and run instructions](cmd/crates60/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc60/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/crates60/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 61 — Note on Interprocess Communication in a Resource Sharing Computer Network

Covered RFC 61; next RFC 62. [Go source, tests and run instructions](cmd/rendezvous61/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc61/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/rendezvous61/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Obsoleted by rfc62. Source is MIT-licensed; hosting is static.

## RFC 62 — Systems for Interprocess Communication in a Resource Sharing Computer Network

Covered RFC 62; next RFC 63. [Go source, tests and run instructions](cmd/ownership62/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc62/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/ownership62/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Obsoletes rfc61. Source is MIT-licensed; hosting is static.

## RFC 63 — Belated Network Meeting Report

Covered RFC 63; next RFC 64. [Go source, tests and run instructions](cmd/record63/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc63/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/record63/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 64 — Getting rid of marking

Covered RFC 64; next RFC 65. [Go source, tests and run instructions](cmd/alignment64/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc64/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/alignment64/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 65 — Comments on Host/Host Protocol document #1

Covered RFC 65; next RFC 66. [Go source, tests and run instructions](cmd/links65/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc65/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/links65/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 66 — NIC - third level ideas and other noise

Covered RFC 66; next RFC 67. [Go source, tests and run instructions](cmd/bootstrap66/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc66/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/bootstrap66/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updated by rfc80, rfc93; obsoleted by RFC123; an errata page is listed. Source is MIT-licensed; hosting is static.

## RFC 67 — Proposed Change to Host/IMP Spec to Eliminate Marking

Covered RFC 67; next RFC 68. [Go source, tests and run instructions](cmd/release67/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc67/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/release67/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 68 — Comments on Memory Allocation Control Commands: CEASE, ALL, GVB, RET, and RFNM

Covered RFC 68; next RFC 69. [Go source, tests and run instructions](cmd/receipt68/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc68/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/receipt68/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 69 — Distribution List Change for MIT

Covered RFC 69; next RFC 70. [Go source, tests and run instructions](cmd/roster69/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc69/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/roster69/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updates rfc52. Source is MIT-licensed; hosting is static.

## RFC 70 — Note on Padding

Covered RFC 70; next RFC 71. [Go source, tests and run instructions](cmd/padding70/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc70/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/padding70/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updated by rfc228. Source is MIT-licensed; hosting is static.

## RFC 71 — Reallocation in Case of Input Error

Covered RFC 71; next RFC 72. [Go source, tests and run instructions](cmd/barrier71/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc71/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/barrier71/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 72 — Proposed Moratorium on Changes to Network Protocol

Covered RFC 72; next RFC 73. [Go source, tests and run instructions](cmd/freeze72/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc72/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/freeze72/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 73 — Response to NWG/RFC 67

Covered RFC 73; next RFC 74. [Go source, tests and run instructions](cmd/evidence73/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc73/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/evidence73/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 74 — Specifications for Network Use of the UCSB On-Line System

Covered RFC 74; next RFC 75. [Go source, tests and run instructions](cmd/output74/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc74/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/output74/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Updated by rfc217, rfc225. Source is MIT-licensed; hosting is static.

## RFC 75 — Network Meeting

Covered RFC 75; next RFC 76. [Go source, tests and run instructions](cmd/agenda75/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc75/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/agenda75/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 76 — Connection by name: User oriented protocol

Covered RFC 76; next RFC 77. [Go source, tests and run instructions](cmd/names76/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc76/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/names76/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 77 — Network meeting report

Covered RFC 77; next RFC 78. [Go source, tests and run instructions](cmd/independent77/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc77/).

Educational lab, upgraded to the repository standard: the exercise and its logic are unchanged, but the input now arrives as named cases in `cmd/independent77/scenario.json`, the hosted page is generated by `-html` from that committed input, and CI diffs the generated page against the committed one so the two cannot drift. Source is MIT-licensed; hosting is static.

## RFC 99 — Meeting room window and reservation planner

Covered RFC 99; next RFC 100. [Go source, tests and run instructions](cmd/meeting99/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc99/).

Educational planner for the Atlantic City meeting announcement: checks sessions against the single continuous Wicker Room booking, finds collisions in the one room, and reports hotel occupancy and the central-desk booking split. Only the window, venue and reservation arrangement come from RFC 99; the sessions and attendees are illustrative, and the raw utilisation figure is near meaningless because the window spans four nights. updated by RFC116. Source is MIT-licensed; hosting is static.

## RFC 100 — Categorisation guide auditor

Covered RFC 100; next RFC 101. [Go source, tests and run instructions](cmd/guide100/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc100/).

Educational auditor for a guide of RFC 100's shape: finds subset members that are not current, disagreements in both directions between the by-category and by-number listings, cross-listed notes, categories with no official document, and supersession chains that break or cycle. It judges internal consistency only, so a consistently wrong guide reports no defects. Source is MIT-licensed; hosting is static.

## RFC 101 — Network readiness register

Covered RFC 101; next RFC 102. [Go source, tests and run instructions](cmd/readiness101/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc101/).

Educational register of per-site IMP and NCP state against named milestones: flags an NCP reported working while its IMP is not connected, names the sites blocking each unmet milestone, and reports one-sided traffic-exchange claims. The meeting recorded intervals rather than dates, so every estimate is a conversion and is marked as such. The as-of date is an input, never the system clock. updated by RFC108, RFC123. Source is MIT-licensed; hosting is static.

## RFC 102 — Glitch committee recommendation checker

Covered RFC 102; next RFC 103. [Go source, tests and run instructions](cmd/glitch102/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc102/).

Educational conformance checker for the committee's settled recommendations — ECO and ERP at 8 bits, ERR at 96, Cease discontinued, data types eliminated, RST and RRP one byte, connections simplex, flow-control bits as byte count times byte size — while reporting the unresolved control-message length question under both alternatives side by side rather than deciding it. Entirely superseded by RFC 107. updated by RFC107. Source is MIT-licensed; hosting is static.

## RFC 103 — Interrupt sync stream splitter

Covered RFC 103; next RFC 104. [Go source, tests and run instructions](cmd/interrupt103/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc103/).

Educational splitter for the in-band convention RFC 103 proposes: octal 200 marks where the keyboard stream switches from the suspended user process to the supervisory routine, defined ASCII codes carry a clear leading bit, and codes octal 201 to 377 are ignored by the receiving host. The contrast with RFC 89, whose local agreement set the high bit instead, is on the page. Source is MIT-licensed; hosting is static.

## RFC 104 — Highest unassigned link calculator

Covered RFC 104; next RFC 105. [Go source, tests and run instructions](cmd/link104/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc104/).

Educational calculator reproducing the arithmetic RFC 104 corrects: the highest unassigned link is 223 under a reading that omits one 32-link block and 191 under a reading that counts it. The note records no reason for the original miscalculation and none is invented here; the assignment table is an illustrative reconstruction, not the 1971 assignments. Source is MIT-licensed; hosting is static.

## RFC 105 — Remote job entry prologue and card normaliser

Covered RFC 105; next RFC 106. [Go source, tests and run instructions](cmd/rje105/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc105/).

Educational decoder for the UCSB RJE prologue — a zero first byte for message Type 0, then flag bits selecting Class A, the undefined 01, Class B or Class C — and the 80-column card discipline that pads or truncates on the right. Bits are numbered 0 to 7 left to right as the RFC does, so bits 0-1 are the most significant. updated by RFC217. Source is MIT-licensed; hosting is static.

## RFC 106 — Host questionnaire tabulator

Covered RFC 106; next RFC 107. [Go source, tests and run instructions](cmd/survey106/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc106/).

Educational tabulator for the TELNET host questionnaire, which is the work RFC 106 says will be done with the replies: validates each returned form, reports which required answers are missing, summarises the four structured questions, and lists invited hosts that never replied. The RFC carries the blank form only, so every answer in the sample is illustrative. Source is MIT-licensed; hosting is static.

## RFC 107 — Host-host message format layout checker

Covered RFC 107; next RFC 108. [Go source, tests and run instructions](cmd/format107/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc107/).

Educational layout checker for the superseding message format: computes each field's bit offset from the declared widths and confirms the text begins 72 bits in, checks the byte size against the connection's STR declaration, accepts a zero byte count as legal but meaningless, computes M3 word-boundary padding, and reports flow-control bits as count times size. Supersedes RFC 102 and removes the data types of RFC 93. Updates RFC102; updated by RFC111, RFC124, RFC132, RFC154, RFC179. Source is MIT-licensed; hosting is static.

## RFC 108 — Attendance against roster reconciler

Covered RFC 108; next RFC 109. [Go source, tests and run instructions](cmd/attendance108/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc108/).

Educational reconciler for the Urbana attendance list: names rostered organisations that sent nobody, organisations present but missing from the roster, delegation sizes, continuity against a prior meeting, and duplicate or conflicting attendee records. The attendance data is transcribed from the note, with Raytheon separated from RAND where the archived indentation is ambiguous; the roster is constructed. Updates RFC101. Source is MIT-licensed; hosting is static.

## RFC 109 — Socket identifier decoder and ICP queue walker

Covered RFC 109; next RFC 110. [Go source, tests and run instructions](cmd/sockets109/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc109/).

Splits a 32-bit socket into home, user and tag with computed field offsets, reports the gender a tag carries and marks an undefined tag as undefined rather than guessing, and replays the LOGGER's single ICP socket where requests stack until it frees. Source is MIT-licensed; hosting is static.

## RFC 110 — IBM 2741 keyboard coverage and line editing

Covered RFC 110; next RFC 111. [Go source, tests and run instructions](cmd/terminal110/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc110/).

Partitions the 128 ASCII codes into directly keyable, escape-only and unreachable and checks the partition sums to 128: a 2741 keys 92 codes but only 90 map to ASCII, leaving 7 graphics and 31 controls reachable only by escape. Also translates keyed sequences through character delete, line delete, logical line end and a system escape. updated by RFC135. Source is MIT-licensed; hosting is static.

## RFC 111 — Implementation schedule tracker

Covered RFC 111; next RFC 112. [Go source, tests and run instructions](cmd/schedule111/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc111/).

Tracks each site's filed dates against the seven deliverables the chairman demanded, naming what is missing, what commitments are already past, and who belongs on the monitor's chase list. The published list labels two different items (e); the lab keeps the published letters and uses its own stable keys so the duplicate cannot create ambiguity. Updates RFC107; updated by RFC130. Source is MIT-licensed; hosting is static.

## RFC 112 — Terminal support interoperability matrix

Covered RFC 112; next RFC 113. [Go source, tests and run instructions](cmd/matrix112/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc112/).

Analyses O'Sullivan's real 25 March 1971 chart, transcribed by eye from the PDF: 16 sites, 11 ASCII against 5 EBCDIC, so 55 of 120 site pairs need code conversion. Illegible, not-applicable and blank cells are kept as three distinct kinds of unknown rather than defaulted. Source is MIT-licensed; hosting is static.

## RFC 113 — Throughput and blocking gain with a failure register

Covered RFC 113; next RFC 114. [Go source, tests and run instructions](cmd/throughput113/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc113/).

Reproduces the first measured performance report in the series: 250 eighty-character cards a minute is 2667 bit/s against an advertised 30 kilobit, about 8.9 per cent, because each card was its own network message. Models the blocking speed-up the report proposes and classifies its five failures. updated by RFC227. Source is MIT-licensed; hosting is static.

## RFC 114 — File Transfer Protocol transaction codec

Covered RFC 114; next RFC 115. [Go source, tests and run instructions](cmd/ftp114/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc114/).

The original FTP. Lays out the transaction descriptor field by field and checks the widths sum to the 72 bits the RFC states, decodes the transaction type table, and validates request data-field shapes. The published table is self-inconsistent for part_of_file, printing a glyph that disagrees with its own octal and hex; the lab implements the numeric codes and says so. updated by RFC133, RFC141, RFC171, RFC172. Source is MIT-licensed; hosting is static.

## RFC 115 — NIC document register and policy checker

Covered RFC 115; next RFC 116. [Go source, tests and run instructions](cmd/niccat115/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc115/).

Checks a document register for duplicate NIC numbers and competing RFC claims, and records every distribution-limitation notice with its policy outcome: RFC 115 presumes such notices do not bind NIC handling, and RFC 110 in this same batch carries one. Out-of-issue-order numbering is reported as expected rather than as a defect. Source is MIT-licensed; hosting is static.

## RFC 116 — Three-phase meeting agenda composer

Covered RFC 116; next RFC 117. [Go source, tests and run instructions](cmd/phases116/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc116/).

Budgets phase-one site reports as a range because the note gives one, measures every report and position paper against the 1 May 1971 publication deadline, and reports which topics lack a committee or an introductory paper. Updates RFC99; updated by RFC131, RFC156. Source is MIT-licensed; hosting is static.

## RFC 117 — ERR command argument budget checker

Covered RFC 117; next RFC 118. [Go source, tests and run instructions](cmd/errcmd117/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc117/).

Checks the arguments RFC 117 suggests for each of thirteen error conditions against the fixed 80-bit ERR text portion, keeping the seven conditions from Document No. 1 distinct from the six the note proposes. The 72-bit fragment cap plus an 8-bit op code is exactly the 80-bit budget, and condition (l) cannot fit at all. Source is MIT-licensed; hosting is static.

## RFC 118 — Facility documentation completeness checker

Covered RFC 118; next RFC 119. [Go source, tests and run instructions](cmd/facdoc118/) · [Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc118/).

Reports which elements of a functional document are present, present by reference to a named common document, or missing, keeping the user-site type (c) gap and silence on the no-special-conventions question in their own categories. It judges presence only: a document can score full marks and be wholly wrong. Source is MIT-licensed; hosting is static.
