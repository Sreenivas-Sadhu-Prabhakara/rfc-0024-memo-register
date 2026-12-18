# RFC 129: Request for comments on socket name structure

## Purpose, history and relevance

In April 1971 Harslem, Heafner and Meyer compared arbitrary socket identifiers, host directories, user IDs and program identifiers. They identified collisions and a directory lookup becoming stale after a socket was reassigned. Stable service identity and transient connection identity remain separate concerns in cloud discovery. Socket names alone do not authenticate users.

[Official RFC Editor text](https://www.rfc-editor.org/rfc/rfc129.txt) · [Current record](https://www.rfc-editor.org/info/rfc129/) · [Metadata](https://www.rfc-editor.org/rfc/rfc129.json)

Verified 18 December 2026: published April 1971; status **UNKNOWN**, source/category **Legacy**. This is a legacy document, with no modern Standards Track category assigned by the record. No errata URL is listed in the metadata.

- updates: none listed
- updated by: RFC147
- obsoletes: none listed
- obsoleted by: none listed

## Three applications

1. Detect stale banking API service discovery entries.
2. Model cloud service registration generations.
3. Test endpoint reuse in a distributed worker pool.

## Selected Go exercise and tradeoffs

A generation-tagged in-memory directory inspired by the stale lookup example. Register rejects occupied sockets; release and resolve require an exact generation. A new registration increments a global generation. This is a modern educational safeguard, not a historical wire field, authentication system or distributed registry. No TTL, persistence or concurrency API is provided.

This is an educational offline model inspired by the historical document, not a standards-compliant protocol implementation or a production recommendation. Examples use fictional data. The package is independent and uses only the Go standard library. Input values are explicit arguments to the functions in main.go. The CLI runs a fixed, reproducible demonstration; edit demo() to explore another case. It does not accept user input or run an HTTP backend.

## Run and test

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/directory129
go test -race ./cmd/directory129
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits one JSON value and exits nonzero on demonstration or output errors. The tests in main_test.go cover valid behavior and boundary/error behavior; run them to inspect the exact assertions. The all-byte test in RFC 132 exhausts 256 encodings; RFC 133 covers all 32 condition combinations; RFC 134 checks budget conservation for 0–100 minutes. Small pure functions make policy choices visible but do not test real distributed failures or historical interoperability.

## Actual saved Go output

```json
{"current":{"Service":"payments","Socket":7,"Generation":2},"stale_resolves":false}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc129/) displays this saved output and explanation. It is static hosting, not a live Go backend.

License: repository MIT license. Covered RFC: 129; next numerical document: 130. Batch completion is tracked separately in research/series-progress.json.
