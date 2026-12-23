# RFC 169: COMPUTER NETWORKS

Crocker announced a 1971 computer networks workshop intended to promote focused discussion of tentative systems and alternatives. Participation was by invitation and limited to 65 people. This is an administrative notice; its dates, fee and contact details are historical.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc169.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc169/)

Verified 23 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Plan a banking architecture workshop.
2. Audit cloud design review participation.
3. Organize open-source networking discussions.

## Selected exercise and tradeoffs

A fictional invitation-plan validator: at most 65 selected participants, unique nonempty IDs and a declared discussion topic for each. It checks a supplied plan rather than selecting people or sending invitations. Capacity alone cannot establish a useful or representative workshop.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/workshop169
go test -race ./cmd/workshop169
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"ID":"fictional-reviewer","Topic":"API integration"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc169/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 169; next numerical RFC: 170. Completion: research/series-progress.json.
