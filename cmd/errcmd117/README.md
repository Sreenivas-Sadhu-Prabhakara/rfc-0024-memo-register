# RFC 117: Some comments on the official protocol

J. Wong wrote this note at UCLA on 7 April 1971, out of the experience of actually implementing an NCP. Document No. 1 and RFC 107 had described connection establishment, connection termination and flow control in great detail; what they had not described, Wong argued, was what an NCP should do when any of it goes wrong. Three things were left under-specified: the handling of ERR control commands, IMP-to-host messages of types other than 0 (regular), 4 (nop) and 5 (rfnm), and messages with the From-imp bit on. "The Protocol is not complete if the above situations are not handled clearly," he wrote, and asked the Host-Host Protocol Glitch Cleaning Committee to take it up. For the ERR commands he did the committee's homework in advance: seven error conditions were already in Document No. 1, he proposed six more, and he suggested the arguments each ERR ought to carry so the report says what actually went wrong. Document No. 1 had asked every site to document the information in its own ERR command. By April 1971 none had, and the stated reason is the telling one — nobody was sure which information was important.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc117.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc117.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy, author J. Wong; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

RFC 117 is a comment on two documents rather than a modification of them: Document No. 1 (the host-host protocol itself) and **RFC 107**, the output of the Glitch Cleaning Committee's second meeting. This repository has a lab for RFC 107 at `cmd/format107`; read that one as the official text this note is complaining about, and note that RFC 107 is where the 80-bit figure below comes from. Nothing in RFC 117 is itself official: the six conditions it adds and the arguments it suggests are proposals put to the committee, and the RFC Editor records no document that updates or obsoletes this one.

## Applications and exercise

Budgeting a diagnostic payload against a fixed-size field, so that a log line, a trace event or an error frame carries the context an operator needs instead of being silently cut off at the transport's limit; designing an error taxonomy where every code has a defined argument set rather than a free-text string, which is what makes failures aggregatable later; and auditing a specification for the gap this note is about — the conditions an implementation will certainly hit that the document never names, which each site then handles its own way.

Selected: an **ERR command budget checker**. Each input report names its condition letter (a to m), the offending command's op code and length in bits, and the arguments the sender wishes to include. For each report the lab gives the condition's description and whether it comes from Document No. 1 or is one of RFC 117's additions, the arguments RFC 117 suggests for that condition, the bits those arguments occupy, whether they fit the 80-bit ERR text portion and by how much they overflow if not, and where the "maximum of 72 bits" cap applies, whether the supplied message fragment was truncated and by how much. Across the report it counts the submitted reports by provenance, the overflows, the truncations, and the conditions that cannot fit their suggested arguments under any input at all.

Three facts the lab is careful about. The 80 bits is **RFC 107's**, not RFC 117's: the text portion of an ERR was fixed at 80 bits because 80 bits is long enough to hold the longest non-ERR command, and that decision was taken before anyone had decided what an ERR should contain. The **provenance split is the point of the note** — six of the thirteen conditions were not in the official document, so no site was ever obliged to report them, and the lab keeps the two sets distinct in the JSON, in the HTML and in the counts rather than presenting thirteen equal rules. And one condition, **(l)**, is structurally unable to fit: a link number, the number of bits sent, the number of bits allocated and the number of messages allocated come to 88 bits before a single bit of the message is included, against a budget of 80. The lab reports that as a property of the condition, computed from the argument widths rather than asserted, and condition (i) lands on exactly 80 before its message fragment, so one bit of message overflows it.

## Boundaries and tradeoffs

There is no NCP here. No ERR command is built, encoded, sent or received, no connection exists, and the op code, command length and argument list are an input description of a report a site would have sent. The lab adds up what RFC 117 says an error report ought to carry and compares the total with the space RFC 107 left for it; it moves no data. Only section 1 of the note is modelled. Sections 2 and 3 — the IMP message types 2, 7 and 9, the proposed RESET/RESET-reply commands and per-site up-bit, the suggestion that RESET makes ECO and ERP unnecessary, and the messages with the From-imp bit on — are out of scope, although the lab does carry condition (m), which is about ECO, ERP and ERR data lengths.

**Six of the thirteen conditions are RFC 117's proposals and are not official.** Conditions (a) to (g) are Document No. 1's; (h) to (m) are this note's suggestions to the committee. The argument sets are the ones the note itself lists, including the detail that its condition (f) names ALL, GVB, RET, INR and INS while its condition (h) names only GVB, RET, INR and INS.

Mine, not the RFC's, and marked as such in the code, the JSON and the page: RFC 117 states only three widths — an 8-bit error code to tell the error type, an 80-bit field to store the command in error, and "a maximum of 72 bits" of message. It gives **no width** for a link number, a connection's socket numbers, a connection status, a bit count or a message count. This lab reads those off the field widths Document No. 1 uses (link 8 bits, socket 32 so a connection's pair is 64, status 8, bit count 32, message count 16) and says so wherever a total depends on them; a different reading moves the totals, so the per-argument widths are published alongside every result rather than hidden in the sum. The op-code-only floor used to decide whether a condition can ever fit, the 20-report and 100-byte-name limits, and the 4096-bit ceiling on any supplied bit length are also this lab's conventions. An overflow, a truncation, an omitted argument and a condition from the unofficial set are recorded as findings so the committed sample exits zero; only malformed input is an error.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/errcmd117 < cmd/errcmd117/scenario.json
go run ./cmd/errcmd117 -html < cmd/errcmd117/scenario.json > docs/rfc117/index.html
go test -race ./cmd/errcmd117
go vet ./cmd/errcmd117
```

Actual executed Go output:

```json
{
  "budget_bits": 80,
  "fragment_cap_bits": 72,
  "conditions_from_document_no_1": 7,
  "conditions_proposed_by_rfc_117": 6,
  "conditions": [
    {
      "letter": "a",
      "description": "Illegal op code.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "op code in error",
          "width": "8 bits"
        },
        {
          "name": "part of message following op code",
          "width": "a maximum of 72 bits"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "b",
      "description": "End of message encountered before all expected parameters.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "c",
      "description": "Bad socket polarity within commands.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "d",
      "description": "Link number not in the range of 0 \u003c= L \u003c 32.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "e",
      "description": "A request (other than RTS/STR) on a non-existent socket.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "f",
      "description": "A request (ALL, GVB, RET, INR, INS) on a non-existent link number.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "g",
      "description": "Transmit over non-existent link number.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "suggested_arguments": [
        {
          "name": "link number",
          "width": "8 bits"
        },
        {
          "name": "beginning of message",
          "width": "a maximum of 72 bits"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "h",
      "description": "A request (GVB, RET, INR, INS) on an existent link, but connection is not established.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        },
        {
          "name": "socket numbers for the connection",
          "width": "64 bits"
        },
        {
          "name": "status of the connection",
          "width": "8 bits"
        }
      ],
      "minimum_argument_bits": 80,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "i",
      "description": "Transmit over an existent link, but connection is not established.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "link number",
          "width": "8 bits"
        },
        {
          "name": "beginning of message",
          "width": "a maximum of 72 bits"
        },
        {
          "name": "socket numbers for the connection",
          "width": "64 bits"
        },
        {
          "name": "status of the connection",
          "width": "8 bits"
        }
      ],
      "minimum_argument_bits": 80,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "j",
      "description": "ALL or GVB on a send connection.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        },
        {
          "name": "socket numbers for the connection",
          "width": "64 bits"
        }
      ],
      "minimum_argument_bits": 72,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "k",
      "description": "RET on a receive connection.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        },
        {
          "name": "socket numbers for the connection",
          "width": "64 bits"
        }
      ],
      "minimum_argument_bits": 72,
      "structurally_unable_to_fit": false
    },
    {
      "letter": "l",
      "description": "An attempt to send more than the allocated number of bits or messages.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "link number",
          "width": "8 bits"
        },
        {
          "name": "beginning of message",
          "width": "a maximum of 72 bits"
        },
        {
          "name": "number of bits sent",
          "width": "32 bits"
        },
        {
          "name": "number of bits allocated",
          "width": "32 bits"
        },
        {
          "name": "number of messages allocated",
          "width": "16 bits"
        }
      ],
      "minimum_argument_bits": 88,
      "structurally_unable_to_fit": true
    },
    {
      "letter": "m",
      "description": "ECO, ERP, ERR commands do not have the defined number of bits of data.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "suggested_arguments": [
        {
          "name": "the command in error",
          "width": "the length of the offending command"
        }
      ],
      "minimum_argument_bits": 8,
      "structurally_unable_to_fit": false
    }
  ],
  "results": [
    {
      "name": "Illegal op code 21, with 72 bits of what followed it",
      "condition": "a",
      "description": "Illegal op code.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "op_code": 21,
      "command_bits": 80,
      "suggested_arguments": [
        "op code in error",
        "part of message following op code"
      ],
      "arguments": [
        {
          "name": "op code in error",
          "width_source": "8 bits",
          "bits": 8
        },
        {
          "name": "part of message following op code",
          "width_source": "a maximum of 72 bits",
          "supplied_bits": 72,
          "bits": 72,
          "maximum_bits": 72
        }
      ],
      "total_argument_bits": 80,
      "budget_bits": 80,
      "fits_budget": true,
      "truncated_arguments": 0,
      "structurally_unable_to_fit": false
    },
    {
      "name": "Illegal op code 255, 96 bits of message offered",
      "condition": "a",
      "description": "Illegal op code.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "op_code": 255,
      "command_bits": 80,
      "suggested_arguments": [
        "op code in error",
        "part of message following op code"
      ],
      "arguments": [
        {
          "name": "op code in error",
          "width_source": "8 bits",
          "bits": 8
        },
        {
          "name": "part of message following op code",
          "width_source": "a maximum of 72 bits",
          "supplied_bits": 96,
          "bits": 72,
          "maximum_bits": 72,
          "truncated": true,
          "truncated_by_bits": 24
        }
      ],
      "total_argument_bits": 80,
      "budget_bits": 80,
      "fits_budget": true,
      "truncated_arguments": 1,
      "structurally_unable_to_fit": false,
      "notes": [
        "\"part of message following op code\" was truncated from 96 bits to the 72 bit maximum RFC 117 states, losing 24 bits of the message"
      ]
    },
    {
      "name": "Bad socket polarity within a 72 bit command",
      "condition": "c",
      "description": "Bad socket polarity within commands.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "op_code": 1,
      "command_bits": 72,
      "suggested_arguments": [
        "the command in error"
      ],
      "arguments": [
        {
          "name": "the command in error",
          "width_source": "the length of the offending command",
          "bits": 72
        }
      ],
      "total_argument_bits": 72,
      "budget_bits": 80,
      "fits_budget": true,
      "truncated_arguments": 0,
      "structurally_unable_to_fit": false
    },
    {
      "name": "Transmit over a non-existent link number",
      "condition": "g",
      "description": "Transmit over non-existent link number.",
      "provenance": "Document No. 1",
      "from_document_no_1": true,
      "op_code": 0,
      "command_bits": 32,
      "suggested_arguments": [
        "link number",
        "beginning of message"
      ],
      "arguments": [
        {
          "name": "link number",
          "width_source": "8 bits",
          "bits": 8
        },
        {
          "name": "beginning of message",
          "width_source": "a maximum of 72 bits",
          "supplied_bits": 64,
          "bits": 64,
          "maximum_bits": 72
        }
      ],
      "total_argument_bits": 72,
      "budget_bits": 80,
      "fits_budget": true,
      "truncated_arguments": 0,
      "structurally_unable_to_fit": false
    },
    {
      "name": "RET on a receive connection",
      "condition": "k",
      "description": "RET on a receive connection.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "op_code": 10,
      "command_bits": 40,
      "suggested_arguments": [
        "the command in error",
        "socket numbers for the connection"
      ],
      "arguments": [
        {
          "name": "the command in error",
          "width_source": "the length of the offending command",
          "bits": 40
        },
        {
          "name": "socket numbers for the connection",
          "width_source": "64 bits",
          "bits": 64
        }
      ],
      "total_argument_bits": 104,
      "budget_bits": 80,
      "fits_budget": false,
      "overflow_bits": 24,
      "truncated_arguments": 0,
      "structurally_unable_to_fit": false,
      "notes": [
        "the arguments total 104 bits and overflow the 80 bit ERR text portion by 24",
        "condition (k) is one of the six RFC 117 proposes; it is not in Document No. 1, so no site was obliged to report it"
      ]
    },
    {
      "name": "More bits sent on link 7 than were ever allocated",
      "condition": "l",
      "description": "An attempt to send more than the allocated number of bits or messages.",
      "provenance": "RFC 117 proposal",
      "from_document_no_1": false,
      "op_code": 9,
      "command_bits": 48,
      "suggested_arguments": [
        "link number",
        "beginning of message",
        "number of bits sent",
        "number of bits allocated",
        "number of messages allocated"
      ],
      "arguments": [
        {
          "name": "link number",
          "width_source": "8 bits",
          "bits": 8
        },
        {
          "name": "beginning of message",
          "width_source": "a maximum of 72 bits",
          "supplied_bits": 72,
          "bits": 72,
          "maximum_bits": 72
        },
        {
          "name": "number of bits sent",
          "width_source": "32 bits",
          "bits": 32
        },
        {
          "name": "number of bits allocated",
          "width_source": "32 bits",
          "bits": 32
        },
        {
          "name": "number of messages allocated",
          "width_source": "16 bits",
          "bits": 16
        }
      ],
      "total_argument_bits": 160,
      "budget_bits": 80,
      "fits_budget": false,
      "overflow_bits": 80,
      "truncated_arguments": 0,
      "structurally_unable_to_fit": true,
      "notes": [
        "the arguments total 160 bits and overflow the 80 bit ERR text portion by 80",
        "condition (l) cannot fit whatever is supplied: its fixed arguments alone need 88 bits against a budget of 80, even with no message fragment and a command of nothing but its op code",
        "condition (l) is one of the six RFC 117 proposes; it is not in Document No. 1, so no site was obliged to report it"
      ]
    }
  ],
  "reports_on_document_no_1_conditions": 4,
  "reports_on_proposed_conditions": 2,
  "reports_overflowing_budget": 2,
  "reports_with_a_truncated_fragment": 1,
  "conditions_unable_to_fit": [
    "l"
  ]
}
```

Tests are in `model_test.go`. They cover a condition (a) fragment of exactly 72 bits accepted whole and 73 truncated to 72 with the lost bit reported, together with 0, 71 and 144; the 80-bit boundary through condition (h), where a command of 8 bits totals exactly 80 and fits while 9 bits totals 81 and overflows by 1; all thirteen letters resolving to their description and provenance, with the seven-and-six split asserted in both the taxonomy counts and the report counts; condition (l) reported as structurally unable to fit, and condition (i) sitting on exactly 80 before its fragment so that one bit of message overflows it; the counts by provenance, overflow and truncation across a mixed report; that an overflow, a truncation and a proposed condition are findings rather than errors; every rejection listed above, each with its boundary value accepted; and HTML escaping of a report name.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc117/) is static saved Go output, not a live backend; custom input runs through the CLI.
