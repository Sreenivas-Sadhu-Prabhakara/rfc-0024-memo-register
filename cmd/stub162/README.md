# RFC 162: NETBUGGER3

Kampe described NETBUGGER3 for simulating unavailable servers and observing protocol interactions across up to twelve connections. The modern lesson is testing against a controlled peer before a real dependency is ready. The archive contains duplicated prose; its errata record must be distinguished from protocol behavior.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc162.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc162/)

Verified 22 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. [Verified editorial erratum 6589](https://www.rfc-editor.org/errata/eid6589), reported and verified 24 May 2021, removes a duplicated paragraph. It changes prose, not protocol behavior. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Test a banking API consumer before sandbox availability.
2. Model cloud dependency responses.
3. Exercise distributed client ordering.

## Selected exercise and tradeoffs

An offline exact-request scripted stub. A sequence of expected requests yields predefined responses; mismatches do not advance the script. It never connects to or edits third-party traffic. This is a local testing model, not NETBUGGER3 implementation, encoding support or a network interception tool.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/stub162
go test -race ./cmd/stub162
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases; it does not establish historical interoperability or production readiness.

## Actual saved Go output

```json
"ready"
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc162/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 162; next numerical RFC: 163. Canonical completion: research/series-progress.json.
