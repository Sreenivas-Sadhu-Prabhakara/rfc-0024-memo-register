# RFC 114: A File Transfer Protocol

A. K. Bhushan of MIT Project MAC published this on 16 April 1971, and **it is the origin of FTP**. Network use until then meant logging in to a remote host and knowing its local conventions; Bhushan's paper proposes the opposite, a cooperating process at each host speaking one protocol so a user's own system can reach any file system on the network. It was written for two dissimilar MIT machines, the GE645/Multics and the PDP-10/ITS, with an interim ASCII-only version already in debugging, and it describes itself as **a "first cut" at a protocol** that would let users at any host use the file system of every cooperating host. The retrieve, store, append, delete, rename, lookup and execute requests it defines are the direct forebears of the commands an FTP client still sends.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc114.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc114.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author A. K. Bhushan; updates: none; updated_by: RFC 133, RFC 141, RFC 171, RFC 172; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Writing an encoder and decoder for a fixed-width binary wire header and checking that its declared field widths still add up to the header length the specification states; validating TLV-style length fields against the bytes actually supplied, so a declared count can never run past the buffer; decoding an opcode byte against a published command table and reporting the ones the table itself gets wrong. Selected: an **FTP transaction descriptor encoder and decoder** for section III.1 — lay a transaction out field by field, report each field's bit offset, decode the transaction type byte against the section III.2A table, and check the data field against the syntax the RFC gives for that request.

A transaction has three fields: a descriptor, then variable length (including zero) data and filler. Its total length is `(72 + data + filler)` bits. The descriptor runs `<code 24 bits><filler count 8 bits><NUL 8 bits><data count 24 bits><NUL 8 bits>`. The **code field is three 8-bit bytes**: transaction type, data type, and extension of the data type. The **filler count** is a binary count of the filler bits (not information) at the end of a transaction, and because the field is 8 bits wide the filler shall not exceed 255 bits. The **data count** is a binary count of the information bits in the data field, filler excluded, limited to 2^24−1 because the field is 24 bits wide. The **two NUL bytes are fillers inside the descriptor itself**: they carry no value, must be zero, and exist so the count information falls at convenient word boundaries for machines of different word lengths — the RFC notes 72 bits is the least common multiple of 6, 8, 9, 18, 24 and 30, the byte sizes then common on ARPA network hosts.

The 72 is **computed, not hardcoded**. `layout()` walks the declared field widths (`24 + 8 + 8 + 24 + 8`), accumulates each field's bit offset, and the descriptor width is whatever the walk arrives at. That sum is then asserted against the RFC's stated 72 — in the report (`computed_descriptor_bits_matches_rfc`), in `plan()`, and in a test that also pins every field's offset at 0, 24, 32, 40 and 64.

RFC 114 defines network ASCII as **7-bit ASCII in an 8-bit field with the leftmost bit zero**. That matches the convention in `cmd/interrupt103` (RFC 103) and is the *opposite* of the local MIT–Multics agreement in `cmd/netascii89` (RFC 89), which set the high bit instead. Neither lab is modified by this one.

### The part_of_file inconsistency

The transaction type table in section III.2A has a **real defect, and this lab does not paper over it**. The `part_of_file` row prints the glyph `'` but the codes octal `054` and hex `2C` — and octal 054 / hex 2C is the **comma** `,`. The apostrophe is octal 047, hex 27. The glyph column and the numeric columns cannot both be right; the document is self-inconsistent here.

**This lab implements the numeric codes**: `part_of_file` is byte `0x2C`, the comma. Two of the three printed columns agree on that value, and the numeric codes are what an encoder actually puts on the wire. An implementer who chose the apostrophe instead would be equally defensible and would not interoperate with this one. The choice is stated in the report as a finding on every `part_of_file` transaction, on the hosted page, and here — it is never silently resolved. Separately, the `complete_file` row prints octal `052` and **leaves the hexadecimal column blank** (octal 052 is hex 2A); the lab fills that in and records the gap as a note.

## Boundaries and tradeoffs

There is no NCP here, no connection is ever opened, and **no file is transferred**. The data field is a declared bit count and an optional text rendering used for shape checks, not bytes this program reads or writes; the lab encodes and decodes descriptors on paper. Out of scope: the access control discussion and the password extension, the file attribute and heading material, the error return status codes of section III.2B.4, error recovery and aborts, the transaction sequences of section III.3, the data type table of section III.4, the initial connection protocol, CLS and socket assignment of section III.5, and the TSid extension of section IV. Data field shapes are checked only where the RFC gives one — `Close`, the responses, the transfers and the terminates have no stated syntax, so nothing is invented for them.

Mine, not the RFC's: the limits of 20 transactions and a 100-byte name; treating a data field shape mismatch and the `part_of_file` inconsistency as *findings* rather than errors, so the committed sample can display them while the generator exits zero; requiring the supplied data bit count to equal the declared data count, which the RFC implies but never spells out as a rule; flagging a request whose data field is empty when the RFC gives it a `<path name>`; and extending the shape check to `addname` and `deletename` (`<path name> GS <filenames>`), which the RFC does specify. The glyph rendering of the data type and extension bytes is a presentation convenience.

Every declared count is range-checked before any arithmetic runs, so the widest total the lab can compute is `72 + (2^24 − 1) + 255 = 16777542` bits. **All bit arithmetic is `int64`**, which that cannot overflow; a test pins the figure and runs twenty of the widest transactions through the total.

And the choice above bears repeating: on `part_of_file` this lab follows the octal and hex, not the printed glyph.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/ftp114 < cmd/ftp114/scenario.json
go run ./cmd/ftp114 -html < cmd/ftp114/scenario.json > docs/rfc114/index.html
go test -race ./cmd/ftp114
go vet ./cmd/ftp114
```

Actual executed Go output:

```json
{
  "computed_descriptor_bits": 72,
  "computed_descriptor_bits_matches_rfc": true,
  "descriptor_fields": [
    {
      "name": "code (transaction type, data type, extension)",
      "bit_offset": 0,
      "bit_width": 24
    },
    {
      "name": "filler count",
      "bit_offset": 24,
      "bit_width": 8
    },
    {
      "name": "NUL",
      "bit_offset": 32,
      "bit_width": 8
    },
    {
      "name": "data count",
      "bit_offset": 40,
      "bit_width": 24
    },
    {
      "name": "NUL",
      "bit_offset": 64,
      "bit_width": 8
    }
  ],
  "transaction_type_table": [
    {
      "byte": 73,
      "name": "Identify",
      "category": "request",
      "glyph": "I",
      "octal": "111",
      "hex": "49",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 82,
      "name": "Retrieve",
      "category": "request",
      "glyph": "R",
      "octal": "122",
      "hex": "52",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 83,
      "name": "Store",
      "category": "request",
      "glyph": "S",
      "octal": "123",
      "hex": "53",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 65,
      "name": "Append",
      "category": "request",
      "glyph": "A",
      "octal": "101",
      "hex": "41",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 68,
      "name": "Delete",
      "category": "request",
      "glyph": "D",
      "octal": "104",
      "hex": "44",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 78,
      "name": "Rename",
      "category": "request",
      "glyph": "N",
      "octal": "116",
      "hex": "4E",
      "data_field_shape": "\u003cpath name\u003e GS \u003cname\u003e"
    },
    {
      "byte": 80,
      "name": "addname",
      "category": "request",
      "glyph": "P",
      "octal": "120",
      "hex": "50",
      "data_field_shape": "\u003cpath name\u003e GS \u003cfilenames\u003e"
    },
    {
      "byte": 77,
      "name": "deletename",
      "category": "request",
      "glyph": "M",
      "octal": "115",
      "hex": "4D",
      "data_field_shape": "\u003cpath name\u003e GS \u003cfilenames\u003e"
    },
    {
      "byte": 76,
      "name": "Lookup",
      "category": "request",
      "glyph": "L",
      "octal": "114",
      "hex": "4C",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 79,
      "name": "Open",
      "category": "request",
      "glyph": "O",
      "octal": "117",
      "hex": "4F",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 67,
      "name": "Close",
      "category": "request",
      "glyph": "C",
      "octal": "103",
      "hex": "43"
    },
    {
      "byte": 69,
      "name": "Execute",
      "category": "request",
      "glyph": "E",
      "octal": "105",
      "hex": "45",
      "data_field_shape": "\u003cpath name\u003e"
    },
    {
      "byte": 60,
      "name": "ready-to-receive",
      "category": "response",
      "glyph": "\u003c",
      "octal": "074",
      "hex": "3C"
    },
    {
      "byte": 62,
      "name": "ready-to-send",
      "category": "response",
      "glyph": "\u003e",
      "octal": "076",
      "hex": "3E"
    },
    {
      "byte": 42,
      "name": "complete_file",
      "category": "transfer",
      "glyph": "*",
      "octal": "052",
      "hex": "2A",
      "note": "the RFC prints octal 052 and leaves the hexadecimal column blank; octal 052 is hex 2A"
    },
    {
      "byte": 35,
      "name": "heading",
      "category": "transfer",
      "glyph": "#",
      "octal": "043",
      "hex": "23"
    },
    {
      "byte": 44,
      "name": "part_of_file",
      "category": "transfer",
      "glyph": ",",
      "octal": "054",
      "hex": "2C",
      "note": "the RFC prints the glyph ' but the codes octal 054 and hex 2C, which are the comma; the apostrophe is octal 047 (hex 27). The document is self-inconsistent here. This lab implements the numeric codes, so part_of_file is the comma, byte 0x2C"
    },
    {
      "byte": 46,
      "name": "last_part",
      "category": "transfer",
      "glyph": ".",
      "octal": "056",
      "hex": "2E"
    },
    {
      "byte": 43,
      "name": "successful",
      "category": "terminate",
      "glyph": "+",
      "octal": "053",
      "hex": "2B"
    },
    {
      "byte": 45,
      "name": "unsuccessful",
      "category": "terminate",
      "glyph": "-",
      "octal": "055",
      "hex": "2D"
    }
  ],
  "transactions": [
    {
      "name": "Retrieve request (R, octal 122) for a US-separated path name",
      "transaction_type_byte": 82,
      "transaction_type": {
        "byte": 82,
        "name": "Retrieve",
        "category": "request",
        "glyph": "R",
        "octal": "122",
        "hex": "52",
        "data_field_shape": "\u003cpath name\u003e"
      },
      "data_type_byte": 65,
      "data_type": "'A'",
      "extension_byte": 0,
      "extension": "NUL",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 96
        },
        {
          "name": "filler",
          "bit_offset": 168,
          "bit_width": 0
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 96,
      "filler_bits": 0,
      "total_transaction_bits": 168,
      "expected_data_field_shape": "\u003cpath name\u003e",
      "clean": true
    },
    {
      "name": "Store request (S, octal 123) with data and 8 bits of filler",
      "transaction_type_byte": 83,
      "transaction_type": {
        "byte": 83,
        "name": "Store",
        "category": "request",
        "glyph": "S",
        "octal": "123",
        "hex": "53",
        "data_field_shape": "\u003cpath name\u003e"
      },
      "data_type_byte": 65,
      "data_type": "'A'",
      "extension_byte": 0,
      "extension": "NUL",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 96
        },
        {
          "name": "filler",
          "bit_offset": 168,
          "bit_width": 8
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 96,
      "filler_bits": 8,
      "total_transaction_bits": 176,
      "expected_data_field_shape": "\u003cpath name\u003e",
      "clean": true
    },
    {
      "name": "Heading transfer (#, octal 043) carrying ASCII formatted attributes",
      "transaction_type_byte": 35,
      "transaction_type": {
        "byte": 35,
        "name": "heading",
        "category": "transfer",
        "glyph": "#",
        "octal": "043",
        "hex": "23"
      },
      "data_type_byte": 65,
      "data_type": "'A'",
      "extension_byte": 70,
      "extension": "'F'",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 144
        },
        {
          "name": "filler",
          "bit_offset": 216,
          "bit_width": 0
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 144,
      "filler_bits": 0,
      "total_transaction_bits": 216,
      "clean": true
    },
    {
      "name": "Successful terminate (+, octal 053) with an empty data field",
      "transaction_type_byte": 43,
      "transaction_type": {
        "byte": 43,
        "name": "successful",
        "category": "terminate",
        "glyph": "+",
        "octal": "053",
        "hex": "2B"
      },
      "data_type_byte": 0,
      "data_type": "NUL",
      "extension_byte": 0,
      "extension": "NUL",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 0
        },
        {
          "name": "filler",
          "bit_offset": 72,
          "bit_width": 0
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 0,
      "filler_bits": 0,
      "total_transaction_bits": 72,
      "clean": true
    },
    {
      "name": "part_of_file transfer: the row whose glyph and numeric codes disagree",
      "transaction_type_byte": 44,
      "transaction_type": {
        "byte": 44,
        "name": "part_of_file",
        "category": "transfer",
        "glyph": ",",
        "octal": "054",
        "hex": "2C",
        "note": "the RFC prints the glyph ' but the codes octal 054 and hex 2C, which are the comma; the apostrophe is octal 047 (hex 27). The document is self-inconsistent here. This lab implements the numeric codes, so part_of_file is the comma, byte 0x2C"
      },
      "data_type_byte": 66,
      "data_type": "'B'",
      "extension_byte": 0,
      "extension": "NUL",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 1000
        },
        {
          "name": "filler",
          "bit_offset": 1072,
          "bit_width": 24
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 1000,
      "filler_bits": 24,
      "total_transaction_bits": 1096,
      "findings": [
        "source inconsistency in the part_of_file row: the RFC prints the glyph ' but the codes octal 054 and hex 2C, which are the comma; the apostrophe is octal 047 (hex 27). The document is self-inconsistent here. This lab implements the numeric codes, so part_of_file is the comma, byte 0x2C"
      ],
      "clean": false
    },
    {
      "name": "Rename request (N, octal 116) missing its GS separator",
      "transaction_type_byte": 78,
      "transaction_type": {
        "byte": 78,
        "name": "Rename",
        "category": "request",
        "glyph": "N",
        "octal": "116",
        "hex": "4E",
        "data_field_shape": "\u003cpath name\u003e GS \u003cname\u003e"
      },
      "data_type_byte": 65,
      "data_type": "'A'",
      "extension_byte": 0,
      "extension": "NUL",
      "fields": [
        {
          "name": "code (transaction type, data type, extension)",
          "bit_offset": 0,
          "bit_width": 24
        },
        {
          "name": "filler count",
          "bit_offset": 24,
          "bit_width": 8
        },
        {
          "name": "NUL",
          "bit_offset": 32,
          "bit_width": 8
        },
        {
          "name": "data count",
          "bit_offset": 40,
          "bit_width": 24
        },
        {
          "name": "NUL",
          "bit_offset": 64,
          "bit_width": 8
        },
        {
          "name": "data",
          "bit_offset": 72,
          "bit_width": 56
        },
        {
          "name": "filler",
          "bit_offset": 128,
          "bit_width": 0
        }
      ],
      "descriptor_bits": 72,
      "data_bits": 56,
      "filler_bits": 0,
      "total_transaction_bits": 128,
      "expected_data_field_shape": "\u003cpath name\u003e GS \u003cname\u003e",
      "findings": [
        "the data field has 1 GS-separated part(s), but this request carries \u003cpath name\u003e GS \u003cname\u003e"
      ],
      "clean": false
    }
  ],
  "total_data_bits": 1392,
  "total_filler_bits": 32,
  "total_bits": 1856,
  "transactions_with_findings": 2
}
```

The sample covers a Retrieve request with a US-separated path name, a Store request with 8 bits of filler, a heading transfer, a successful terminate with an empty data field (72 bits, descriptor only), a `part_of_file` transfer that raises the source inconsistency, and a Rename request missing its GS separator. Two transactions carry findings; neither is an error.

Tests are in `model_test.go`. They cover the descriptor summing to exactly 72 from the declared widths with every field offset asserted; a filler count of 255 accepted and 256 rejected; a data count of 2^24−1 accepted and 2^24 rejected; a zero data count accepted at 72 total bits; the hand-worked `72 + 1000 + 24 = 1096` total with the filler excluded from the information count; all twenty transaction type bytes decoding to their names with their printed octal and hex cross-checked against the byte; six undefined type bytes rejected, including octal 047, the apostrophe the `part_of_file` row prints; every data field shape, including a Rename lacking its GS separator, a Rename with an empty second part and one with two separators; non-zero values in either NUL position rejected; the int64 overflow bound; glyph rendering; every `plan()` rejection; and HTML escaping.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc114/) is static saved Go output, not a live backend; custom input runs through the CLI.
