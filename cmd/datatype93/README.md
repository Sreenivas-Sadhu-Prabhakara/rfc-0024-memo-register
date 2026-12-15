# RFC 93: Initial Connection Protocol

A. McKenzie of BBN circulated this one-page correction in January 1971. A review of the Initial Connection Protocol first described in RFC 66 and restated in RFC 80 had revealed an area of ambiguity, which in turn reflected an ambiguity in the Host-Host Protocol Document No. 1: the message sent over the connection from "Server socket #1" is defined in both RFCs as "exactly an even 32 bit number", but it is not clear whether that 32 bit number is meant to follow an eight-bit "message data type" code, because the Host-Host Protocol makes provision for such codes without seeming absolutely to demand them. Only one ICP had been documented in the Network Working Group literature, UCSB's in RFC 74; its implementers read the Host-Host Protocol as demanding the code and therefore transmit a code of zero. Steve Crocker indicated in private communication that the Host-Host Protocol was intended to require a message data type code. RFC 93 therefore recommends that RFC 66 and RFC 80 be amended to show the "even 32 bit number" preceded by a message data type code of zero, zero being the only code currently defined.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc93.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc93.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; **updates: RFC66, RFC80**; updated_by: none; obsoletes: none; obsoleted_by: none. No errata URL is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Protocol-version disambiguation, where a receiver must decide whether a leading byte is a version or type tag or the first byte of the payload; wire-format migration, where old and new senders coexist and both framings must be recognised before one is retired; fixing an under-specified field in a published API contract, where two honest implementers read the same sentence two ways. Selected: a socket-message framing disambiguator. It takes named messages given as hex octets plus the reading the sender claims, `bare-32` for the pre-RFC-93 reading or `typed` for the reading RFC 93 prescribes, decodes each message under **both** readings, and reports for each reading whether the length is right (four octets bare, five typed), the socket number that reading recovers, whether that socket number is even as the ICP requires, and whether the leading octet is zero, the only defined data type code. It then gives a verdict: which readings are self-consistent, whether the message is ambiguous because it is legal under both, which reading RFC 93 prescribes, and whether the sender's claim agrees with RFC 93.

A reading is called self-consistent when it recovers a complete, even 32-bit socket and, under the typed reading, a data type code of zero. Trailing octets a reading cannot account for are reported as a wrong length but do not by themselves break the reading, because a receiver implementing it stops once it has its number. That tolerance is what makes a message legal under both readings at once, which is exactly the hazard RFC 93 closes: the same five octets `00 00 00 04 00` hand socket 4 to a bare-32 receiver and socket 1024 to a typed one.

A message that is odd, mis-typed, the wrong length or ambiguous is a finding, not an error. Malformed input is an error: no messages, more than 20 messages, a blank, untrimmed, over-long or duplicate message name, non-hex digits or an odd number of hex digits, an empty octet string, more than 16 octets in one message, and a claimed reading other than `bare-32` or `typed`.

## Boundaries and tradeoffs

**Octet order: the 32-bit number is recovered most significant octet first, under both readings.** The typed reading takes octets 2 to 5 as the number and octet 1 as the data type code; the bare-32 reading takes octets 1 to 4. RFC 93 does not state a byte order, so this is a stated convention of the lab, not a quotation.

No Network Control Program and no ICP message sequence is implemented; the socket-pair, variant and sequence rules of RFC 66 and RFC 80 are covered separately by this repository's `cmd/icp80` lab, and this lab deliberately does not repeat its socket-pair checks. Zero is the only data type code RFC 93 reports as defined, so no other code is given a meaning here: a non-zero leading octet is only reported as not being that code. Sockets are checked for parity and for fitting 32 bits, not against any allocation policy. Educational model, not historical compliance. Fixed sample CLI inputs in `cmd/datatype93/messages.json` can be changed to explore alternatives.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/datatype93 < cmd/datatype93/messages.json
go test -race ./cmd/datatype93
go vet ./cmd/datatype93
go build ./cmd/datatype93
```

The hosted page is regenerated with `go run ./cmd/datatype93 -html < cmd/datatype93/messages.json > docs/rfc93/index.html`.

Actual executed Go output of the first command, in full:

```json
{
  "results": [
    {
      "name": "UCSB typed message, data type code zero",
      "octets": "0000000500",
      "octets_spaced": "00 00 00 05 00",
      "octet_count": 5,
      "claimed_reading": "typed",
      "readings": [
        {
          "reading": "bare-32",
          "expected_octets": 4,
          "length_exact": false,
          "trailing_octets": 1,
          "decodable": true,
          "socket": 5,
          "socket_even": false,
          "self_consistent": false,
          "findings": [
            "5 octets is the wrong length for the bare-32 reading, which needs exactly 4, leaving 1 octet unaccounted for",
            "socket 5 is odd; the ICP calls for exactly an even 32 bit number"
          ]
        },
        {
          "reading": "typed",
          "expected_octets": 5,
          "length_exact": true,
          "trailing_octets": 0,
          "decodable": true,
          "socket": 1280,
          "socket_even": true,
          "data_type_code": 0,
          "data_type_code_is_zero": true,
          "self_consistent": true,
          "findings": []
        }
      ],
      "self_consistent_readings": [
        "typed"
      ],
      "ambiguous": false,
      "rfc93_prescribes": "typed",
      "claim_agrees_with_rfc93": true,
      "claim_note": "the sender claims the typed reading, which is the reading RFC 93 recommends RFC 66 and RFC 80 be amended to require",
      "verdict": "unambiguous: only the typed reading is self-consistent"
    },
    {
      "name": "Bare even 32 bit number as RFC 66 and RFC 80 wrote it",
      "octets": "00000400",
      "octets_spaced": "00 00 04 00",
      "octet_count": 4,
      "claimed_reading": "bare-32",
      "readings": [
        {
          "reading": "bare-32",
          "expected_octets": 4,
          "length_exact": true,
          "trailing_octets": 0,
          "decodable": true,
          "socket": 1024,
          "socket_even": true,
          "self_consistent": true,
          "findings": []
        },
        {
          "reading": "typed",
          "expected_octets": 5,
          "length_exact": false,
          "trailing_octets": 0,
          "decodable": false,
          "self_consistent": false,
          "findings": [
            "4 octets is too short for the typed reading, which needs exactly 5"
          ]
        }
      ],
      "self_consistent_readings": [
        "bare-32"
      ],
      "ambiguous": false,
      "rfc93_prescribes": "typed",
      "claim_agrees_with_rfc93": false,
      "claim_note": "the sender claims the bare-32 reading; RFC 93 recommends the typed reading, so the claim disagrees with RFC 93",
      "verdict": "unambiguous: only the bare-32 reading is self-consistent"
    },
    {
      "name": "Odd socket under the typed reading",
      "octets": "0000040001",
      "octets_spaced": "00 00 04 00 01",
      "octet_count": 5,
      "claimed_reading": "typed",
      "readings": [
        {
          "reading": "bare-32",
          "expected_octets": 4,
          "length_exact": false,
          "trailing_octets": 1,
          "decodable": true,
          "socket": 1024,
          "socket_even": true,
          "self_consistent": true,
          "findings": [
            "5 octets is the wrong length for the bare-32 reading, which needs exactly 4, leaving 1 octet unaccounted for"
          ]
        },
        {
          "reading": "typed",
          "expected_octets": 5,
          "length_exact": true,
          "trailing_octets": 0,
          "decodable": true,
          "socket": 262145,
          "socket_even": false,
          "data_type_code": 0,
          "data_type_code_is_zero": true,
          "self_consistent": false,
          "findings": [
            "socket 262145 is odd; the ICP calls for exactly an even 32 bit number"
          ]
        }
      ],
      "self_consistent_readings": [
        "bare-32"
      ],
      "ambiguous": false,
      "rfc93_prescribes": "typed",
      "claim_agrees_with_rfc93": true,
      "claim_note": "the sender claims the typed reading, which is the reading RFC 93 recommends RFC 66 and RFC 80 be amended to require",
      "verdict": "unambiguous: only the bare-32 reading is self-consistent"
    },
    {
      "name": "Leading octet is not the only defined code",
      "octets": "0100000400",
      "octets_spaced": "01 00 00 04 00",
      "octet_count": 5,
      "claimed_reading": "typed",
      "readings": [
        {
          "reading": "bare-32",
          "expected_octets": 4,
          "length_exact": false,
          "trailing_octets": 1,
          "decodable": true,
          "socket": 16777220,
          "socket_even": true,
          "self_consistent": true,
          "findings": [
            "5 octets is the wrong length for the bare-32 reading, which needs exactly 4, leaving 1 octet unaccounted for"
          ]
        },
        {
          "reading": "typed",
          "expected_octets": 5,
          "length_exact": true,
          "trailing_octets": 0,
          "decodable": true,
          "socket": 1024,
          "socket_even": true,
          "data_type_code": 1,
          "data_type_code_is_zero": false,
          "self_consistent": false,
          "findings": [
            "data type code 0x01 is not zero, the only code currently defined"
          ]
        }
      ],
      "self_consistent_readings": [
        "bare-32"
      ],
      "ambiguous": false,
      "rfc93_prescribes": "typed",
      "claim_agrees_with_rfc93": true,
      "claim_note": "the sender claims the typed reading, which is the reading RFC 93 recommends RFC 66 and RFC 80 be amended to require",
      "verdict": "unambiguous: only the bare-32 reading is self-consistent"
    },
    {
      "name": "Genuinely ambiguous, legal both ways",
      "octets": "0000000400",
      "octets_spaced": "00 00 00 04 00",
      "octet_count": 5,
      "claimed_reading": "bare-32",
      "readings": [
        {
          "reading": "bare-32",
          "expected_octets": 4,
          "length_exact": false,
          "trailing_octets": 1,
          "decodable": true,
          "socket": 4,
          "socket_even": true,
          "self_consistent": true,
          "findings": [
            "5 octets is the wrong length for the bare-32 reading, which needs exactly 4, leaving 1 octet unaccounted for"
          ]
        },
        {
          "reading": "typed",
          "expected_octets": 5,
          "length_exact": true,
          "trailing_octets": 0,
          "decodable": true,
          "socket": 1024,
          "socket_even": true,
          "data_type_code": 0,
          "data_type_code_is_zero": true,
          "self_consistent": true,
          "findings": []
        }
      ],
      "self_consistent_readings": [
        "bare-32",
        "typed"
      ],
      "ambiguous": true,
      "rfc93_prescribes": "typed",
      "claim_agrees_with_rfc93": false,
      "claim_note": "the sender claims the bare-32 reading; RFC 93 recommends the typed reading, so the claim disagrees with RFC 93",
      "verdict": "ambiguous: these octets yield a legal even socket under both readings, 4 under bare-32 and 1024 under typed"
    }
  ]
}
```

Tests are in model_test.go and are table-driven: both readings decoded for every sample shape, concrete socket numbers and data type codes, the odd socket flagged only under the reading that recovers it, the short and wrong-length reports, the genuinely ambiguous case, claim agreement and disagreement with RFC 93, every rejection listed above, HTML escaping and output-error paths.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc93/) is static saved Go output, not a live backend.
