# RFC 153: SRI ARC-NIC status

The ARC-NIC report described migration bugs, uncertain capacity, staged network access, training and document distribution. Stage 0 initially allowed two concurrent network users. Later capacity estimates depended on tuning and experience. It also emphasized unique document numbers for revisions.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc153.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc153/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Model a banking API pilot cohort.
2. Explore cloud canary admission limits.
3. Test controlled rollout capacity.

## Selected exercise and tradeoffs

A configurable staged admission model with distinct allowed-site sets and a concurrency cap. Opening returns a unique local session ID; duplicate close, unknown site and exhausted capacity fail. The demo uses a two-user pilot inspired by Stage 0. This is a modern offline model, not a historical network service or actual capacity measurement.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/rollout153
go test -race ./cmd/rollout153
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Limit":2,"Allowed":{"pilot":true},"Sessions":{"1":"pilot","2":"pilot"},"Next":2}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc153/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 153; next numerical RFC: 154. Completion is tracked in research/series-progress.json.
