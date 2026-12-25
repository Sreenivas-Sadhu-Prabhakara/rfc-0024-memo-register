# RFC 198: Site Certification - Lincoln Labs 360/67

Heafner reported exercising Lincoln Labs NCP, ICP, ASCII TELNET, login, CMS access and operator communication, including smooth multi-message responses under moderate to heavy load. This updates 193 and is obsoleted by 214. A historical site report is not certification of any current service.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc198.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc198/)

Verified 25 December 2026: status UNKNOWN; source Legacy, no modern Standards Track category assigned. Published July 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: RFC193
- updated by: none listed
- obsoletes: none listed
- obsoleted by: RFC214

## Applications

1. Review banking API release evidence.
2. Audit cloud interoperability test records.
3. Distinguish load observations from formal certification.

## Selected exercise and tradeoffs

A fictional checkout evidence gate requiring named results plus explicit environment and load notes. Each result is pass, fail or untested; missing results count as untested. Return nonpass checks, never infer a pass from a note. This audits supplied records, runs no network tests and awards no real standards certification.

Educational offline model, not historical compliance or a production recommendation. Uses fictional data, Go standard library and explicit function arguments. CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From repository root with Go 1.22 or newer:

```sh
go run ./cmd/checkout198
go test -race ./cmd/checkout198
go test -race ./...
go vet ./...
go build ./...
```

CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and relevant boundary/error cases. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
[{"Check":"load responses","Result":"untested"}]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc198/). Static saved output, not a running Go backend. License: MIT.

Covered RFC: 198; next numerical RFC: 199. Completion: research/series-progress.json.
