# RFC 157: Invitation to the Second Symposium on Problems in the Optimization of Data Communications Systems

Cerf invited NWG participants to publish work on networking protocols and software. The 1971 symposium call requested full drafts of no more than 5000 words with an informative abstract and listed submission milestones. This is an administrative call for papers; its dates are historical.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc157.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc157/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Prepare a banking engineering conference draft.
2. Check cloud architecture whitepapers.
3. Create open-source documentation submission gates.

## Selected exercise and tradeoffs

A submission checklist counting whitespace-separated words in body plus abstract, requiring a nonblank abstract and a total no greater than 5000. Counting the abstract toward the total is an explicit conservative lab choice because the call does not define counting rules. The tool cannot judge informativeness or scientific merit and does not submit anything.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/submission157
go test -race ./cmd/submission157
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"Words":12,"Issues":[]}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc157/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 157; next numerical RFC: 158. Completion is tracked in research/series-progress.json.
