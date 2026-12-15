# RFC 74: Specifications for Network Use of the UCSB On-Line System

James E. White wrote on 16 October 1970 to tell network programmers how to reach UCSB's On-Line System, the Culler-Fried interactive display system, at socket x'101' on site 3. A user talks to OLS through an intermediary process called the Interface, which relays key codes in and displays back out over a pair of connections. The note defines the login sequence, the input key code stream, and the three classes of output records OLS returns.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc74.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc74.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC 217 and RFC 225; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Bank response projection teaching; cloud bandwidth filtering; networking capability negotiation. Selected: Evaluate the three high-order suppression bits for an output class.

Data arriving over the Input Connection is a stream of one-byte key codes passed to OLS untouched, with two exceptions. The first byte is discarded as the Host-Host message type. The second is not passed to OLS at all: the Interface examines it as a declaration of which classes of output the user cannot process and therefore does not want sent. Bytes are eight bits numbered 0-7 from the left, so bit 0 is the 0x80 place. Bit 0 set suppresses all alphanumeric output, bit 1 all curvilinear output, bit 2 all special character output; bits 3-7 are not examined and should be zeros. The declaration is made once and prevails for the life of the connection, and it saves needless network traffic by discarding at UCSB what the user would have to discard on arrival. The note's own example is a teletype user able to display only alphanumeric output, who "might specify x'60' and thereby suppress all else". This lab reads one declaration byte per named case and reports, for each output class asked about, which bit governs it and whether the Interface would relay that class over the Output Connection or suppress it locally.

## Boundaries and tradeoffs

No OLS login, credentials, sockets, key code transmission, graphics, output record parsing or historical service access. Bits 3-7 are ignored exactly as the declaration describes, so a byte that sets them suppresses nothing; the lab reports that they were set rather than refusing the byte. Classes outside 1..3 are rejected. Educational model, not historical compliance. The output record format this declaration gates -- the one-byte output class field, the class-dependent field, the data field and the length field -- is not decoded here; the sibling labs `cmd/graphics86` and `cmd/capability94` cover the later network graphics stream and the critique of it, and this lab duplicates none of their checks.

Three modelling choices in this upgrade are mine, not the RFC's. A run carries several named cases so one report can compare declarations, and each case names explicitly which of the three output classes to evaluate rather than always reporting all three. A case the per-field validation refuses -- a declaration byte outside 0..255, an empty or over-long class list, a duplicated class, or a class outside 1..3 -- is reported in place as an `error` on that case instead of failing the whole run, so the committed sample can show a rejection on the hosted page; a malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) still exits nonzero. The hex, binary and unexamined-bit renderings in the report are presentation added here for readability.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/output74 < cmd/output74/scenario.json
go test -race ./cmd/output74
go vet ./cmd/output74
go build ./cmd/output74
```

Actual executed Go output:

```json
{
  "results": [
    {
      "name": "Teletype declaration x'60', asking about the alphanumeric class",
      "byte": 96,
      "hex": "x'60'",
      "bits": "01100000",
      "unexamined_bits": "00000",
      "unexamined_bits_set": false,
      "decisions": [
        {
          "class": 1,
          "output": "alphanumeric",
          "bit": 0,
          "suppressed": false,
          "relayed": true
        }
      ],
      "relayed_classes": 1
    },
    {
      "name": "The same x'60' declaration across all three output classes",
      "byte": 96,
      "hex": "x'60'",
      "bits": "01100000",
      "unexamined_bits": "00000",
      "unexamined_bits_set": false,
      "decisions": [
        {
          "class": 1,
          "output": "alphanumeric",
          "bit": 0,
          "suppressed": false,
          "relayed": true
        },
        {
          "class": 2,
          "output": "curvilinear",
          "bit": 1,
          "suppressed": true,
          "relayed": false
        },
        {
          "class": 3,
          "output": "special character",
          "bit": 2,
          "suppressed": true,
          "relayed": false
        }
      ],
      "relayed_classes": 1
    },
    {
      "name": "Bits 3-7 set: not examined, so they suppress nothing",
      "byte": 31,
      "hex": "x'1F'",
      "bits": "00011111",
      "unexamined_bits": "11111",
      "unexamined_bits_set": true,
      "decisions": [
        {
          "class": 1,
          "output": "alphanumeric",
          "bit": 0,
          "suppressed": false,
          "relayed": true
        },
        {
          "class": 2,
          "output": "curvilinear",
          "bit": 1,
          "suppressed": false,
          "relayed": true
        },
        {
          "class": 3,
          "output": "special character",
          "bit": 2,
          "suppressed": false,
          "relayed": true
        }
      ],
      "relayed_classes": 3
    },
    {
      "name": "Rejected: an output class RFC 74 does not define",
      "byte": 96,
      "unexamined_bits_set": false,
      "decisions": [],
      "relayed_classes": 0,
      "error": "output class 4 is not one of the three RFC 74 classes 1..3"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. The model tests keep the pre-upgrade sweep over all 256 declaration bytes against each of the three output classes and against classes outside the range, re-run the whole sweep through `plan`, and pin the formerly hardcoded byte x'60' with a test named for it. They also cover each suppression bit alone, all three set, classes asked about out of order, and every rejection: a non-octet declaration byte, an empty or over-long class list, a duplicated class, and a class below or above the range. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, oversized input, HTML escaping and output write errors.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc74/) is static saved Go output, not a live backend.
