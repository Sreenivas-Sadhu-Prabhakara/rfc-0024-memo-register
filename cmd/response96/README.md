# RFC 96: An Interactive Network Experiment to Study Modes of Access to the Network Information Center

Richard W. Watson of SRI-ARC circulated this on 12 February 1971, as the Network Information Center prepared to offer its online service to the ARPANET. The service ran on NLS(T), the typewriter version of the SRI Online System, which assumed good computer response and a terminal at 30 characters a second. Watson asked how to extend it to remote users on 10 char/sec terminals behind heavily loaded hosts, named three ways of connecting them, and proposed a three-month experiment with one cooperating site to collect response-time statistics. The results are not in the memo.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc96.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc96.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. RFC 97, *First Cut at a Proposed Telnet Protocol*, is the companion paper this memo refers to for the detailed initial access conventions. These are historical documents, not production protocol recommendations.

## Applications and exercise

CLI and editor autocomplete value (how many keystrokes a completion engine actually saves, and whether the saving survives the round trip); latency budgeting for remote shells and thin clients, where per-interaction overhead competes with how fast output can be consumed; sizing a terminal or kiosk protocol as chatty-per-character versus batched-per-command.

Selected: a terminal character-economy and response-time model for NLS(T) commands. For each command it computes the characters the user types under first-character recognition (one character per command word, plus operands and delimiters) against typing every character in full, the characters the system echoes as spell-out, the keystrokes saved and the percentage saved. It then computes, for each terminal speed and each access approach, the elapsed time for both typing modes, the per-command saving in milliseconds, the totals across the command set, and which approach is fastest at each speed.

Each interaction takes the larger of two things: the time its characters need at terminal speed, and the access approach's declared per-interaction overhead. An approach declaring overhead per character pays it for every character; one declaring it per command pays it once for the whole parsed command. That single rule is what makes the answer depend on terminal speed: at 10 char/sec the terminal is slow enough to hide a per-character overhead, and at 30 char/sec it is not. In the sample input Monitor Telnet is fastest at 10 char/sec and the NLS(T) Front End is fastest at 30.

## Boundaries and tradeoffs

**The per-approach overheads are illustrative input, not measurements — RFC 96 proposes to collect such statistics and does not report them.** The memo mentions 4 or 5 second echo delays observed between the ARC 940 and a loaded PDP-10 as anecdote, not data. Changing the overheads changes every time this lab prints, and nothing here establishes what a real User Program Telnet, NLS(T) Front End or Monitor Telnet cost.

No network, no NLS and no human factors are modelled: no propagation delay, no queueing, no retransmission, no half-duplex short/long modes, no line-at-a-time case, no novice-versus-expert reaction. The arithmetic assumes a steady character rate with no line turnaround. Separators between command words and operands are not counted. A one-word command is accepted and saves every character of that word after the first, since RFC 96 says command words are only *usually* two; a one-character word saves nothing. "Fastest" is decided on the recognised-typing total, and exact ties are reported as ties rather than broken by input order. Educational model, not historical compliance.

Arithmetic representation: fixed-point integers throughout, no binary floating point. One timing unit is a millisecond divided by the least common multiple of the scenario's terminal speeds, so a character time is always an exact integer and 10 char/sec is exactly three times 30 char/sec for the same character count; the denominator is reported as `millisecond_denominator`. Percentages are integer hundredths of a percent. Milliseconds are rendered as truncated decimal strings for display only; every comparison and total uses the exact integers.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/response96 < cmd/response96/commands.json
go run ./cmd/response96 -html < cmd/response96/commands.json > docs/rfc96/index.html
go test -race ./cmd/response96
go vet ./cmd/response96
```

Actual executed Go output:

```json
{
  "commands": [
    {
      "name": "Delete Statement",
      "command_words": "Delete Statement",
      "command_word_count": 2,
      "command_word_chars": 15,
      "operand_chars": 4,
      "delimiters": 2,
      "typed_in_full": 21,
      "typed_with_recognition": 8,
      "echoed_by_system": 13,
      "keystrokes_saved": 13,
      "saved_percent_hundredths": 6190
    },
    {
      "name": "Insert Statement",
      "command_words": "Insert Statement",
      "command_word_count": 2,
      "command_word_chars": 15,
      "operand_chars": 6,
      "delimiters": 2,
      "typed_in_full": 23,
      "typed_with_recognition": 10,
      "echoed_by_system": 13,
      "keystrokes_saved": 13,
      "saved_percent_hundredths": 5652
    },
    {
      "name": "Move Branch",
      "command_words": "Move Branch",
      "command_word_count": 2,
      "command_word_chars": 10,
      "operand_chars": 8,
      "delimiters": 2,
      "typed_in_full": 20,
      "typed_with_recognition": 12,
      "echoed_by_system": 8,
      "keystrokes_saved": 8,
      "saved_percent_hundredths": 4000
    },
    {
      "name": "Output Quickprint",
      "command_words": "Output Quickprint",
      "command_word_count": 2,
      "command_word_chars": 16,
      "operand_chars": 3,
      "delimiters": 1,
      "typed_in_full": 20,
      "typed_with_recognition": 6,
      "echoed_by_system": 14,
      "keystrokes_saved": 14,
      "saved_percent_hundredths": 7000
    },
    {
      "name": "Jump Link",
      "command_words": "Jump Link",
      "command_word_count": 2,
      "command_word_chars": 8,
      "operand_chars": 5,
      "delimiters": 2,
      "typed_in_full": 15,
      "typed_with_recognition": 9,
      "echoed_by_system": 6,
      "keystrokes_saved": 6,
      "saved_percent_hundredths": 4000
    }
  ],
  "total_typed_in_full": 99,
  "total_typed_with_recognition": 45,
  "total_keystrokes_saved": 54,
  "total_saved_percent_hundredths": 5454,
  "approach_names": [
    "User Program Telnet",
    "NLS(T) Front End",
    "Monitor Telnet"
  ],
  "speeds": [
    {
      "label": "Remote typewriter terminal",
      "chars_per_second": 10,
      "approaches": [
        {
          "approach": "User Program Telnet",
          "overhead_ms": 250,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "5250.000",
              "recognised_ms": "2000.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "5750.000",
              "recognised_ms": "2500.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "5000.000",
              "recognised_ms": "3000.000",
              "saved_ms": "2000.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "5000.000",
              "recognised_ms": "1500.000",
              "saved_ms": "3500.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "3750.000",
              "recognised_ms": "2250.000",
              "saved_ms": "1500.000"
            }
          ],
          "total_full_ms": "24750.000",
          "total_recognised_ms": "11250.000",
          "total_saved_ms": "13500.000"
        },
        {
          "approach": "NLS(T) Front End",
          "overhead_ms": 700,
          "overhead_per": "command",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "2100.000",
              "recognised_ms": "800.000",
              "saved_ms": "1300.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "2300.000",
              "recognised_ms": "1000.000",
              "saved_ms": "1300.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "2000.000",
              "recognised_ms": "1200.000",
              "saved_ms": "800.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "2000.000",
              "recognised_ms": "700.000",
              "saved_ms": "1300.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "1500.000",
              "recognised_ms": "900.000",
              "saved_ms": "600.000"
            }
          ],
          "total_full_ms": "9900.000",
          "total_recognised_ms": "4600.000",
          "total_saved_ms": "5300.000"
        },
        {
          "approach": "Monitor Telnet",
          "overhead_ms": 90,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "2100.000",
              "recognised_ms": "800.000",
              "saved_ms": "1300.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "2300.000",
              "recognised_ms": "1000.000",
              "saved_ms": "1300.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "2000.000",
              "recognised_ms": "1200.000",
              "saved_ms": "800.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "2000.000",
              "recognised_ms": "600.000",
              "saved_ms": "1400.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "1500.000",
              "recognised_ms": "900.000",
              "saved_ms": "600.000"
            }
          ],
          "total_full_ms": "9900.000",
          "total_recognised_ms": "4500.000",
          "total_saved_ms": "5400.000"
        }
      ],
      "fastest_by_recognised_typing": [
        "Monitor Telnet"
      ]
    },
    {
      "label": "NLS(T) design assumption",
      "chars_per_second": 30,
      "approaches": [
        {
          "approach": "User Program Telnet",
          "overhead_ms": 250,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "5250.000",
              "recognised_ms": "2000.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "5750.000",
              "recognised_ms": "2500.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "5000.000",
              "recognised_ms": "3000.000",
              "saved_ms": "2000.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "5000.000",
              "recognised_ms": "1500.000",
              "saved_ms": "3500.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "3750.000",
              "recognised_ms": "2250.000",
              "saved_ms": "1500.000"
            }
          ],
          "total_full_ms": "24750.000",
          "total_recognised_ms": "11250.000",
          "total_saved_ms": "13500.000"
        },
        {
          "approach": "NLS(T) Front End",
          "overhead_ms": 700,
          "overhead_per": "command",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "766.666",
              "recognised_ms": "700.000",
              "saved_ms": "66.666"
            },
            {
              "command": "Move Branch",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            }
          ],
          "total_full_ms": "3566.666",
          "total_recognised_ms": "3500.000",
          "total_saved_ms": "66.666"
        },
        {
          "approach": "Monitor Telnet",
          "overhead_ms": 90,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "1890.000",
              "recognised_ms": "720.000",
              "saved_ms": "1170.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "2070.000",
              "recognised_ms": "900.000",
              "saved_ms": "1170.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "1800.000",
              "recognised_ms": "1080.000",
              "saved_ms": "720.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "1800.000",
              "recognised_ms": "540.000",
              "saved_ms": "1260.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "1350.000",
              "recognised_ms": "810.000",
              "saved_ms": "540.000"
            }
          ],
          "total_full_ms": "8910.000",
          "total_recognised_ms": "4050.000",
          "total_saved_ms": "4860.000"
        }
      ],
      "fastest_by_recognised_typing": [
        "NLS(T) Front End"
      ]
    },
    {
      "label": "Higher-speed terminal",
      "chars_per_second": 120,
      "approaches": [
        {
          "approach": "User Program Telnet",
          "overhead_ms": 250,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "5250.000",
              "recognised_ms": "2000.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "5750.000",
              "recognised_ms": "2500.000",
              "saved_ms": "3250.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "5000.000",
              "recognised_ms": "3000.000",
              "saved_ms": "2000.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "5000.000",
              "recognised_ms": "1500.000",
              "saved_ms": "3500.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "3750.000",
              "recognised_ms": "2250.000",
              "saved_ms": "1500.000"
            }
          ],
          "total_full_ms": "24750.000",
          "total_recognised_ms": "11250.000",
          "total_saved_ms": "13500.000"
        },
        {
          "approach": "NLS(T) Front End",
          "overhead_ms": 700,
          "overhead_per": "command",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "700.000",
              "recognised_ms": "700.000",
              "saved_ms": "0.000"
            }
          ],
          "total_full_ms": "3500.000",
          "total_recognised_ms": "3500.000",
          "total_saved_ms": "0.000"
        },
        {
          "approach": "Monitor Telnet",
          "overhead_ms": 90,
          "overhead_per": "character",
          "commands": [
            {
              "command": "Delete Statement",
              "full_ms": "1890.000",
              "recognised_ms": "720.000",
              "saved_ms": "1170.000"
            },
            {
              "command": "Insert Statement",
              "full_ms": "2070.000",
              "recognised_ms": "900.000",
              "saved_ms": "1170.000"
            },
            {
              "command": "Move Branch",
              "full_ms": "1800.000",
              "recognised_ms": "1080.000",
              "saved_ms": "720.000"
            },
            {
              "command": "Output Quickprint",
              "full_ms": "1800.000",
              "recognised_ms": "540.000",
              "saved_ms": "1260.000"
            },
            {
              "command": "Jump Link",
              "full_ms": "1350.000",
              "recognised_ms": "810.000",
              "saved_ms": "540.000"
            }
          ],
          "total_full_ms": "8910.000",
          "total_recognised_ms": "4050.000",
          "total_saved_ms": "4860.000"
        }
      ],
      "fastest_by_recognised_typing": [
        "NLS(T) Front End"
      ]
    }
  ],
  "millisecond_denominator": 120
}
```

Tests are in model_test.go: character economy by hand figure for two-word, one-word, zero-operand and zero-saving commands; the exact factor of three between 10 and 30 char/sec; the fastest approach changing between those two speeds; tied fastest approaches; every rejection; and the CLI over commands.json, including HTML escaping and output errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc96/) is static saved Go output, not a live backend.
