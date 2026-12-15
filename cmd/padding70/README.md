# RFC 70: A Note on Padding

S. Crocker of UCLA wrote on 15 October 1970 that the padding on a message is a string of the form `10*` — one 1 bit followed by zeros. For a Host whose word length is 16, 32, 48 bits and so on, that string necessarily lies in the last word received from the Imp; for a Host at least 16 bits wide whose word length is not a multiple of 16, the 1 bit falls in either the last word or the one before it, and if it falls in the one before it the last word is all zero. Finding which bit the 1 is, Crocker calls an unpleasant coding task: the obvious method tests the low-order bit and shifts right one position at a time. The note offers better. Under two's complement, combining `W`, `W-1`, `-W` and the complement of `W` with AND, OR and exclusive OR gives useful forms — `W AND W-1` removes the low-order 1 bit, and `W AND -W` isolates it. The rest of the note treats the separate problem of naming the position of a bit already isolated: repeated shifting, floating normalization hardware such as the PDP-10's JFFO instruction (awkward on the hexadecimal normalization of IBM 360s and XDS Sigma 7s), or division by a well-chosen divisor `p` with a `mod(2^k, p)` lookup table, for which Crocker tabulates good divisors, derives `R(p)` — the order of 2 mod p — and connects it to Euler's totient. Bob Kahn commented on an early draft and Alex Hurwitz supplied the number-theoretic names.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc70.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc70.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC 228; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank binary field inspection; cloud bitmap diagnostics; networking padding education. Selected: Isolate the least-significant set bit using unsigned 64-bit arithmetic.

For each named case the lab computes `w & (^w + 1)` — the note's `W AND -W`, written without unary minus because the word is unsigned — and reports the isolated bit, its index `k` counted from the low end (which is also the word's trailing-zero count and the number of pad zeros that follow the marker), the word with that bit removed by `W AND W-1`, which is RFC 70's other named form, and the width `n-k-1` of the `x....x` field above the marker in the note's diagram, for `n` = 64. A zero word is rejected, because RFC 70's derivation begins "let W be a non-zero word" and an all-zero word has no low-order 1 bit to find.

## Boundaries and tradeoffs

The division and table look-up method is **not implemented**: the lab computes no `mod(2^k, p)` table, no `R(p)`, and searches for no good divisors, which is what most of RFC 70 is about. It does not read a real Imp message or strip its padding, and it does not implement the shift-and-test or normalization-hardware methods the note compares. Unsigned `uint64` arithmetic intentionally wraps, and that wrap is the point: `^w + 1` is the two's complement negation the note assumes. Educational model, not historical compliance.

Three modelling choices were added in this upgrade and are mine, not the note's. First, the single input the pre-upgrade `main()` carried in its source is now data: a run reads one JSON object of named cases from stdin, so the same arithmetic runs over several words and the hosted page can be regenerated from the committed input. Second, the word length `n` is fixed at 64, so the reported data-bit width is relative to a 64 bit word rather than to any Host RFC 70 names; the note itself is written for arbitrary `n`. Third, a zero word is reported as an `error` on that case rather than failing the run, so the committed sample can show a rejection on the page; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero, as does a negative, fractional or out-of-range word, which JSON rejects at decode time.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/padding70 < cmd/padding70/scenario.json
go test -race ./cmd/padding70
go vet ./cmd/padding70
go build ./cmd/padding70
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "The word 40 the pre-upgrade lab hardcoded, marker at bit 3",
      "word": 40,
      "low_bit": 8,
      "bit_index": 3,
      "cleared": 32,
      "data_bits": 60
    },
    {
      "name": "Marker alone in the top bit, the whole rest of the word is pad",
      "word": 9223372036854775808,
      "low_bit": 9223372036854775808,
      "bit_index": 63,
      "cleared": 0,
      "data_bits": 0
    },
    {
      "name": "Every bit set, so the marker is already the low-order bit",
      "word": 18446744073709551615,
      "low_bit": 1,
      "bit_index": 0,
      "cleared": 18446744073709551614,
      "data_bits": 63
    },
    {
      "name": "Rejected: an all-zero word has no low-order 1 bit",
      "word": 0,
      "low_bit": 0,
      "bit_index": 0,
      "cleared": 0,
      "data_bits": 0,
      "error": "zero word: RFC 70 isolates the low-order bit of a non-zero word only"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They keep every sweep the pre-upgrade tests ran — each of the 64 single-bit words isolating to itself, and all 65535 nonzero 16 bit words asserting the result is a single power of two that is set in the input and is the lowest such bit (`w mod 2v = v`) — and add a cross-check that the isolated bit's index equals the whole word's trailing-zero count. The formerly hardcoded input is pinned to its original answer in a test named for it: `low(40)` still yields 8, at bit index 3, leaving 32 when removed. Boundary words are tested rather than only typical ones: 1, 2, 40, `1<<63`, `math.MaxUint64`, `1<<63 | 1`, and `math.MaxUint64 >> 1`. Zero is rejected both by `low` directly and, as an in-place `error`, through the report. Envelope rejections cover an empty case list, twenty-one cases, and blank, untrimmed, overlong and duplicate case names. Harness tests pin the committed sample's computed values, unknown fields, trailing JSON, a negative, fractional and past-`uint64` word, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc70/) is static saved Go output, not a live backend.
