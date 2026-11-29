# RFC 38 multiplexing and pause-scope inspector

RFC 38, Comments on Network Protocol from NWG/RFC #36, by Stephen M. Wolfe (20 March 1970), argues for leaving room to multiplex connections over links. It raises destination identification and whether flow-control commands should affect a whole link or one connection. It proposes preparatory changes and leaves alternatives unresolved; this is not a complete multiplexing specification.

Official text read and metadata verified 2026-11-29:
https://www.rfc-editor.org/rfc/rfc38.txt
https://www.rfc-editor.org/rfc/rfc38.html
https://www.rfc-editor.org/info/rfc38
https://www.rfc-editor.org/rfc/rfc38.json

Category/status UNKNOWN; source/stream Legacy. No updates, updated-by, obsoletes or obsoleted-by relationships are listed. Its discussion of RFC 36 is contextual, not a formal update relationship.

Three modern applications inspired by the design question:
1. Banking batch and interactive API traffic sharing one transport.
2. Cloud tunnel stream identification and isolation exercises.
3. Distributed worker-channel pause-scope diagnostics.

Selected exercise: an offline Go inspector for connection mappings and independent delivery probes. A connection has a name, an 8-bit link label and a 32-bit destination tag. A probe specifies a link, optional destination_socket, and optional named pause_target. It finds matching destinations, then compares a whole-link pause with a pause of only the named connection. Each probe starts fresh; pauses do not persist between probes.

Routing uses the pair (link, destination tag). Without a tag, all connections on that link are candidates. Zero candidates means unmapped; more than one means ambiguous. Neither case is delivered. A pause never resolves an ambiguous destination. A unique mapping is deliverable only if its destination is outside the selected pause scope. Here deliverable means only these two checks pass.

Example: batch-payments and balance-api share link 7, while audit-export uses link 8. Pausing batch at link scope blocks balance as well; connection scope preserves balance eligibility. A missing tag on link 7 remains ambiguous under either pause scope.

Tradeoff: multiplexing reduces the need for distinct link identifiers, but requires destination information and explicit control scope. This model does not measure throughput, scheduling fairness, head-of-line blocking, capacity, buffer use, wire overhead, or performance. It does not model historical commands, encoding, full socket semantics, actual traffic, or peer negotiation. The tags are symbolic identifiers; historical parity rules are outside this exercise. These historical proposals are not production networking recommendations or standards-compliance claims.

Run at repository root with Go 1.22+:
```sh
go run ./cmd/multiplex38 < cmd/multiplex38/topology.json
go run ./cmd/multiplex38 -html < cmd/multiplex38/topology.json > docs/rfc38/index.html
go test -race ./...
go vet ./...
go build ./...
```

Input: one JSON object with 1–100 connections and 1–100 probes. Names must be trimmed 1–100 byte strings. Connection names and (link,socket) pairs must be unique; probe names must be unique. Links range 0..255, tags 0..4294967295; omitted numeric fields default to zero. Tags may repeat on different links. A missing or null destination_socket means no tag; explicit zero is a real tag. Unknown pause targets are input errors. An omitted or empty pause_target means no pause. This exercise allows link zero as a symbolic label and does not assign a real control link.

Unknown JSON fields, trailing values, input above 64 KiB, numeric overflow and invalid topology are rejected with a nonzero exit. Well-formed probes with ambiguous, unmapped, or blocked outcomes produce reports and zero exit for inspection; no automatic routing or policy enforcement occurs.

Tests cover missing/unknown destination tags, both pause scopes, unrelated links, composite routing keys, explicit zero and maximum tags, input order independence, invalid input and HTML escaping. CI checks generated-report consistency.

Hosted static report: https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc38/
No live backend is deployed. Run the CLI for custom input. Source is MIT-licensed under the repository license. Standalone repository creation remains pending: the connector lacks a creation operation, the CLI is signed out, and the browser requires GitHub sign-in; actual source is preserved in the existing public repository.

Covered RFC 38; next RFC 39. RFC 26 was previously flagged Not Issued.
