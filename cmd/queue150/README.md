# RFC 150: Use of IPC Facilities: A Working Paper

Kalin’s working paper argued that IPC must serve usage patterns beyond moving bits: message boundaries, partial delivery, buffer guarantees, wakeup conditions, ownership and error handling. It distinguished message capacity from bit capacity, anticipating modern backpressure and queue admission concerns.

## Official status

[Official text](https://www.rfc-editor.org/rfc/rfc150.txt) · [RFC Editor record](https://www.rfc-editor.org/info/rfc150/)

Verified 21 December 2026: status UNKNOWN; source Legacy, with no modern Standards Track category assigned. Published May 1971. No errata URL is listed in the JSON metadata. Historical category codes are not modern standards categories.

- updates: none listed
- updated by: none listed
- obsoletes: none listed
- obsoleted by: none listed

## Applications

1. Explore banking event queue backpressure.
2. Model cloud worker admission.
3. Compare message-count and byte-count limits.

## Selected exercise and tradeoffs

A bounded FIFO of bit strings with independent message and bit limits. Enqueue validates both limits before mutation; dequeue releases both credits. Empty messages are allowed and consume one message slot. Modern bounds are 1000 messages and 65536 bits. No concurrency, partial-message streaming, wakeup scheduler or historical IPC API is implemented.

Educational offline model, not historical standards compliance or a production recommendation. Uses fictional data, the Go standard library and explicit function arguments. The CLI runs a fixed reproducible demo; edit demo() or call functions in tests for alternatives. No live backend or external side effects.

## Run

From the repository root with Go 1.22 or newer:

```sh
go run ./cmd/queue150
go test -race ./cmd/queue150
go test -race ./...
go vet ./...
go build ./...
```

The CLI emits JSON and exits nonzero on errors. main_test.go covers valid behavior and boundary/error cases relevant to this model. These checks do not establish historical interoperability or production readiness.

## Actual saved Go output

```json
{"MaxMessages":2,"MaxBits":8,"Messages":["1010","11"],"Bits":6}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc150/). Static hosting displays saved output, not a running Go backend. Repository license: MIT.

Covered RFC: 150; next numerical RFC: 151. Completion is tracked in research/series-progress.json.
