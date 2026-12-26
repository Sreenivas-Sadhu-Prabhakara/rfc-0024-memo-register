# RFC 202: Possible Deadlock in ICP

RFC 202 identifies a deadlock in implementations of the early Initial Connection Protocol: if each party opens the same direction first and waits for its match before issuing the other request, neither can advance. The recommended approach issues both complementary operations without an intervening wait, or uses the specified common ordering when serialization is unavoidable. The enduring lesson is to analyze dependencies and ordering before blocking; current distributed workflows and resource acquisition can suffer analogous cycles.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc202.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc202.json) · [RFC information](https://www.rfc-editor.org/info/rfc202)

## Applications

- Detect circular waits in a payments workflow design.
- Lint cloud startup dependency graphs.
- Explain complementary handshake ordering in a networking classroom.

## Selected exercise and tradeoffs

Choose a general directed wait-for graph cycle detector, using depth-first search and an active recursion stack. Return one concrete cycle, including the repeated starting node, or an empty list. Nodes and edges are validated; duplicate edges are harmless; cap nodes at 256 and edges at 4096 as lab limits. A cycle indicates structural potential for deadlock, not proof of a live runtime hang; an acyclic snapshot does not prove eventual progress. No ICP implementation or network connections. Snapshot analysis is simple but misses changing runtime dependencies.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/waitgraph202
go test -race ./cmd/waitgraph202
go vet ./cmd/waitgraph202
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
[
  "client-send",
  "server-send",
  "client-send"
]
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc202/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **203**.
