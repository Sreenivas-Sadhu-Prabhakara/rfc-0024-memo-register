# RFC 134: Network Graphics meeting

## Purpose, history and relevance

Vezza announced the July 1971 Network Graphics Meeting, deadlines for reservations and working notes, and a reading bibliography. Each presenting organization was expected to contribute notes and a talk; requested speaking times would be scaled to fit the schedule. This is administrative history, not a graphics protocol.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc134.txt) · [Current record](https://www.rfc-editor.org/info/rfc134/) · [Metadata](https://www.rfc-editor.org/rfc/rfc134.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Allocate architecture review presentation slots.
2. Fit incident review talks into a fixed meeting.
3. Plan a banking API design workshop.

## Selected Go exercise and tradeoffs

A proportional integer-minute agenda allocator. Positive requested minutes and a nonnegative total budget are bounded at 10000; at most 1000 speakers, unique names. It uses largest remainders with input-order ties. Zero budget gives zero slots. This modern apportionment rule illustrates the stated scaling idea; the RFC does not specify this algorithm. Very short slots may be unusable in a real meeting.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/agenda134
go test -race ./cmd/agenda134
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
[23,15,7]
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc134/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 134; next numerical document: 135. Batch completion is tracked separately in research/series-progress.json.
