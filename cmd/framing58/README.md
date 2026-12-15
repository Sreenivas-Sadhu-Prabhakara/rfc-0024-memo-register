# RFC 58: Logical Message Synchronization

T. P. Skinner of MIT Project MAC wrote in June 1970 to reopen a question raised at the last network meeting: the distinction between logical and physical messages. The meeting had argued in favour of never running two logical messages together, so that a logical message always begins on a physical message boundary, but that left the end of a logical message unlocated. Skinner's own suggestion, using the first partial physical message as the end marker, "was thrown out for a number of very valid reasons", and the solution that "seemed most pleasing" was to precede each logical message with some sort of bit count or data type specification. The note deliberately prescribes nothing: Skinner writes that he has "not intended to suggest a solution to the problem, but merely bring it to light".

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc58.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc58.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations, and RFC 58 is a problem statement rather than a proposed format.

## Applications and exercise

Bank event framing; cloud log corruption teaching; distributed stream parsing. Selected: Two-byte byte-count prefixes with a 1024-byte frame limit; arbitrary read chunks are supported.

RFC 58's worry is what happens once the relation between physical and logical messages is severed: the network becomes "a virtually infinite bit stream with no physical delineations". A logical header and bit count per message work "as long as there are no errors along the line", but if a bit is dropped there is no way to find the start of the next logical message other than brute force, shifting the message bit by bit "and seeing if the data looked reasonable" — slow, and liable to produce false synchronism. This lab reads exactly that kind of stream. Each logical message is preceded by a two-byte big-endian byte count and nothing else marks its boundaries, so the decoder has to believe the count: it cannot tell a good one from a corrupted one. Each named case reports the messages recovered from one octet stream, or the point at which the stream stopped being readable. A case may also specify how many bytes each read returns, which shows that the decoder does not depend on physical read boundaries — and so cannot use them to resynchronize either.

## Boundaries and tradeoffs

A modern byte-count format stands in for the bit count RFC 58 discusses; it is not a historical encoding and offers no resynchronization guarantee. The decoded output has no total-memory bound of its own beyond the 64 KiB input limit. The lab implements none of the partial recoveries the memo sketches: no error message back to the sending host, no cease-and-flush handshake to reach a known message boundary, and no reinstated physical boundary whose first bytes could be tested against the pattern of a logical header. The 1024-byte ceiling on one message is a safety limit on a reader that must allocate before it can verify, not an RFC 58 figure.

Three modelling choices were added in this upgrade. The stream now arrives as hex in a JSON scenario rather than as raw binary on stdin, so a corrupted stream can be committed, read and reviewed; spaces are allowed in the hex so a sample can separate each count from its payload. A run carries several named cases, so one report can place a clean stream, the same stream read one byte at a time, and a damaged stream side by side. And a stream the decoder refuses is reported in place, as an `error` on that case with no frames, instead of failing the whole run; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. That keeps the committed sample able to show a rejection on the hosted page. Educational exercise, not historical standards compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/framing58 < cmd/framing58/scenario.json
go test -race ./cmd/framing58
go vet ./cmd/framing58
go build ./cmd/framing58
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Two logical messages, each preceded by its byte count",
      "stream": "0003 616263 0001 78",
      "bytes": 8,
      "frames": [
        {
          "index": 1,
          "length": 3,
          "hex": "616263",
          "text": "abc"
        },
        {
          "index": 2,
          "length": 1,
          "hex": "78",
          "text": "x"
        }
      ]
    },
    {
      "name": "The same stream delivered one byte per read",
      "stream": "0003 616263 0001 78",
      "bytes": 8,
      "chunk": 1,
      "frames": [
        {
          "index": 1,
          "length": 3,
          "hex": "616263",
          "text": "abc"
        },
        {
          "index": 2,
          "length": 1,
          "hex": "78",
          "text": "x"
        }
      ]
    },
    {
      "name": "Rejected: a single corrupted bit in a byte count derails every later message",
      "stream": "0003 6869 0005 7468657265",
      "bytes": 11,
      "frames": [],
      "error": "frame exceeds 1024 bytes"
    },
    {
      "name": "Rejected: a logical message cut short mid-payload",
      "stream": "0005 6162",
      "bytes": 4,
      "frames": [],
      "error": "truncated payload: unexpected EOF"
    }
  ]
}
```

A rejected stream reports no messages at all, not a partial list: the decoder stops at the first count it cannot honour and everything after that point is unreadable without the brute-force search RFC 58 describes. In the third case a single corrupted bit in the first byte count (`0002` read as `0003`) swallows the following count byte, so the decoder then reads `05 74` as a 1396-byte count and gives up — a clean demonstration that a believed count carries no way to detect its own corruption.

Tests are in `model_test.go` and `main_test.go`. They cover the decoded messages for clean streams, a declared count of zero, non-printable payload rendering, and every rejection the pre-upgrade tests covered: a single header byte, a truncated payload, a count of 1025, the maximum possible count, and a trailing header byte after a good message, plus the 1024-byte boundary, odd and non-hex stream digits, a negative chunk size, and agreement between whole-stream reads and every read size from one byte upward. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc58/) is static saved Go output, not a live backend.
