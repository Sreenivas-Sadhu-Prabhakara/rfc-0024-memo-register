# RFC 103: Implementation of Interrupt Keys

In February 1971 this note reported that the current protocol specifications contained a serious logical error in the program interrupt function, and offered a patch simple enough to implement at once. On most time-sharing systems the interrupt key — the break key, the help request button — does two things: it suspends the user process, and it switches the keyboard input stream to a dormant supervisory process. The NCP implemented only the first half. INS and INR control messages suspend a remote process, but nothing told the remote host *when* the data stream should be switched, and because the control link runs concurrently with the user's keyboard link the receiving host cannot use relative arrival times as synchronising information. Mapping the interrupt onto an ordinary character, as some systems did, was no answer for the network: Multics already used every available ASCII code, and a full input buffer on a looping process could keep the interrupt code from ever getting through. The note's remedy was to reserve the high half of the eight bit field and put the switch point in the typing stream itself. The paper is signed R B Kalin of MIT Lincoln Laboratory and dated 24 Feb 1971; the archived pages carry Crocker in the running footer.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc103.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc103.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

In-band signalling in byte-stream protocols, where a marker in the data says where a mode change takes effect rather than a side channel saying only that one happened; terminal and escape-sequence parsing, where an introducer splits one stream into text and commands; reserved-codepoint discipline in wire formats, where a range is set aside for control a format does not yet need. Selected: an interrupt sync stream splitter — walk a stream of octets and report what a receiving host would buffer for the suspended user process, what it would hand to the newly activated supervisory routine, and what it would throw away.

RFC 103's solution section gives four numbered rules for ASCII data streams, and this lab implements the split they define:

1. **Character messages use eight bit fields** for each character code.
2. **For all defined ASCII character codes the leftmost bit of the field is zero**, so a defined character is octal 000 to 177.
3. **An interrupt sync character, arbitrarily given the code octal 200, is placed in the data stream at the correct point in the typing sequence.** This is the whole point: the switch travels with the typing, so no clock or arrival time is needed to place it.
4. **All codes from octal 201 to octal 377 are officially to be ignored by a receiving host**, reserved for additional control information should it become necessary. The note adds that this reservation cannot be objected to for the sync character itself, because it is filtered out by the system and never appears in a user's input buffer — PDP-10 systems packing characters into seven bit fields lose nothing.

For each named stream the lab reports the characters delivered to the user process (everything before the first sync), the characters delivered to the supervisory routine (everything after it), the byte offset of the sync, the reserved codes that were ignored rather than delivered with the side each was dropped from, and whether a sync character appeared at all. Control codes are printed in caret notation, so CARRIAGE RETURN reads as `^M` and octal 177 as `^?`.

**The tension with RFC 89.** Three weeks earlier RFC 89 recorded the MIT–Multics firsts and the local agreement behind them, which also carried 7-bit ASCII in 8-bit fields — but right-adjusted with the most significant bit **set**, so `A` (octal 101) went on the wire as octal 301. RFC 103 requires the opposite: rule 2 demands the leading bit be **clear** for every defined character, because the entire high half is reserved for control. The same octet therefore means different things three weeks apart — octal 301 is the letter `A` under the RFC 89 convention and an ignored reserved code under RFC 103. That is a site-pair agreement sitting next to a proposed network rule, and the reason the network wanted a rule. The RFC 89 convention has its own lab here, `cmd/netascii89`, which this lab does not touch.

## Boundaries and tradeoffs

Only the in-band convention of rules 1 to 4 is implemented. There is no NCP, no connection, no links and no INS or INR control messages, so rule 5's requirement that an INS be sent alongside the sync character, rule 6's instruction to suspend and wait when a sync arrives before its matching INS, and rule 7's delegation of the whole function to a TELNET-like module are all out of scope. Nothing is suspended or resumed; the lab reports a split, it does not drive a process. Buffer allocation, the possibility that the message carrying the sync cannot be sent at all, and the note's own admission that the technique cannot tolerate a lost character boundary or an unmatched INS are not modelled.

**Mine, not the RFC's:** RFC 103 never says what a second interrupt sync character in one stream means. This lab chose a rule — *the first sync switches the stream; later syncs are reported at their offsets and filtered out of both streams, never delivered as text* — because rule 3 places one sync at one point and rule 4's note says the sync is filtered out by the system and never reaches a user's buffer, which argues against ever delivering it. Switching back and forth on each sync would be an equally arguable reading; it is not what this lab does. Also mine: hex input with whitespace ignored so samples stay readable, caret notation for control codes, the 4096-octet and 20-stream limits, and recording which side each ignored reserved code was dropped from. A stream with no sync character, and a stream carrying reserved codes, are findings rather than errors, so a broken convention can be seen instead of stopped at. Educational model, not historical compliance.

Input is one JSON object of 1 to 20 named streams, each with hex octets. Rejected: no streams, more than 20 streams, a blank or missing stream name, a non-hex digit, an odd number of hex digits, an empty stream, and more than 4096 octets in one stream. Unknown fields, trailing JSON and input above 64 KiB are rejected by the CLI.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/interrupt103 < cmd/interrupt103/scenario.json
go run ./cmd/interrupt103 -html < cmd/interrupt103/scenario.json > docs/rfc103/index.html
go test -race ./cmd/interrupt103
go vet ./cmd/interrupt103
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Clean split: DIR typed, interrupt key, then QUIT to the supervisor",
      "octets": 8,
      "interrupt_sync_seen": true,
      "sync_byte_offset": 3,
      "additional_sync_offsets": [],
      "user_process": "DIR",
      "user_process_octets": 3,
      "supervisory": "QUIT",
      "supervisory_octets": 4,
      "reserved_ignored": [],
      "reserved_ignored_octets": 0,
      "delivered_octets": 7
    },
    {
      "name": "No interrupt key pressed: the whole line stays with the user process",
      "octets": 6,
      "interrupt_sync_seen": false,
      "additional_sync_offsets": [],
      "user_process": "LOGIN^M",
      "user_process_octets": 6,
      "supervisory": "",
      "supervisory_octets": 0,
      "reserved_ignored": [],
      "reserved_ignored_octets": 0,
      "delivered_octets": 6
    },
    {
      "name": "Reserved codes on both sides of the sync are ignored, not delivered",
      "octets": 9,
      "interrupt_sync_seen": true,
      "sync_byte_offset": 3,
      "additional_sync_offsets": [],
      "user_process": "HI",
      "user_process_octets": 2,
      "supervisory": "STOP",
      "supervisory_octets": 4,
      "reserved_ignored": [
        {
          "byte_offset": 2,
          "octal": "201",
          "side": "user process"
        },
        {
          "byte_offset": 4,
          "octal": "377",
          "side": "supervisory"
        }
      ],
      "reserved_ignored_octets": 2,
      "delivered_octets": 6
    },
    {
      "name": "Two interrupt keys: the first switches, the second is reported",
      "octets": 5,
      "interrupt_sync_seen": true,
      "sync_byte_offset": 1,
      "additional_sync_offsets": [
        3
      ],
      "user_process": "A",
      "user_process_octets": 1,
      "supervisory": "BC",
      "supervisory_octets": 2,
      "reserved_ignored": [],
      "reserved_ignored_octets": 0,
      "delivered_octets": 3
    }
  ]
}
```

Tests are in model_test.go and are table-driven: a clean split with the exact characters on each side, a sync as the first octet, a sync as the last octet, no sync at all, reserved codes 201 and 377 ignored and counted on both sides of the sync, the boundary pair of octal 177 against octal 200, a second sync handled by the documented rule, an octet-routing identity on every case, the maximum stream size, every rejection above, HTML escaping and the CLI paths.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc103/) is static saved Go output, not a live backend.
