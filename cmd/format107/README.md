# RFC 107: Output of the Host-Host Protocol Glitch Cleaning Committee

The Host-Host Protocol Glitch Cleaning Committee met for the second time at UCLA on 8 and 9 March 1971, after canvassing the network community, and Bressler, Crocker, Crowther, Grossman, Tomlinson and White published its modifications to the protocol in Document #1 on 23 March 1971. Almost the whole meeting went on the notion of bytes: a connection stopped being a stream of bits and became a stream of bytes, with the byte size declared in the STR command and repeated in every message. NCP implementers were asked to take the changes up as soon as possible and to tell Steve Crocker when their NCPs would be ready.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc107.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc107.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: RFC 102; updated_by: RFC 111, RFC 124, RFC 132, RFC 154, RFC 179; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

RFC 107 **entirely supersedes RFC 102**, the output of the committee's first meeting, and is an official modification of Document #1. This repository has a lab for RFC 102 at `cmd/glitch102`; read that one as the superseded draft of what this lab checks. RFC 107 section III also **removes the notion of message data types**: no data type is defined at the second level at all, third-level protocols may define one, and it cannot be synchronised on message boundaries. The message data types that `cmd/datatype93` is about are therefore gone from the format checked here.

## Applications and exercise

Validating a binary wire format against its written specification; checking that a fixed header's field offsets still add up after a field is widened; confirming that a flow-control accounting rule counts the payload and not the framing. Selected: validate and lay out host-host messages against the complete field layout RFC 107 section II gives, reporting each field's bit offset, the flow-control length, word-boundary padding, and every rule a message breaks.

A connection declares its STR byte size `S` (constant for the connection's life, `1 <= S <= 255`) and a host word size. Each message supplies its own `S`, its byte count `C`, how many text bytes were actually handed over, and the values of `M1`, `M2` and `M3`. The lab lays out the 32 bit leader, `M1` (8 bits, zero), `S` (8 bits), `C` (16 bits), `M2` (8 bits), the text of `C` bytes each `S` bits wide, and `M3` (zero or more zero bits, optionally filling the message out to a word boundary). It reports every field's bit offset and the total message length, whether `S` is in range and matches the STR, whether `M1`/`M2`/`M3` are zero, how many `M3` bits would reach the next word boundary, the flow-control length `C x S`, and whether the supplied text byte count agrees with `C`. Across the connection it totals the flow-control bits and counts the conforming messages.

Two RFC 107 rules the lab is careful about. A **zero value in `C` is legal**: it serves no purpose and has no meaning, but it is explicitly permitted and still uses up resource allocation, so it is accepted rather than rejected. And the **flow-control length is `C x S` only** (section V) — the leader and the other fixed-format fields are not counted against the bit allocation.

The RFC says the text field starts 72 bits after the start of the message. The lab does not hardcode that: `layout()` walks the fixed field widths, accumulates their offsets, and the text offset is whatever the walk arrives at. The result is then asserted against the RFC's stated 72, in the report (`computed_text_offset_matches_rfc`) and in a test, so the layout checks itself.

## Boundaries and tradeoffs

There is no NCP here, no connection is ever opened, and nothing is sent or received. The STR byte size is an input declaration describing a connection that would have been created, not a command this program issues; the "supplied text byte count" likewise stands in for text this program never sees, since the lab checks a layout rather than carrying data. Only sections I, II, III and the section V text-length rule are modelled: the RST/RRP commands, the allocation counters and the GVB fractions, the control link move to link 0 and its 120 byte limit, the link assignments and the fixed-length ECO/ERP/ERR formats are all out of scope. The receiving-side byte size `R` from the closing discussion is not modelled either; RFC 107 says only `S` matters to the network protocol.

Mine, not the RFC's: the word size is an input because RFC 107 names no word size, only that `M3` "may be used to fill out a message to a word boundary"; its 1..256 bit bound, the 20-message and 100-byte-name limits, and treating a missing `M3` as conforming (the RFC makes the padding optional) are this lab's conventions. Byte size and `M3` width are read as 16 bit quantities before the RFC's own range checks run, so an out-of-range `S` can be reported as a violation instead of crashing the parse; that keeps the `C x S` product below 2^32, and all bit arithmetic is `int64`, which cannot overflow it. A message that breaks the format is recorded in its `violations` list rather than returned as an error, so the committed sample shows a rejection and the generator still exits zero.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/format107 < cmd/format107/scenario.json
go run ./cmd/format107 -html < cmd/format107/scenario.json > docs/rfc107/index.html
go test -race ./cmd/format107
go vet ./cmd/format107
```

Actual executed Go output:

```json
{
  "str_byte_size": 8,
  "word_bits": 36,
  "computed_text_bit_offset": 72,
  "computed_text_offset_matches_rfc": true,
  "messages": [
    {
      "name": "Eight bit bytes, filled out to a 36 bit word boundary",
      "byte_size": 8,
      "byte_count": 8,
      "fields": [
        {
          "name": "leader",
          "bit_offset": 0,
          "bit_width": 32
        },
        {
          "name": "M1",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "S (byte size)",
          "bit_offset": 40,
          "bit_width": 8
        },
        {
          "name": "C (byte count)",
          "bit_offset": 48,
          "bit_width": 16
        },
        {
          "name": "M2",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "text",
          "bit_offset": 72,
          "bit_width": 64
        },
        {
          "name": "M3",
          "bit_offset": 136,
          "bit_width": 8
        }
      ],
      "text_bit_offset": 72,
      "text_offset_is_72": true,
      "text_bits": 64,
      "flow_control_bits": 64,
      "total_message_bits": 144,
      "text_bytes_supplied": 8,
      "m3_bits": 8,
      "m3_bits_to_word_boundary": 8,
      "word_aligned": true,
      "byte_size_in_range": true,
      "byte_size_matches_str": true,
      "conforming": true
    },
    {
      "name": "C of zero: legal, meaningless, still uses allocation",
      "byte_size": 8,
      "byte_count": 0,
      "fields": [
        {
          "name": "leader",
          "bit_offset": 0,
          "bit_width": 32
        },
        {
          "name": "M1",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "S (byte size)",
          "bit_offset": 40,
          "bit_width": 8
        },
        {
          "name": "C (byte count)",
          "bit_offset": 48,
          "bit_width": 16
        },
        {
          "name": "M2",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "text",
          "bit_offset": 72,
          "bit_width": 0
        },
        {
          "name": "M3",
          "bit_offset": 72,
          "bit_width": 0
        }
      ],
      "text_bit_offset": 72,
      "text_offset_is_72": true,
      "text_bits": 0,
      "flow_control_bits": 0,
      "total_message_bits": 72,
      "text_bytes_supplied": 0,
      "m3_bits": 0,
      "m3_bits_to_word_boundary": 0,
      "word_aligned": true,
      "byte_size_in_range": true,
      "byte_size_matches_str": true,
      "conforming": true
    },
    {
      "name": "Rejected: byte size changed part way through the connection",
      "byte_size": 32,
      "byte_count": 4,
      "fields": [
        {
          "name": "leader",
          "bit_offset": 0,
          "bit_width": 32
        },
        {
          "name": "M1",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "S (byte size)",
          "bit_offset": 40,
          "bit_width": 8
        },
        {
          "name": "C (byte count)",
          "bit_offset": 48,
          "bit_width": 16
        },
        {
          "name": "M2",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "text",
          "bit_offset": 72,
          "bit_width": 128
        },
        {
          "name": "M3",
          "bit_offset": 200,
          "bit_width": 0
        }
      ],
      "text_bit_offset": 72,
      "text_offset_is_72": true,
      "text_bits": 128,
      "flow_control_bits": 128,
      "total_message_bits": 200,
      "text_bytes_supplied": 4,
      "m3_bits": 0,
      "m3_bits_to_word_boundary": 16,
      "word_aligned": false,
      "byte_size_in_range": true,
      "byte_size_matches_str": false,
      "violations": [
        "byte size 32 does not match the 8 declared in the STR, and S is constant for the life of the connection"
      ],
      "conforming": false
    },
    {
      "name": "Rejected: M1 left non-zero, and no M3 bits to reach the word boundary",
      "byte_size": 8,
      "byte_count": 3,
      "fields": [
        {
          "name": "leader",
          "bit_offset": 0,
          "bit_width": 32
        },
        {
          "name": "M1",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "S (byte size)",
          "bit_offset": 40,
          "bit_width": 8
        },
        {
          "name": "C (byte count)",
          "bit_offset": 48,
          "bit_width": 16
        },
        {
          "name": "M2",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "text",
          "bit_offset": 72,
          "bit_width": 24
        },
        {
          "name": "M3",
          "bit_offset": 96,
          "bit_width": 0
        }
      ],
      "text_bit_offset": 72,
      "text_offset_is_72": true,
      "text_bits": 24,
      "flow_control_bits": 24,
      "total_message_bits": 96,
      "text_bytes_supplied": 3,
      "m3_bits": 0,
      "m3_bits_to_word_boundary": 12,
      "word_aligned": false,
      "byte_size_in_range": true,
      "byte_size_matches_str": true,
      "violations": [
        "M1 is 1; it must contain zero"
      ],
      "conforming": false
    },
    {
      "name": "Rejected: fewer text bytes supplied than C claims",
      "byte_size": 8,
      "byte_count": 10,
      "fields": [
        {
          "name": "leader",
          "bit_offset": 0,
          "bit_width": 32
        },
        {
          "name": "M1",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "S (byte size)",
          "bit_offset": 40,
          "bit_width": 8
        },
        {
          "name": "C (byte count)",
          "bit_offset": 48,
          "bit_width": 16
        },
        {
          "name": "M2",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "text",
          "bit_offset": 72,
          "bit_width": 80
        },
        {
          "name": "M3",
          "bit_offset": 152,
          "bit_width": 0
        }
      ],
      "text_bit_offset": 72,
      "text_offset_is_72": true,
      "text_bits": 80,
      "flow_control_bits": 80,
      "total_message_bits": 152,
      "text_bytes_supplied": 6,
      "m3_bits": 0,
      "m3_bits_to_word_boundary": 28,
      "word_aligned": false,
      "byte_size_in_range": true,
      "byte_size_matches_str": true,
      "violations": [
        "6 text bytes were supplied but C says 10"
      ],
      "conforming": false
    }
  ],
  "total_flow_control_bits": 296,
  "conforming_messages": 2
}
```

Tests are in model_test.go. They cover the text offset computing to exactly 72 from the field widths, `S` of 1 and 255 accepted and 0 and 256 flagged, an `S` that disagrees with the STR, `C` of 0 accepted with zero flow-control bits, `C` of 65535 accepted and 65536 rejected, a hand-computed `1000 x 36 = 36000` flow-control figure, `M3` padding to a 36 bit and an 8 bit word including the already-aligned case needing zero bits rather than a whole word, non-zero `M1`, `M2` and `M3`, a supplied text byte count that disagrees with `C`, every plan-level rejection, and HTML escaping.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc107/) is static saved Go output, not a live backend; custom input runs through the CLI.
