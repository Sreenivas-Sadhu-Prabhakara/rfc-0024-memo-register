# RFC 64: Getting Rid of Marking

M. Elie of UCLA wrote in July 1970 to argue that marking should go. Marking let a message's text start on a word boundary by padding out the last word of the leader and setting a single 1 bit in front of the text. That suited the sending Host but not a receiving Host of a different word length, which had to detect the first 1 after the leader and then shift the whole message — about 12 microseconds per double word on UCLA's 32 bit Sigma 7, roughly 1.5 milliseconds for a full regular message, around a third of the cost of translating it into the local character code. The padding bits also went on the wire for nothing: a one character text from the Sigma 7 cost 112 transmitted bits to carry 8 bits of information, an efficiency of 0.07. Elie's remedy was a counter to 32 added to the Host-Imp interface at both ends, after which the unused bits in the last leader word are never transmitted and the text begins at the receiving Host's next word boundary. The author calls the decision "not of our competence" and offers the note only as a suggestion.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc64.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc64.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank binary format overhead analysis; cloud serialization planning; networking word-alignment teaching. Selected: Compute padding to place text after a leader on the next host word boundary.

For each named case the lab takes a leader width and a receiving host's word length, and reports the padding bits between the end of the leader and the first bit of text, the bit offset the text starts at, and how many whole host words the padded leader occupies. The padding is `(word - leader mod word) mod word`, computed on unsigned 32 bit integers; it is zero exactly when the leader already ends on a word boundary, as it does on the 32 bit Sigma 7 that sends it. The committed sample walks the machine widths the note names: the 36 bit receiving Host of figure 2.2, the Sigma 7's own 32 bits, and the 24 bit sending Host of figure 2.1.

## Boundaries and tradeoffs

Arithmetic only, not the proposed interface hardware, bit transmission or a performance benchmark. No claim to reproduce the wire diagrams on pages 5 and 6 of the archived text, which the machine-readable version does not contain. Educational exercise, not historical standards compliance.

Two modelling choices were added in this upgrade. The single case the pre-upgrade `main()` carried in its source is now data: a run reads one JSON object of named cases from stdin, so the same arithmetic runs over several machine widths and the hosted page can be regenerated from the committed input. Second, arithmetic is on `uint32` rather than `int`, so a negative width is impossible by type instead of by check: JSON rejects a negative or fractional field at decode time, which fails the whole run. A leader is accepted up to 1048576 bits and a host word up to 1024 bits — the pre-upgrade bound — which keeps leader plus padding inside `uint32`. A case outside those bounds is reported as an `error` on that case rather than failing the run, so the committed sample can show a rejection on the page; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/alignment64 < cmd/alignment64/scenario.json
go test -race ./cmd/alignment64
go vet ./cmd/alignment64
go build ./cmd/alignment64
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Sigma 7 leader into a 36 bit receiving host (figure 2.2)",
      "leader_bits": 32,
      "word_bits": 36,
      "padding_bits": 4,
      "text_start_bit": 36,
      "leader_words": 1
    },
    {
      "name": "Sigma 7 leader into its own 32 bit word, nothing wasted",
      "leader_bits": 32,
      "word_bits": 32,
      "padding_bits": 0,
      "text_start_bit": 32,
      "leader_words": 1
    },
    {
      "name": "Sigma 7 leader into a 24 bit sending host (figure 2.1)",
      "leader_bits": 32,
      "word_bits": 24,
      "padding_bits": 16,
      "text_start_bit": 48,
      "leader_words": 2
    },
    {
      "name": "Rejected: a host word length of zero bits",
      "leader_bits": 32,
      "word_bits": 0,
      "padding_bits": 0,
      "text_start_bit": 0,
      "leader_words": 0,
      "error": "host word length must be 1..1024 bits, got 0"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They keep every case the pre-upgrade tests covered — the 24, 32 and 36 bit words, a zero-width leader, and the exhaustive alignment invariant over word lengths 1..64 and leaders 0..512 — and pin the formerly hardcoded 32-into-36 input to its original answer of 4 padding bits in a test named for it. Boundary values are tested rather than only typical ones: a zero leader, a one bit leader, a one bit word, the maximum word, the maximum leader, and the largest `uint32` for both fields. Rejections cover a zero word length, a word length past the maximum, a leader past the maximum, an empty case list, twenty-one cases, and blank, untrimmed, overlong and duplicate case names. Harness tests pin the committed sample's computed values, unknown fields, trailing JSON, a negative and a fractional field, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc64/) is static saved Go output, not a live backend.
