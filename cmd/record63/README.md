# RFC 63: Belated Network Meeting Report

Vint Cerf wrote this note on 31 July 1970 to report, belatedly, a Network Working Group meeting hosted at Lincoln Labs on 8 May 1970. Three topics were discussed: Lincoln Lab's Local Interaction Language, records and message format in host-to-host information exchange, and miscellaneous gripes. The second produced the decisions this lab reads: records may begin anywhere within a message, the first 8 bits of a record are reserved for type information, and the first transmission on a connection starts a record. The meeting also permuted the type byte proposed in NWG/RFC #42 into six values, and noted that records and messages are independent of the flow-control protocol, so receiving a message carries no semantic importance while receiving a record may start an interpretation process. The note is an administrative report with an attendee list, not a specification.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc63.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc63.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank envelope inspection; cloud format registries; distributed record metadata teaching. Selected: Inspect one externally delimited record type and preserve its payload; local types consume a second type byte.

The six type-byte values the meeting agreed on are type 0, a bit string of arbitrary length with no further type bytes to follow; type 1, 8-bit ASCII; type 2, EBCDIC; type 3, MOD 33 TTY 7-bit ASCII; type 4, YOUR Local, followed by another type byte; and type 5, MY Local, also followed by another type byte. For each named record in the scenario the lab reads the type byte off the front, names the type, consumes the second type byte a local type carries, and reports the remaining octets as the payload, untranslated, together with an ASCII reading of them. A type byte outside 0..5, an empty record, or a local record that ends before its second type byte is refused.

## Boundaries and tradeoffs

An administrative meeting report inspires an inspector, not an invented transport. It does not discover record lengths, which RFC 63 does not define, does not locate where one record ends and the next begins inside a message, does not translate EBCDIC, does not validate character encodings, and does not parse a whole stream or connection. A local type's second byte is reported but never interpreted, because the note leaves its meaning to the two hosts that agreed on it. The ASCII column is one reading of the payload bytes and means nothing for a bit string or an EBCDIC record; bytes outside printable ASCII are escaped as `\xNN`. This is an educational exercise, not historical standards compliance.

Modelling choices added by this upgrade. The record that used to be hardcoded inside `main()` is now data: a scenario carries a set of named cases, each a record given as decimal octets, so one report can compare several records and the committed sample pins the page. A record of more than 1024 octets, or an element outside 0..255, is refused per case and recorded in that case's `error` field with its type left unset, rather than failing the whole report, so a rejected input stays visible on the hosted page beside the accepted ones. Scenario-envelope validation — between 1 and 20 cases, with unique trimmed names of 1 to 100 bytes — rejects the whole run with a nonzero exit, as do unknown fields, trailing JSON and input over 64 KiB.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/record63 < cmd/record63/scenario.json
go test -race ./cmd/record63
go vet ./cmd/record63
go build ./cmd/record63
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Type 1, 8-bit ASCII: the record this lab shipped with",
      "record": [
        1,
        65
      ],
      "type_byte": 1,
      "type": "ascii8",
      "payload": [
        65
      ],
      "payload_text": "A"
    },
    {
      "name": "Type 4, YOUR Local: the second type byte is consumed",
      "record": [
        4,
        9,
        65,
        66
      ],
      "type_byte": 4,
      "type": "your-local",
      "local_type_byte": 9,
      "payload": [
        65,
        66
      ],
      "payload_text": "AB"
    },
    {
      "name": "Type 0: an arbitrarily long record, no further type bytes",
      "record": [
        0,
        72,
        73
      ],
      "type_byte": 0,
      "type": "bits",
      "payload": [
        72,
        73
      ],
      "payload_text": "HI"
    },
    {
      "name": "Rejected: type 6, which the meeting did not define",
      "record": [
        6,
        65
      ],
      "payload": [],
      "payload_text": "",
      "error": "the record was not inspected: unknown type"
    }
  ]
}
```

The first case is the record `[1, 65]` that the pre-upgrade lab hardcoded in `main()`; supplied as input it still reports `ascii8` with the payload `A`, and `TestFormerlyHardcodedRecordStillReportsAscii8A` pins that.

Tests are in `model_test.go` (every one of the six types, an empty payload after the type bytes, payload copying, the per-case rejections the pre-upgrade tests covered — empty record, local type missing its second byte, undefined type byte — plus out-of-range octets, the 1024-octet record boundary, case independence, and the scenario rejections: empty case list, far too many cases, blank, whitespace, untrimmed, over-long and duplicate names) and `main_test.go` (the committed sample's computed values, HTML rendering and escaping, unknown fields, trailing JSON, oversized input, wrong and fractional types, and output write errors).

Regenerate the page with `go run ./cmd/record63 -html < cmd/record63/scenario.json > docs/rfc63/index.html`. The [hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc63/) is static saved Go output, not a live backend.
