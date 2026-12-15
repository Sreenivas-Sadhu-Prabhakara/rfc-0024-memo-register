# RFC 110: Conventions for Using an IBM 2741 Terminal as a User Console for Access to Network Server Hosts

J. Winett of MIT Lincoln Laboratory wrote this memo to the NIC on 25 March 1971. An IBM 2741 was a Selectric typewriter wired as a terminal, and Lincoln Laboratory wanted to use one as a user console for reaching server hosts across the ARPA network. The problem the memo states is arithmetic before it is protocol: the keyboard can key 92 different codes, ASCII has 128, and the two sets do not even nest, because two keys the terminal has are not ASCII codes at all. The answer it proposes — one key reserved as an escape or prefix character, plus single keys for character delete, line delete, logical line end and a system escape to the user's own program — is the shape every input method has used since.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc110.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc110.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author J. Winett; updates: none; updated_by: **RFC 135**; obsoletes: none; obsoleted_by: none. No errata page is listed.

The document carries a notice of its own: it "has not been reviewed for public release and is intended only for use with the ARPA network. It should not be quoted or cited in any publication not related to the ARPA network." RFC 115's NIC handling policy, built as the sibling lab `cmd/niccat115`, presumes such notices do not apply to NIC cataloguing and distribution. These are historical documents, not production protocol recommendations.

## Applications and exercise

Input method design, where a reduced key set must still produce a full character repertoire; keyboard remapping and compose-key layers in a terminal emulator; teaching assistive input, where a switch or a small keypad has to reach every code a system can accept. Selected: a 2741 keyboard coverage calculator and line-editing translator, in two halves.

**Coverage.** From the declared keyable set and the two unkeyable lists, the lab partitions the 128 ASCII codes into those a 2741 can key directly, those reachable only through the escape convention, and those reachable by neither, then checks that the three parts sum to 128 and reports the sum. It computes the partition rather than asserting RFC 110's arithmetic: 88 graphics and 4 controls make 92 keyable codes, of which the cent graphic and the New Line control have no single ASCII code, leaving **90 directly keyable**; the 7 ASCII graphics and 31 other ASCII controls a 2741 cannot key make **38 escape-only**; **0 unreachable**; **90 + 38 + 0 = 128**. The cent graphic and NL are reported as keys with no single ASCII code, which is a different thing from an ASCII code with no key — the gap runs both ways.

**Translation.** A profile names the escape character, the character delete, the line delete, the logical line end and the system escape, and the line end the host wants NL translated into (NL, CR or LF). For each named keyed sequence the lab reports what happened at every keystroke and the logical lines the server host receives: character delete removes itself and the preceding character, line delete removes itself and the whole current input line, logical line end closes the line as if NL were keyed, the escape plus following characters delivers a code the keyboard cannot reach, and characters between two system escape characters are interpreted by the user program and never enter the server stream. A dangling escape, a character delete with nothing to delete and a line delete on an empty line are reported as findings and the translation continues.

## Boundaries and tradeoffs

**The escape encoding is this lab's own and is marked as such.** RFC 110 fixes the shape of the convention — one character chosen as an escape which, with the characters following it, converts into any desired ASCII code — but not an encoding this lab had to obey. Here the escape is followed by **two hexadecimal digits naming the target ASCII code**, so a left brace is keyed as escape, 7, B. RFC 110 does itself recommend mnemonic pairs — escape then `(` for a left brace, escape then two letters such as C R for a control code — and the uniform hexadecimal form was chosen over them so that the reachable set is exactly 0 to 127 and can be checked against the coverage partition. The RFC's recommended special characters are the logical NOT and cent graphics, which ASCII has no codes for; the sample profile substitutes `~` and `%`, which is also this lab's choice.

Three more rules RFC 110 leaves open, all this lab's own and all marked in the report: a line end, whether the logical line end character or NL, **delivers a line only if something was keyed since the last line end**, so a logical line end followed immediately by NL does not produce an empty extra line; inside a system-escape excursion every key is literal text for the user program, with no editing and no escape; and an escape followed by a key that is not a hexadecimal digit abandons the sequence as a finding, with that key then treated as ordinary data.

The cent graphic has no ASCII code at all, so keying it delivers nothing to the server host and is reported as a finding — the lab does not invent a code for it. **There is no network and no server host.** Nothing is connected, nothing is sent. The INS and INR network control commands RFC 110 discusses are not implemented, nor is the 2741 attention button, nor any of the other user-program commands the memo lists (suppress and restore typeout, direct output or input to a disk file, abort the user program). The character-at-a-time form of the system escape is modelled; the line-at-a-time form, where the excursion runs to the next NL, is not. The RFC 97 lab, `cmd/keys97`, does the closely related escape-character translation for a single-case terminal; its case-shift logic is not duplicated here.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/terminal110 < cmd/terminal110/scenario.json
go run ./cmd/terminal110 -html < cmd/terminal110/scenario.json > docs/rfc110/index.html
go test -race ./cmd/terminal110
go vet ./cmd/terminal110
go build ./cmd/terminal110
```

Keyed sequences are given as JSON strings. Printable ASCII stands for itself, `\n` is the NL key, `\t` is HT, `\b` is BS, and `¢` is the cent key. A key the 2741 does not have — a brace, a bracket, a caret, a backslash, a grave accent, or any of the 31 unkeyable controls — is rejected rather than quietly accepted, because the point of the exercise is that it cannot be struck.

`plan` returns an error, never a panic, for: no sequences or more than 20; a blank, untrimmed or over-long sequence name; any two of the five special characters being equal; a special character outside printable ASCII, or one the 2741 cannot key; a `host_line_end` other than `nl`, `cr` or `lf`; a keyed character outside the 2741's declared set; more than 1024 keystrokes in one sequence; and an escape sequence naming a target code outside 0 to 127.

Tests are table-driven in model_test.go and assert concrete text, codes and finding strings: the coverage partition with all three part sizes and both unkeyable list lengths, character delete removing exactly itself and one preceding character and being flagged at line start, line delete clearing only the current line and not a line already closed, a logical line end followed by NL delivering two lines and not three, every one of the 128 ASCII codes being reachable through the escape, a dangling escape flagged, system-escape text routed to the user program and absent from the server stream, and each rejection above.

Actual executed Go output:

```json
{
  "profile": {
    "escape": "~",
    "character_delete": "@",
    "line_delete": "%",
    "logical_line_end": "#",
    "system_escape": "|",
    "host_line_end": "cr"
  },
  "host_line_end_code": 13,
  "host_line_end_note": "The NL key is translated to CR, the line end this host expects.",
  "coverage": {
    "graphic_keys": 88,
    "control_keys": 4,
    "keyable_keys": 92,
    "keys_with_no_single_ascii_code": [
      "the cent graphic",
      "the New Line control (NL)"
    ],
    "directly_keyable_codes": 90,
    "escape_only_codes": 38,
    "unreachable_codes": 0,
    "sum": 128,
    "sums_to_128": true,
    "unkeyable_graphics": [
      {
        "code": 91,
        "hex": "0x5B",
        "name": "["
      },
      {
        "code": 92,
        "hex": "0x5C",
        "name": "\\"
      },
      {
        "code": 93,
        "hex": "0x5D",
        "name": "]"
      },
      {
        "code": 94,
        "hex": "0x5E",
        "name": "^"
      },
      {
        "code": 96,
        "hex": "0x60",
        "name": "`"
      },
      {
        "code": 123,
        "hex": "0x7B",
        "name": "{"
      },
      {
        "code": 125,
        "hex": "0x7D",
        "name": "}"
      }
    ],
    "unkeyable_controls": [
      {
        "code": 0,
        "hex": "0x00",
        "name": "NUL"
      },
      {
        "code": 1,
        "hex": "0x01",
        "name": "SOH"
      },
      {
        "code": 2,
        "hex": "0x02",
        "name": "STX"
      },
      {
        "code": 3,
        "hex": "0x03",
        "name": "ETX"
      },
      {
        "code": 4,
        "hex": "0x04",
        "name": "EOT"
      },
      {
        "code": 5,
        "hex": "0x05",
        "name": "ENQ"
      },
      {
        "code": 6,
        "hex": "0x06",
        "name": "ACK"
      },
      {
        "code": 7,
        "hex": "0x07",
        "name": "BEL"
      },
      {
        "code": 10,
        "hex": "0x0A",
        "name": "LF"
      },
      {
        "code": 11,
        "hex": "0x0B",
        "name": "VT"
      },
      {
        "code": 12,
        "hex": "0x0C",
        "name": "FF"
      },
      {
        "code": 13,
        "hex": "0x0D",
        "name": "CR"
      },
      {
        "code": 14,
        "hex": "0x0E",
        "name": "SO"
      },
      {
        "code": 15,
        "hex": "0x0F",
        "name": "SI"
      },
      {
        "code": 16,
        "hex": "0x10",
        "name": "DLE"
      },
      {
        "code": 17,
        "hex": "0x11",
        "name": "DC1"
      },
      {
        "code": 18,
        "hex": "0x12",
        "name": "DC2"
      },
      {
        "code": 19,
        "hex": "0x13",
        "name": "DC3"
      },
      {
        "code": 20,
        "hex": "0x14",
        "name": "DC4"
      },
      {
        "code": 21,
        "hex": "0x15",
        "name": "NAK"
      },
      {
        "code": 22,
        "hex": "0x16",
        "name": "SYN"
      },
      {
        "code": 23,
        "hex": "0x17",
        "name": "ETB"
      },
      {
        "code": 24,
        "hex": "0x18",
        "name": "CAN"
      },
      {
        "code": 25,
        "hex": "0x19",
        "name": "EM"
      },
      {
        "code": 26,
        "hex": "0x1A",
        "name": "SUB"
      },
      {
        "code": 27,
        "hex": "0x1B",
        "name": "ESC"
      },
      {
        "code": 28,
        "hex": "0x1C",
        "name": "FS"
      },
      {
        "code": 29,
        "hex": "0x1D",
        "name": "GS"
      },
      {
        "code": 30,
        "hex": "0x1E",
        "name": "RS"
      },
      {
        "code": 31,
        "hex": "0x1F",
        "name": "US"
      },
      {
        "code": 127,
        "hex": "0x7F",
        "name": "DEL"
      }
    ]
  },
  "results": [
    {
      "name": "Clean line, closed by the NL key",
      "keys": [
        {
          "index": 1,
          "key": "L",
          "code": 76,
          "hex": "0x4C",
          "action": "delivered L"
        },
        {
          "index": 2,
          "key": "O",
          "code": 79,
          "hex": "0x4F",
          "action": "delivered O"
        },
        {
          "index": 3,
          "key": "G",
          "code": 71,
          "hex": "0x47",
          "action": "delivered G"
        },
        {
          "index": 4,
          "key": "I",
          "code": 73,
          "hex": "0x49",
          "action": "delivered I"
        },
        {
          "index": 5,
          "key": "N",
          "code": 78,
          "hex": "0x4E",
          "action": "delivered N"
        },
        {
          "index": 6,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 7,
          "key": "S",
          "code": 83,
          "hex": "0x53",
          "action": "delivered S"
        },
        {
          "index": 8,
          "key": "M",
          "code": 77,
          "hex": "0x4D",
          "action": "delivered M"
        },
        {
          "index": 9,
          "key": "I",
          "code": 73,
          "hex": "0x49",
          "action": "delivered I"
        },
        {
          "index": 10,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 11,
          "key": "H",
          "code": 72,
          "hex": "0x48",
          "action": "delivered H"
        },
        {
          "index": 12,
          "key": "NL",
          "action": "NL: closed logical line 1"
        }
      ],
      "lines": [
        {
          "index": 1,
          "codes": [
            76,
            79,
            71,
            73,
            78,
            32,
            83,
            77,
            73,
            84,
            72
          ],
          "text": "LOGIN\u003cSP\u003eSMITH",
          "terminator": "NL key"
        }
      ],
      "user_program": [],
      "findings": []
    },
    {
      "name": "Character delete and line delete in one input line",
      "keys": [
        {
          "index": 1,
          "key": "C",
          "code": 67,
          "hex": "0x43",
          "action": "delivered C"
        },
        {
          "index": 2,
          "key": "O",
          "code": 79,
          "hex": "0x4F",
          "action": "delivered O"
        },
        {
          "index": 3,
          "key": "N",
          "code": 78,
          "hex": "0x4E",
          "action": "delivered N"
        },
        {
          "index": 4,
          "key": "N",
          "code": 78,
          "hex": "0x4E",
          "action": "delivered N"
        },
        {
          "index": 5,
          "key": "E",
          "code": 69,
          "hex": "0x45",
          "action": "delivered E"
        },
        {
          "index": 6,
          "key": "X",
          "code": 88,
          "hex": "0x58",
          "action": "delivered X"
        },
        {
          "index": 7,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 8,
          "key": "@",
          "action": "character delete: removed itself and the preceding T"
        },
        {
          "index": 9,
          "key": "@",
          "action": "character delete: removed itself and the preceding X"
        },
        {
          "index": 10,
          "key": "C",
          "code": 67,
          "hex": "0x43",
          "action": "delivered C"
        },
        {
          "index": 11,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 12,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 13,
          "key": "H",
          "code": 72,
          "hex": "0x48",
          "action": "delivered H"
        },
        {
          "index": 14,
          "key": "O",
          "code": 79,
          "hex": "0x4F",
          "action": "delivered O"
        },
        {
          "index": 15,
          "key": "S",
          "code": 83,
          "hex": "0x53",
          "action": "delivered S"
        },
        {
          "index": 16,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 17,
          "key": "%",
          "action": "line delete: removed itself and the 12 characters of the current input line"
        },
        {
          "index": 18,
          "key": "O",
          "code": 79,
          "hex": "0x4F",
          "action": "delivered O"
        },
        {
          "index": 19,
          "key": "P",
          "code": 80,
          "hex": "0x50",
          "action": "delivered P"
        },
        {
          "index": 20,
          "key": "E",
          "code": 69,
          "hex": "0x45",
          "action": "delivered E"
        },
        {
          "index": 21,
          "key": "N",
          "code": 78,
          "hex": "0x4E",
          "action": "delivered N"
        },
        {
          "index": 22,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 23,
          "key": "H",
          "code": 72,
          "hex": "0x48",
          "action": "delivered H"
        },
        {
          "index": 24,
          "key": "O",
          "code": 79,
          "hex": "0x4F",
          "action": "delivered O"
        },
        {
          "index": 25,
          "key": "S",
          "code": 83,
          "hex": "0x53",
          "action": "delivered S"
        },
        {
          "index": 26,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 27,
          "key": "NL",
          "action": "NL: closed logical line 1"
        }
      ],
      "lines": [
        {
          "index": 1,
          "codes": [
            79,
            80,
            69,
            78,
            32,
            72,
            79,
            83,
            84
          ],
          "text": "OPEN\u003cSP\u003eHOST",
          "terminator": "NL key"
        }
      ],
      "user_program": [],
      "findings": []
    },
    {
      "name": "Escape reaching braces, then a logical line end followed by NL",
      "keys": [
        {
          "index": 1,
          "key": "S",
          "code": 83,
          "hex": "0x53",
          "action": "delivered S"
        },
        {
          "index": 2,
          "key": "E",
          "code": 69,
          "hex": "0x45",
          "action": "delivered E"
        },
        {
          "index": 3,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 4,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 5,
          "key": "~",
          "action": "escape: the next two hexadecimal digits name the target ASCII code"
        },
        {
          "index": 6,
          "key": "7",
          "action": "escape: first hexadecimal digit of the target code"
        },
        {
          "index": 7,
          "key": "B",
          "code": 123,
          "hex": "0x7B",
          "action": "escape: delivered {, which the 2741 cannot key directly"
        },
        {
          "index": 8,
          "key": "A",
          "code": 65,
          "hex": "0x41",
          "action": "delivered A"
        },
        {
          "index": 9,
          "key": "~",
          "action": "escape: the next two hexadecimal digits name the target ASCII code"
        },
        {
          "index": 10,
          "key": "7",
          "action": "escape: first hexadecimal digit of the target code"
        },
        {
          "index": 11,
          "key": "D",
          "code": 125,
          "hex": "0x7D",
          "action": "escape: delivered }, which the 2741 cannot key directly"
        },
        {
          "index": 12,
          "key": "#",
          "action": "logical line end: closed logical line 1, treated as if NL were keyed"
        },
        {
          "index": 13,
          "key": "NL",
          "action": "NL with nothing keyed since the last line end; no line delivered"
        },
        {
          "index": 14,
          "key": "N",
          "code": 78,
          "hex": "0x4E",
          "action": "delivered N"
        },
        {
          "index": 15,
          "key": "E",
          "code": 69,
          "hex": "0x45",
          "action": "delivered E"
        },
        {
          "index": 16,
          "key": "X",
          "code": 88,
          "hex": "0x58",
          "action": "delivered X"
        },
        {
          "index": 17,
          "key": "T",
          "code": 84,
          "hex": "0x54",
          "action": "delivered T"
        },
        {
          "index": 18,
          "key": "NL",
          "action": "NL: closed logical line 2"
        }
      ],
      "lines": [
        {
          "index": 1,
          "codes": [
            83,
            69,
            84,
            32,
            123,
            65,
            125
          ],
          "text": "SET\u003cSP\u003e{A}",
          "terminator": "logical line end character"
        },
        {
          "index": 2,
          "codes": [
            78,
            69,
            88,
            84
          ],
          "text": "NEXT",
          "terminator": "NL key"
        }
      ],
      "user_program": [],
      "findings": []
    },
    {
      "name": "System-escape excursion, the cent key and a dangling escape",
      "keys": [
        {
          "index": 1,
          "key": "|",
          "action": "system escape: keys now go to the user program"
        },
        {
          "index": 2,
          "key": "S",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 3,
          "key": "U",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 4,
          "key": "P",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 5,
          "key": "P",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 6,
          "key": "R",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 7,
          "key": "E",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 8,
          "key": "S",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 9,
          "key": "S",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 10,
          "key": "SP",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 11,
          "key": "T",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 12,
          "key": "Y",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 13,
          "key": "P",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 14,
          "key": "E",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 15,
          "key": "O",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 16,
          "key": "U",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 17,
          "key": "T",
          "action": "interpreted by the user program, not sent to the server host"
        },
        {
          "index": 18,
          "key": "|",
          "action": "system escape: excursion ends, keys go to the server host again"
        },
        {
          "index": 19,
          "key": "P",
          "code": 80,
          "hex": "0x50",
          "action": "delivered P"
        },
        {
          "index": 20,
          "key": "R",
          "code": 82,
          "hex": "0x52",
          "action": "delivered R"
        },
        {
          "index": 21,
          "key": "I",
          "code": 73,
          "hex": "0x49",
          "action": "delivered I"
        },
        {
          "index": 22,
          "key": "C",
          "code": 67,
          "hex": "0x43",
          "action": "delivered C"
        },
        {
          "index": 23,
          "key": "E",
          "code": 69,
          "hex": "0x45",
          "action": "delivered E"
        },
        {
          "index": 24,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 25,
          "key": "cent",
          "action": "cent graphic keyed; it has no single ASCII code, so nothing was delivered"
        },
        {
          "index": 26,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 27,
          "key": "I",
          "code": 73,
          "hex": "0x49",
          "action": "delivered I"
        },
        {
          "index": 28,
          "key": "S",
          "code": 83,
          "hex": "0x53",
          "action": "delivered S"
        },
        {
          "index": 29,
          "key": "SP",
          "code": 32,
          "hex": "0x20",
          "action": "delivered SP"
        },
        {
          "index": 30,
          "key": "5",
          "code": 53,
          "hex": "0x35",
          "action": "delivered 5"
        },
        {
          "index": 31,
          "key": "~",
          "action": "escape: the next two hexadecimal digits name the target ASCII code"
        }
      ],
      "lines": [],
      "pending_line": {
        "codes": [
          80,
          82,
          73,
          67,
          69,
          32,
          32,
          73,
          83,
          32,
          53
        ],
        "text": "PRICE\u003cSP\u003e\u003cSP\u003eIS\u003cSP\u003e5",
        "terminator": "none; no line end was keyed"
      },
      "user_program": [
        "SUPPRESS TYPEOUT"
      ],
      "findings": [
        "keystroke 25: the cent key has no single ASCII code; nothing delivered to the server host",
        "keystroke 31: escape left dangling at the end of input; no target code followed it"
      ]
    }
  ]
}
```

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc110/) is static saved Go output, not a live backend.
