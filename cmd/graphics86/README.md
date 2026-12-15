# RFC 86: Proposal for a Network Standard Format for a Data Stream to Control Graphics Display

Crocker proposed in January 1971 a standard data stream for driving a refresh graphics display across the network, for devices in the class of the DEC 338, DEC 340, IBM 2250 and IMLAC PDS-1. The note is explicitly illustrative, offered as a basis for discussion rather than a finished specification.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc86.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc86.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC125; obsoletes: none; obsoleted_by: none. An [errata page](https://www.rfc-editor.org/errata/rfc86) is listed; it does not alter the stream format this lab decodes. These are historical documents, not production protocol recommendations, and RFC 86 calls itself illustrative.

## Applications and exercise

Binary wire-format decoding for embedded displays; vector drawing command inspection in plotting pipelines; teaching prefix-coded command streams. Selected: Decode an NGDS octet stream into its commands and display items, reporting structure and rejecting malformed input.

RFC 86 defines the stream as prefix commands, an eight bit opcode followed by arguments. Only two commands exist: `Erase` (opcode 0, no arguments, makes every list null) and `Replace` (opcode 1, a 16 bit list name, an 8 bit subargument count, then that many subarguments, rebuilding the named list). The five subargument types match the five display item types, with `<a>`..`<e>` valued 0 to 4: move beam, draw vector, display current point, display `n` characters, and execute another list at an added origin. List name zero is the chief list, which the interpreter loops over; a type `e` item is therefore a subroutine call. Screen positions are unsigned 16 bit fractions measured from the left and bottom edges, so the decoder reports each coordinate as a fraction as well as a raw value.

## Boundaries and tradeoffs

Decodes structure only. It does not execute the display list, does not maintain the named lists across commands, does not accumulate origins through type `e` calls, and draws nothing. Because it does not execute, it does not detect a cycle between lists; RFC 86 specifies a recursive interpreter but no recursion limit, and inventing one here would misrepresent the note. Character runs are restricted to printable ASCII including space, which follows RFC 86 excluding all form control characters and requiring tab, return and line feed to be simulated by explicit beam positioning. The character size limits of .015 screen width and .025 screen height, and the resolution the note deliberately leaves unspecified, are not enforced. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/graphics86 < cmd/graphics86/stream.json
go test -race ./cmd/graphics86
go vet ./cmd/graphics86
go build ./cmd/graphics86
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Erase, then draw a labelled box in the chief list",
      "bytes": 35,
      "commands": [
        {
          "op": "erase",
          "list": 0,
          "items": [],
          "byte_offset": 0
        },
        {
          "op": "replace",
          "list": 0,
          "chief": true,
          "items": [
            {
              "kind": "move",
              "x": 8192,
              "y": 8192,
              "x_fraction": 0.125,
              "y_fraction": 0.125
            },
            {
              "kind": "vector",
              "x": 57344,
              "y": 8192,
              "x_fraction": 0.875,
              "y_fraction": 0.125
            },
            {
              "kind": "vector",
              "x": 57344,
              "y": 57344,
              "x_fraction": 0.875,
              "y_fraction": 0.875
            },
            {
              "kind": "vector",
              "x": 8192,
              "y": 57344,
              "x_fraction": 0.125,
              "y_fraction": 0.875
            },
            {
              "kind": "vector",
              "x": 8192,
              "y": 8192,
              "x_fraction": 0.125,
              "y_fraction": 0.125
            },
            {
              "kind": "characters",
              "count": 3,
              "text": "BOX"
            }
          ],
          "byte_offset": 1
        }
      ],
      "erases": 1,
      "replaces": 1,
      "items": 6,
      "calls": 0,
      "characters": 3,
      "truncated": false
    },
    {
      "name": "Chief list calls a subroutine list twice at two origins",
      "bytes": 33,
      "commands": [
        {
          "op": "replace",
          "list": 1,
          "items": [
            {
              "kind": "move"
            },
            {
              "kind": "vector",
              "x": 4096,
              "y": 4096,
              "x_fraction": 0.0625,
              "y_fraction": 0.0625
            },
            {
              "kind": "point"
            }
          ],
          "byte_offset": 0
        },
        {
          "op": "replace",
          "list": 0,
          "chief": true,
          "items": [
            {
              "kind": "execute",
              "x": 8192,
              "y": 8192,
              "x_fraction": 0.125,
              "y_fraction": 0.125,
              "list": 1
            },
            {
              "kind": "execute",
              "x": 32768,
              "y": 24576,
              "x_fraction": 0.5,
              "y_fraction": 0.375,
              "list": 1
            }
          ],
          "byte_offset": 15
        }
      ],
      "erases": 0,
      "replaces": 2,
      "items": 5,
      "calls": 2,
      "characters": 0,
      "truncated": false
    },
    {
      "name": "Rejected: a sixth subargument type that RFC 86 does not define",
      "bytes": 8,
      "commands": [],
      "erases": 0,
      "replaces": 0,
      "items": 1,
      "calls": 0,
      "characters": 0,
      "error": "subargument 2 of the replace at byte 0: subargument type 5 is not one of the five RFC 86 item types",
      "truncated": false
    },
    {
      "name": "Rejected: the character count runs past the end of the stream",
      "bytes": 8,
      "commands": [],
      "erases": 0,
      "replaces": 0,
      "items": 0,
      "calls": 0,
      "characters": 0,
      "error": "subargument 1 of the replace at byte 0: stream ends mid-field at byte 8; 1 more byte needed",
      "truncated": true
    }
  ]
}
```

Tests are in model_test.go and exercise every item type, each truncation point, an undefined opcode, an undefined subargument type and a control character in a text run. The batch ledger records executed checks and publication verification.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc86/) is static saved Go output, not a live backend.
