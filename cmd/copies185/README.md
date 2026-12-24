# RFC 185: NIC distribution of manuals and handbooks

North asked participants producing manuals and handbooks to provide 100 copies to NIC. Distribution approached 80 recipients, with additional copies needed for additions and replacements. This is historical administrative logistics, not a protocol or a current printing requirement.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc185.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc185/)

Verified 24 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Plan banking platform handbook distribution.
2. Budget cloud training materials.
3. Audit open-source workshop inventory.

## Selected exercise and tradeoffs

Compute a fictional copy budget from produced copies, recipient count and reserve. Return surplus or shortage against recipients plus reserve; inputs are bounded to one million. The demo uses 100, 80 and 20, illustrating the memo’s planning scale without treating an approximate count as an exact historical roster.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/copies185
go test -race ./cmd/copies185
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Needed":100,"Surplus":0,"Shortage":0}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc185/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 185; next numerical RFC: 186. Completion: research/series-progress.json.
