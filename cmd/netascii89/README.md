# RFC 89: Some historic moments in networking

On 19 January 1971 Bob Metcalfe reported three firsts from the MIT MAC Dynamic Modeling group: an MITDG terminal became a Multics terminal over the ARPANET, a second connection reached Harvard's PDP-10, and a third shipped a program and 3D data from Harvard to MIT, ran it on the Evans & Sutherland Line Drawing System, and sent 2D scope data back for display. All of it ran on an "interim interim NCP" written close to the IMP-HOST hardware.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc89.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc89.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. An [errata page](https://www.rfc-editor.org/errata/rfc89) is listed; it does not alter the network-ASCII convention this lab implements. These are historical documents, not production protocol recommendations.

## Applications and exercise

Terminal-emulation and pseudo-terminal work; legacy codec and 8-bit field unpacking in migration tooling; teaching line discipline and input canonicalisation. Selected: a network-ASCII codec and line canonicaliser that marks and unmarks octets, checks the agreed LINE FEED terminator, and performs local RUBOUT editing during line assembly.

The task force (Bingham, Brodie, Knight, Metcalfe, Meyer, Padlipsky and Skinner) agreed three conventions for a "polite conversation" between a Multics terminal and an MITDG terminal, and this lab models them:

- **Network ASCII.** 7-bit ASCII characters travel right-adjusted in 8-bit fields with the most significant bit set, so `A` (0x41) goes on the wire as 0xC1. Encoding marks the octets; decoding reports any octet whose most significant bit is clear and then recovers the 7 bits.
- **Terminator.** Because Multics was predisposed toward line-oriented half-duplex terminals, every transmission ends with the Multics EOL character, ASCII LINE FEED. The tool reports whether it does and flags it when it does not.
- **RUBOUT.** The first driver had none: the Multics network input stream bypassed the typewriter device interface module (TTYDIM), so line canonicalization was not performed. MIT fixed it by having the driver do local RUBOUT editing during line assembly. Each RUBOUT deletes the most recently assembled character; a RUBOUT with nothing to delete is reported rather than silently ignored.

Control codes are printed in caret notation, so LINE FEED reads as `^J` and RUBOUT as `^?`.

## Boundaries and tradeoffs

Marking and padding are named by RFC 89 — bending a message so its last data bit falls on a 36-bit word boundary — but are not implemented here; only the 8-bit field marking is. This was one site pair's 1971 local agreement, not a network standard. There is no NCP, no IMP-HOST protocol, no RFNM flow control and no QUIT or EOF handling. An unmarked octet, a missing terminator and an over-deleting RUBOUT are findings, not errors, so a broken convention can be seen rather than stopped at. Educational model, not historical compliance.

Input is one JSON object: 1..20 uniquely named streams, each `encode` (with `text`) or `decode` (with hex `octets`, spaces ignored), at most 4096 characters per stream and 64 KiB in total; `rubout` is a 7-bit character code defaulting to 127, and `local_rubout_editing` switches canonicalisation on. The field the chosen operation does not use is ignored. Rejected: no streams or more than 20, a blank, padded, oversized or duplicate name, an unknown operation, text above 0x7f when encoding, malformed hex, a rubout code outside 0..127, and oversized streams.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/netascii89 < cmd/netascii89/streams.json
go run ./cmd/netascii89 -html < cmd/netascii89/streams.json > docs/rfc89/index.html
go test -race ./cmd/netascii89
go vet ./cmd/netascii89
```

Actual executed Go output:

```json
{
  "rubout_character": "^? (0x7F)",
  "local_rubout_editing": true,
  "results": [
    {
      "name": "Encode a Multics command line",
      "operation": "encode",
      "octets": "EC F3 A0 AD E1 8A",
      "characters": 6,
      "msb_violations": [],
      "ends_with_line_feed": true,
      "terminator_verdict": "ends with the agreed Multics EOL, ASCII LINE FEED",
      "assembled_line_before": "ls -a^J",
      "canonicalised_line": "ls -a^J",
      "characters_deleted": 0,
      "rubout_with_nothing_to_delete": []
    },
    {
      "name": "Decode a correctly marked reply",
      "operation": "decode",
      "octets": "C8 C9 8A",
      "characters": 3,
      "msb_violations": [],
      "ends_with_line_feed": true,
      "terminator_verdict": "ends with the agreed Multics EOL, ASCII LINE FEED",
      "assembled_line_before": "HI^J",
      "canonicalised_line": "HI^J",
      "characters_deleted": 0,
      "rubout_with_nothing_to_delete": []
    },
    {
      "name": "Decode a stream that lost its marking and its terminator",
      "operation": "decode",
      "octets": "C8 49",
      "characters": 2,
      "msb_violations": [
        {
          "index": 1,
          "octet": "0x49"
        }
      ],
      "ends_with_line_feed": false,
      "terminator_verdict": "does not end with LINE FEED, so Multics sees no end of line",
      "assembled_line_before": "HI",
      "canonicalised_line": "HI",
      "characters_deleted": 0,
      "rubout_with_nothing_to_delete": []
    },
    {
      "name": "Local RUBOUT editing during line assembly",
      "operation": "encode",
      "octets": "EC EF E7 E9 EE A0 F3 ED E9 F4 E8 FF FF FF FF FF ED E5 F4 E3 E1 EC E6 E5 8A",
      "characters": 25,
      "msb_violations": [],
      "ends_with_line_feed": true,
      "terminator_verdict": "ends with the agreed Multics EOL, ASCII LINE FEED",
      "assembled_line_before": "login smith^?^?^?^?^?metcalfe^J",
      "canonicalised_line": "login metcalfe^J",
      "characters_deleted": 5,
      "rubout_with_nothing_to_delete": []
    }
  ]
}
```

Tests are in model_test.go: the 0x41/0xC1 field layout and its round trip, a full line round trip, an unmarked octet flagged by index, a missing terminator, single and consecutive RUBOUT deletions, a RUBOUT with nothing to delete, editing disabled leaving `^?` in the line, an alternative rubout code, and every rejection above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc89/) is static saved Go output, not a live backend.

Source, tests and instructions: https://github.com/Sreenivas-Sadhu-Prabhakara/rfc-0024-memo-register
