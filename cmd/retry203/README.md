# RFC 203: Achieving reliable communication

RFC 203 proposes a nonstandard reliability approach that separates internal message consistency from sequence consistency and infers loss from missing replies or later messages. It discusses stop-and-wait, pipelined outstanding messages, retransmission cost and a start/stop race: silence can mean either a failed channel or the end of a conversation. Today retry limits, duplicate handling and uncertain completion remain central in banking APIs and distributed messaging.

Official RFC Editor metadata checked 26 December 2026: status **UNKNOWN**, source **Legacy** (no modern standards-track category listed). updates: none listed; updated_by: none listed; obsoletes: none listed; obsoleted_by: none listed. Errata URL: none listed. No listed obsoleting relationship does not establish modern suitability.

[Official text](https://www.rfc-editor.org/rfc/rfc203.txt) · [Official metadata](https://www.rfc-editor.org/rfc/rfc203.json) · [RFC information](https://www.rfc-editor.org/info/rfc203)

## Applications

- Study retry uncertainty for payment requests.
- Compare loss and lost-ack outcomes in cloud queues.
- Teach stop-and-wait recovery and duplicate suppression.

## Selected exercise and tradeoffs

Choose a deterministic stop-and-wait fault simulation. Every message has a stable ID; each attempt is explicitly delivered, lost, corrupted, or delivered with its acknowledgement lost. An in-memory receiver records each ID once. Payload CRC32 detects accidental corruption in this model; it provides no authentication. Retry exhaustion returns partial results and an error, even when a message was delivered but its acknowledgement lost. Limit messages to 100, payloads to 1024 bytes and attempts to 100 per message. Invented stable IDs, finite retry budget and deduplication replace rather than implement RFC 203 start/stop rules. No timers, real transport, durable dedupe, payment execution or exactly-once guarantee. Memory dedupe is easy to inspect but disappears on restart.

Educational offline model inspired by the document, not standards compliance, historical interoperability or a production recommendation. All examples are fictional. Nothing is sent to external systems. This source is MIT licensed under the repository LICENSE.

## Run and check

Go 1.22 or later; standard library only. From repository root:

```sh
go run ./cmd/retry203
go test -race ./cmd/retry203
go vet ./cmd/retry203
bash scripts/check-batch-0199-0208.sh
```

The CLI runs the fixed fault/boundary example below; change inputs in demo() to explore alternatives. Unit tests cover additional error and boundary behavior. expected.json pins the executable result; the batch script verifies it.

```json
{
  "Delivered": [
    "payment-demo-1",
    "payment-demo-2"
  ],
  "Attempts": 4
}
```

[Hosted static report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc203/). Hosting serves this explanation and saved Go output; there is no live Go backend. Next numerical RFC: **204**.
