# RFC 91: A Proposed User-User Protocol

George H. Mealy of Harvard circulated this proposal on 27 December 1970, arguing that network communication should look to a user program like ordinary input/output, and that the logical *record* rather than the *message* should be the unit a program sees. Adapting a scheme from the SOS buffering system, he proposed that every segment of data on a link be preceded by control information stating its nature and extent: a four-bit operation, an optional count, and an optional data block. It applies strictly to the bits between the marking and the padding, leaving the IMP-IMP and HOST-HOST protocols untouched.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc91.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc91.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 92 was never issued, so this lab's batch spans RFC 88 to RFC 98 to cover ten issued numbers. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank message TLV framing validation; cloud ingest length-prefix and framing conformance checks; distributed-service wire-format linters that verify a declared total length against the recomputed one. Selected: Decode a named USER-USER flag stream, classify every flag as whyte or block, track the byte size set by SIZE, recompute the bit count EOM is meant to restate, and report each error RFC 91 states: a block flag with no preceding SIZE (ASCII excepted), a missing EOM where no ESC appeared, an EOM count that disagrees with the recomputed total, and use of the reserved operation 5.

## Boundaries and tradeoffs

The input is a structured list of flags, not a raw bit stream, so the four-bit operation field and the eight- or sixteen-bit count field are **modelled by their widths rather than packed and parsed out of actual bits**; the widths are what the bit total is computed from, and no bit shifting is performed. RFC 91 leaves the interpretation of the CONTROL, STATUS, LABEL, KEY and SYS payloads to local agreement between the two user processes, and so does this lab: only their lengths are read. There is no Network Control Program, no marking bits and no padding, since the protocol governs only the bits between them. A block flag with no SIZE in force has an undeterminable block length, so it contributes no data bits to the recomputed total; that understatement is the symptom of the error, not a separate claim. IGNORE's count is read as a number of bits to skip, which join the message total without counting as data carried. A zero-bit byte size is accepted because the RFC explicitly allows it. Operation names are matched exactly and in upper case. Educational model, not historical compliance. Fixed sample CLI inputs can be changed in `streams.json` to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/flags91 < cmd/flags91/streams.json
go test -race ./cmd/flags91
go vet ./cmd/flags91
go build ./cmd/flags91
```

Actual executed Go output:

```json
{
  "streams": [
    {
      "name": "Clean record message from another PDP-10",
      "flags": [
        {
          "index": 0,
          "operation": "SIZE",
          "operation_code": 7,
          "class": "whyte",
          "count": 36,
          "flag_bits": 12,
          "data_bits": 0,
          "bits_through_flag": 12
        },
        {
          "index": 1,
          "operation": "BLOCK",
          "operation_code": 15,
          "class": "block",
          "count": 4,
          "byte_size_in_effect": 36,
          "flag_bits": 12,
          "data_bits": 144,
          "bits_through_flag": 168
        },
        {
          "index": 2,
          "operation": "RS",
          "operation_code": 1,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 172
        },
        {
          "index": 3,
          "operation": "EOM",
          "operation_code": 6,
          "class": "whyte",
          "count": 192,
          "flag_bits": 20,
          "data_bits": 0,
          "bits_through_flag": 192
        }
      ],
      "whyte_flags": 3,
      "block_flags": 1,
      "data_bits": 144,
      "ignored_bits": 0,
      "total_bits": 192,
      "eom_stated_bits": 192,
      "records_ended": 1,
      "groups_ended": 0,
      "files_ended": 0,
      "escaped": false,
      "findings": []
    },
    {
      "name": "ASCII handshake before any SIZE flag",
      "flags": [
        {
          "index": 0,
          "operation": "ASCII",
          "operation_code": 14,
          "class": "block",
          "count": 5,
          "byte_size_in_effect": 8,
          "flag_bits": 12,
          "data_bits": 40,
          "bits_through_flag": 52
        },
        {
          "index": 1,
          "operation": "RS",
          "operation_code": 1,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 56
        },
        {
          "index": 2,
          "operation": "EOM",
          "operation_code": 6,
          "class": "whyte",
          "count": 76,
          "flag_bits": 20,
          "data_bits": 0,
          "bits_through_flag": 76
        }
      ],
      "whyte_flags": 2,
      "block_flags": 1,
      "data_bits": 40,
      "ignored_bits": 0,
      "total_bits": 76,
      "eom_stated_bits": 76,
      "records_ended": 1,
      "groups_ended": 0,
      "files_ended": 0,
      "escaped": false,
      "findings": []
    },
    {
      "name": "Control block with no SIZE flag",
      "flags": [
        {
          "index": 0,
          "operation": "CONTROL",
          "operation_code": 10,
          "class": "block",
          "count": 3,
          "flag_bits": 12,
          "data_bits": 0,
          "bits_through_flag": 12
        },
        {
          "index": 1,
          "operation": "EOM",
          "operation_code": 6,
          "class": "whyte",
          "count": 32,
          "flag_bits": 20,
          "data_bits": 0,
          "bits_through_flag": 32
        }
      ],
      "whyte_flags": 1,
      "block_flags": 1,
      "data_bits": 0,
      "ignored_bits": 0,
      "total_bits": 32,
      "eom_stated_bits": 32,
      "records_ended": 0,
      "groups_ended": 0,
      "files_ended": 0,
      "escaped": false,
      "findings": [
        {
          "flag_index": 0,
          "operation": "CONTROL",
          "kind": "missing_size",
          "detail": "CONTROL is a block flag and no SIZE flag precedes it in this message; RFC 91 calls that a definite error, and the block length cannot be determined"
        }
      ]
    },
    {
      "name": "File of two records with a restated bit count that disagrees",
      "flags": [
        {
          "index": 0,
          "operation": "SIZE",
          "operation_code": 7,
          "class": "whyte",
          "count": 8,
          "flag_bits": 12,
          "data_bits": 0,
          "bits_through_flag": 12
        },
        {
          "index": 1,
          "operation": "BLOCK",
          "operation_code": 15,
          "class": "block",
          "count": 2,
          "byte_size_in_effect": 8,
          "flag_bits": 12,
          "data_bits": 16,
          "bits_through_flag": 40
        },
        {
          "index": 2,
          "operation": "RS",
          "operation_code": 1,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 44
        },
        {
          "index": 3,
          "operation": "BLOCK",
          "operation_code": 15,
          "class": "block",
          "count": 2,
          "byte_size_in_effect": 8,
          "flag_bits": 12,
          "data_bits": 16,
          "bits_through_flag": 72
        },
        {
          "index": 4,
          "operation": "RS",
          "operation_code": 1,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 76
        },
        {
          "index": 5,
          "operation": "GS",
          "operation_code": 2,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 80
        },
        {
          "index": 6,
          "operation": "FS",
          "operation_code": 3,
          "class": "whyte",
          "flag_bits": 4,
          "data_bits": 0,
          "bits_through_flag": 84
        },
        {
          "index": 7,
          "operation": "EOM",
          "operation_code": 6,
          "class": "whyte",
          "count": 200,
          "flag_bits": 20,
          "data_bits": 0,
          "bits_through_flag": 104
        }
      ],
      "whyte_flags": 6,
      "block_flags": 2,
      "data_bits": 32,
      "ignored_bits": 0,
      "total_bits": 104,
      "eom_stated_bits": 200,
      "records_ended": 2,
      "groups_ended": 1,
      "files_ended": 1,
      "escaped": false,
      "findings": [
        {
          "flag_index": 7,
          "operation": "EOM",
          "kind": "eom_bit_count_mismatch",
          "detail": "EOM states 200 bits but the message recomputes to 104 bits through the last bit of the EOM count field"
        }
      ]
    }
  ]
}
```

Four sample streams: one clean record message, one ASCII block before any SIZE flag (accepted, because ASCII is the stated exception and carries an implicit eight-bit byte size), one CONTROL block with no SIZE flag at all (the definite error), and one file of two records whose EOM restates 200 bits where the message recomputes to 104.

`plan` returns an error rather than a finding for input that is not a USER-USER stream at all: no streams or more than 20, a blank stream name, an unknown operation name, a count on a flag that takes none or a missing count on one that requires one, a count that does not fit its field width (8 bits, or 16 for EOM), a byte size outside 0..255 bits, and more than 500 flags in one stream. A missing SIZE, a missing or mismatched EOM, and the reserved operation 5 are findings, not errors: they are what the validator exists to report.

Tests are in model_test.go and exercise valid and invalid decisions. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc91/) is static saved Go output, not a live backend.
