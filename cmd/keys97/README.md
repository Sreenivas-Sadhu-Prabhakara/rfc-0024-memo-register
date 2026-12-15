# RFC 97: First Cut at a Proposed Telnet Protocol

John T. Melvin and Richard W. Watson of SRI-ARC wrote this on 15 February 1971 to set specifications for online access to the Network Information Center. It is an ancestor of Telnet, not Telnet: the authors say plainly that other sites may find the requirements hard to meet and that "the final Telnet protocol will differ from the one stated in this NWG/RFC". Its lasting idea is the basic assumption of section 2A, that a terminal at a user site should appear over the network as logically equivalent to one directly connected to the server site.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc97.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc97.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 96 is its companion paper. These are historical documents, not production protocol recommendations.

## Applications and exercise

Input method translation for keyboards that cannot reach every code point; keyboard remapping and chorded-modifier layers in a terminal emulator; teaching accessibility input translation, where a reduced key set must still produce a full character repertoire. Selected: a Telnet input-convention translator that turns the keys a user strikes on a single-case terminal into the ASCII code stream the server receives, applying the default case, the case shift character and the control escape character of RFC 97 convention 3B.

A terminal profile supplies the default case (`upper` or `lower`), the case shift character, the control escape character and the echo case (1, 2 or 3). For each named sequence the lab reports a per-key table (the key struck, what was emitted, its decimal and hex code, and a note), the resulting ASCII codes, whether every emitted code is within the 128-code set, and which party echoes under the declared case per convention 3A.

The case shift character makes the **next** alphabetic key struck emit in the other case, and only that key. The control escape character converts the **next** key struck into its control code: escape then `C` emits 0x03 (ETX), and escape then `?` emits 0x7F (DEL), the code RFC 97 appendix A names as the NLS(NIC) interrupt. Two situations are reported as findings rather than silently dropped: a case shift or control escape struck at the very end of a sequence with nothing to modify, and a control escape applied to a key with no control equivalent.

## Boundaries and tradeoffs

**This is not the Telnet of RFC 854. It implements no option negotiation, no IAC commands and no network connection at all** — only the input-translation conventions of RFC 97 section 3B applied to a typed stream of printable ASCII.

RFC 97 does not say what happens when the case shift and control escape characters are struck one after the other, so the precedence here is this lab's own convention: **modifiers never stack, and the key following a modifier is always data.** A pending control escape therefore converts the case shift character itself (escape then `^` emits 0x1E, RS), and a pending case shift treats the control escape character as an ordinary non-alphabetic key.

The format control characters HT, VT, FF, LF and CR are passed through rather than normalised, which is what RFC 97 sections 2C and 3C leave for further study. Nothing here implements the end-of-stream character of 3F, the CR/CRLF/EOL reconciliation of 3E, the escape-to-local-system behaviour of 3G, or the NCP connection protocol of appendix A. The echo case is declared, not negotiated. Educational model, not historical compliance.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/keys97 < cmd/keys97/keystrokes.json
go run ./cmd/keys97 -html < cmd/keys97/keystrokes.json > docs/rfc97/index.html
go test -race ./cmd/keys97
go vet ./cmd/keys97
go build ./cmd/keys97
```

Actual executed Go output:

```json
{
  "profile": {
    "default_case": "upper",
    "case_shift": "^",
    "control_escape": "#",
    "echo_case": 2
  },
  "echoed_by": "user site",
  "echo_note": "Cases 2 and 3 are user-site echoed, which is exactly what RFC 97 convention 3A has the server assume until explicitly commanded otherwise.",
  "results": [
    {
      "name": "Plain line, single-case terminal",
      "keys": [
        {
          "index": 1,
          "struck": "l",
          "emitted": "L",
          "code": 76,
          "hex": "0x4C",
          "note": "default upper case applied"
        },
        {
          "index": 2,
          "struck": "o",
          "emitted": "O",
          "code": 79,
          "hex": "0x4F",
          "note": "default upper case applied"
        },
        {
          "index": 3,
          "struck": "g",
          "emitted": "G",
          "code": 71,
          "hex": "0x47",
          "note": "default upper case applied"
        },
        {
          "index": 4,
          "struck": "i",
          "emitted": "I",
          "code": 73,
          "hex": "0x49",
          "note": "default upper case applied"
        },
        {
          "index": 5,
          "struck": "n",
          "emitted": "N",
          "code": 78,
          "hex": "0x4E",
          "note": "default upper case applied"
        },
        {
          "index": 6,
          "struck": " ",
          "emitted": "SP",
          "code": 32,
          "hex": "0x20"
        },
        {
          "index": 7,
          "struck": "n",
          "emitted": "N",
          "code": 78,
          "hex": "0x4E",
          "note": "default upper case applied"
        },
        {
          "index": 8,
          "struck": "l",
          "emitted": "L",
          "code": 76,
          "hex": "0x4C",
          "note": "default upper case applied"
        },
        {
          "index": 9,
          "struck": "s",
          "emitted": "S",
          "code": 83,
          "hex": "0x53",
          "note": "default upper case applied"
        }
      ],
      "codes": [
        76,
        79,
        71,
        73,
        78,
        32,
        78,
        76,
        83
      ],
      "within_128_code_set": true,
      "findings": []
    },
    {
      "name": "Case shift and control escape together",
      "keys": [
        {
          "index": 1,
          "struck": "^",
          "emitted": "none",
          "note": "case shift character; shifts the next key struck"
        },
        {
          "index": 2,
          "struck": "h",
          "emitted": "h",
          "code": 104,
          "hex": "0x68",
          "note": "case shift emitted this key in lower case"
        },
        {
          "index": 3,
          "struck": "i",
          "emitted": "I",
          "code": 73,
          "hex": "0x49",
          "note": "default upper case applied"
        },
        {
          "index": 4,
          "struck": " ",
          "emitted": "SP",
          "code": 32,
          "hex": "0x20"
        },
        {
          "index": 5,
          "struck": "t",
          "emitted": "T",
          "code": 84,
          "hex": "0x54",
          "note": "default upper case applied"
        },
        {
          "index": 6,
          "struck": "h",
          "emitted": "H",
          "code": 72,
          "hex": "0x48",
          "note": "default upper case applied"
        },
        {
          "index": 7,
          "struck": "e",
          "emitted": "E",
          "code": 69,
          "hex": "0x45",
          "note": "default upper case applied"
        },
        {
          "index": 8,
          "struck": "r",
          "emitted": "R",
          "code": 82,
          "hex": "0x52",
          "note": "default upper case applied"
        },
        {
          "index": 9,
          "struck": "e",
          "emitted": "E",
          "code": 69,
          "hex": "0x45",
          "note": "default upper case applied"
        },
        {
          "index": 10,
          "struck": "#",
          "emitted": "none",
          "note": "control escape character; converts the next key struck"
        },
        {
          "index": 11,
          "struck": "C",
          "emitted": "ETX",
          "code": 3,
          "hex": "0x03",
          "note": "control escape converted this key to ETX"
        }
      ],
      "codes": [
        104,
        73,
        32,
        84,
        72,
        69,
        82,
        69,
        3
      ],
      "within_128_code_set": true,
      "findings": []
    },
    {
      "name": "Format control, a key with no control code, and the two escapes in a row",
      "keys": [
        {
          "index": 1,
          "struck": "#",
          "emitted": "none",
          "note": "control escape character; converts the next key struck"
        },
        {
          "index": 2,
          "struck": "M",
          "emitted": "CR",
          "code": 13,
          "hex": "0x0D",
          "note": "control escape converted this key to CR; format control character passed through unnormalised"
        },
        {
          "index": 3,
          "struck": "#",
          "emitted": "none",
          "note": "control escape character; converts the next key struck"
        },
        {
          "index": 4,
          "struck": "1",
          "emitted": "none",
          "note": "control escape applied to a key with no control equivalent"
        },
        {
          "index": 5,
          "struck": "#",
          "emitted": "none",
          "note": "control escape character; converts the next key struck"
        },
        {
          "index": 6,
          "struck": "^",
          "emitted": "RS",
          "code": 30,
          "hex": "0x1E",
          "note": "control escape converted this key to RS"
        }
      ],
      "codes": [
        13,
        30
      ],
      "within_128_code_set": true,
      "findings": [
        "key 4: control escape applied to \"1\", which has no control equivalent; nothing emitted"
      ]
    },
    {
      "name": "Dangling case shift at the end",
      "keys": [
        {
          "index": 1,
          "struck": "b",
          "emitted": "B",
          "code": 66,
          "hex": "0x42",
          "note": "default upper case applied"
        },
        {
          "index": 2,
          "struck": "y",
          "emitted": "Y",
          "code": 89,
          "hex": "0x59",
          "note": "default upper case applied"
        },
        {
          "index": 3,
          "struck": "e",
          "emitted": "E",
          "code": 69,
          "hex": "0x45",
          "note": "default upper case applied"
        },
        {
          "index": 4,
          "struck": "^",
          "emitted": "none",
          "note": "dangling case shift; nothing follows it to modify"
        }
      ],
      "codes": [
        66,
        89,
        69
      ],
      "within_128_code_set": true,
      "findings": [
        "key 4: case shift struck at the end of the sequence with nothing to modify"
      ]
    }
  ]
}
```

`plan` returns an error, rather than panicking, for: no sequences or more than 20; a blank, untrimmed or over-long sequence name; a default case other than `upper` or `lower`; an echo case outside 1, 2 and 3; a case shift or control escape that is not a single printable ASCII character; a case shift equal to the control escape; a key outside printable ASCII in the typed stream; and more than 1024 keys in one sequence. A dangling escape and an impossible control conversion are findings, not errors.

Tests are table-driven in model_test.go and assert concrete codes, emitted names and finding text, including the control escape on `C` producing exactly 0x03, the case shift flipping exactly one key and not the one after it, both precedence cases above, every printable key under the control escape being either in range or flagged, and each rejection listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc97/) is static saved Go output, not a live backend.
