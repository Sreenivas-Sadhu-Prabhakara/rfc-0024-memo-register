# RFC 105: Network Specifications for Remote Job Entry and Remote Job Output Retrieval at UCSB

James E. White of the Computer Research Lab at the University of California, Santa Barbara wrote this note in March 1971. It tells ARPANET programmers how to feed the UCSB 360/75, running OS MVT and HASP, with pseudo card files for batch processing, and how to collect the printed output afterwards. Network users were told to get an account number from the UCSB Computer Center; account #1025 with programmer names 'UCLA', 'SRI' or 'UTAH' served during checkout.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc105.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc105.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; updated_by: RFC 217; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

Throughout RFC 105 a 'byte' means 8 bits, "with those eight bits numbered 0-7 from left to right". This lab follows that convention: bit 0 is the most significant bit and bit 7 the least.

## Applications and exercise

Fixed-width record ingestion, where a mainframe extract still arrives as 80-column or 133-column rows that must be padded or truncated before a loader will take them; upload prologue validation, where a client declares its payload format in a header byte and the server must reject the undefined encoding rather than guess; retry-policy modelling, where a first rejection means "the service is cold, call again" and a second means "the pool is out".

Selected exercise: decode an RJE prologue and normalise a submission's card images. For each named submission the lab reports whether the first byte is zeros (message Type 0) and that RJE discards it unexamined whatever it holds, the class decoded from bits 0-1 of the flag byte with `01` reported as "not defined, should not occur" rather than guessed, whether bits 2-7 are zeros, and then for every card image its original length, its normalised 80-byte form, and whether it was padded, truncated or already exact. Submission totals give the padded, truncated and exact counts, and the first record whose wait exceeded the limit, which terminates the connection and leaves the remaining records unprocessed. The login retry rule is modelled alongside: a sequence of connection outcomes yields connected, should reissue, or resources exhausted.

RFC 105 section I.B is the source for the prologue. Byte one is zeros indicating message Type 0 and is discarded unexamined; byte two is flags specifying the file format, with bits 0-1 selecting Class A (stream-oriented), the undefined `01`, Class B (variable-length record) or Class C (fixed-length record), and bits 2-7 not examined but expected to be zeros. Once made, the declaration prevails for the life of the connection. Regardless of class, "the user transmits his file as card images, each of which will be padded on the right with blanks or truncated on the right to 80 bytes if necessary". Section I.A gives the login rule and the wait limit, "for now ... set at one minute per record, but it may be shortened or lengthened as required in the future".

## Boundaries and tradeoffs

No NCP, no Host-Host protocol of 3 August 1970, no socket is opened, and no job reaches HASP or OS. Nothing is submitted and nothing executes. The output-retrieval half of the RFC, section II on RJOR at socket x'300' with its function flag byte, its secondary connection on x'301' and its twelve op codes, is out of scope. Inside RJE itself the lab decodes the prologue and the card discipline only: it does not implement the Class A break character that delimits card images in a stream, the Class B one-byte op code plus two-byte bit-length record header, or the Class C contiguous 80-byte framing. JCL content is not checked, so a missing job card or an undeclared `/*SETUP` volume passes without comment.

Mine, not the RFC's, and marked as such: card text is restricted to printable ASCII, where RFC 105 requires valid EBCDIC characters for cards outside a SYSIN data set; input is bounded at 20 submissions, 200 card images per submission and 160 bytes per card image, where the note states no such bounds; record indexes are reported 1-based; a record whose wait exceeded the limit is treated as not processed, on the reading that RJE was still waiting for it when the connection was cut; waits are supplied as observations rather than measured, since nothing here is timed. A wait exactly equal to the limit is within it, because the note terminates a connection only when RJE waits "more than" the limit.

A non-zero first byte, the undefined `01` class, non-zero bits 2-7, a truncated card and an exceeded wait are findings on the report, not errors. Malformed input is an error: no submissions, more than 20, a blank name, prologue hex that is malformed or not exactly two bytes, more than 200 cards, a card byte outside printable ASCII, a card over 160 bytes, a negative wait, a wait count that does not match the card count, a wait limit below one second, and an unrecognised connection outcome.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/rje105 < cmd/rje105/scenario.json
go test -race ./cmd/rje105
go vet ./cmd/rje105
go build ./cmd/rje105
```

Regenerate the hosted page with `go run ./cmd/rje105 -html < cmd/rje105/scenario.json > docs/rfc105/index.html`.

Actual executed Go output:

```json
{
  "wait_limit_seconds": 60,
  "results": [
    {
      "name": "Class A stream, every card already 80 bytes",
      "prologue": "0000",
      "first_byte": "00",
      "type_zero": true,
      "flag_byte": "00000000",
      "class_bits_0_1": "00",
      "class": "Class A (stream-oriented)",
      "class_defined": true,
      "flag_bits_2_7": "000000",
      "flag_bits_2_7_zero": true,
      "cards": [
        {
          "index": 1,
          "original": "//UCLA01  JOB (1025,UCLA),'CHECKOUT',CLASS=A,MSGLEVEL=(1,1)                     ",
          "original_length": 80,
          "normalised": "//UCLA01  JOB (1025,UCLA),'CHECKOUT',CLASS=A,MSGLEVEL=(1,1)                     ",
          "disposition": "exact",
          "wait_seconds": 5
        },
        {
          "index": 2,
          "original": "//STEP1   EXEC PGM=IEFBR14                                                      ",
          "original_length": 80,
          "normalised": "//STEP1   EXEC PGM=IEFBR14                                                      ",
          "disposition": "exact",
          "wait_seconds": 7
        }
      ],
      "padded": 0,
      "truncated": 0,
      "exact": 2,
      "login_attempts": [
        {
          "index": 1,
          "outcome": "accepted",
          "state": "connected",
          "note": "in contact with RJE; RJE considers the user logged in"
        }
      ],
      "login_outcome": "connected"
    },
    {
      "name": "Class C fixed-record file with a short and an over-length card",
      "prologue": "00c0",
      "first_byte": "00",
      "type_zero": true,
      "flag_byte": "11000000",
      "class_bits_0_1": "11",
      "class": "Class C (fixed-length record)",
      "class_defined": true,
      "flag_bits_2_7": "000000",
      "flag_bits_2_7_zero": true,
      "cards": [
        {
          "index": 1,
          "original": "//UTAH02  JOB (1025,UTAH),'SETUP TEST'",
          "original_length": 38,
          "normalised": "//UTAH02  JOB (1025,UTAH),'SETUP TEST'                                          ",
          "disposition": "padded",
          "blanks_added": 42,
          "wait_seconds": 12
        },
        {
          "index": 2,
          "original": "//SYSIN    DD *                                                                  TRAILING BYTES BEYOND COLUMN 80",
          "original_length": 112,
          "normalised": "//SYSIN    DD *                                                                 ",
          "disposition": "truncated",
          "dropped_from_right": " TRAILING BYTES BEYOND COLUMN 80",
          "wait_seconds": 20
        },
        {
          "index": 3,
          "original": "/*SETUP        VOL001 , VOL002                                                  ",
          "original_length": 80,
          "normalised": "/*SETUP        VOL001 , VOL002                                                  ",
          "disposition": "exact",
          "wait_seconds": 9
        }
      ],
      "padded": 1,
      "truncated": 1,
      "exact": 1,
      "login_attempts": [
        {
          "index": 1,
          "outcome": "rejected",
          "state": "should reissue",
          "note": "RJE was not in core: the Logger rejects the first call, reads RJE in and dispatches it, so reissue the request"
        },
        {
          "index": 2,
          "outcome": "accepted",
          "state": "connected",
          "note": "in contact with RJE; RJE considers the user logged in"
        }
      ],
      "login_outcome": "connected"
    },
    {
      "name": "Prologue declaring the undefined 01 class, with stray bits 2-7",
      "prologue": "0041",
      "first_byte": "00",
      "type_zero": true,
      "flag_byte": "01000001",
      "class_bits_0_1": "01",
      "class": "not defined, should not occur",
      "class_defined": false,
      "flag_bits_2_7": "000001",
      "flag_bits_2_7_zero": false,
      "cards": [
        {
          "index": 1,
          "original": "//SRI03    JOB (1025,SRI),'UNDEFINED CLASS'",
          "original_length": 43,
          "normalised": "//SRI03    JOB (1025,SRI),'UNDEFINED CLASS'                                     ",
          "disposition": "padded",
          "blanks_added": 37,
          "wait_seconds": 3
        }
      ],
      "padded": 1,
      "truncated": 0,
      "exact": 0,
      "login_attempts": [
        {
          "index": 1,
          "outcome": "rejected",
          "state": "should reissue",
          "note": "RJE was not in core: the Logger rejects the first call, reads RJE in and dispatches it, so reissue the request"
        },
        {
          "index": 2,
          "outcome": "rejected",
          "state": "resources exhausted",
          "note": "a second rejection indicates the NCP's resources were exhausted"
        }
      ],
      "login_outcome": "resources exhausted"
    },
    {
      "name": "Non-zero first byte, then a record wait over the limit",
      "prologue": "01c0",
      "first_byte": "01",
      "type_zero": false,
      "flag_byte": "11000000",
      "class_bits_0_1": "11",
      "class": "Class C (fixed-length record)",
      "class_defined": true,
      "flag_bits_2_7": "000000",
      "flag_bits_2_7_zero": true,
      "cards": [
        {
          "index": 1,
          "original": "//UCLA01  JOB (1025,UCLA),'CHECKOUT',CLASS=A,MSGLEVEL=(1,1)                     ",
          "original_length": 80,
          "normalised": "//UCLA01  JOB (1025,UCLA),'CHECKOUT',CLASS=A,MSGLEVEL=(1,1)                     ",
          "disposition": "exact",
          "wait_seconds": 15
        }
      ],
      "padded": 0,
      "truncated": 0,
      "exact": 1,
      "terminated_at_record": 2,
      "records_not_processed": 2,
      "login_attempts": [
        {
          "index": 1,
          "outcome": "accepted",
          "state": "connected",
          "note": "in contact with RJE; RJE considers the user logged in"
        }
      ],
      "login_outcome": "connected"
    }
  ]
}
```

Tests are table-driven and assert concrete values: all four bit-pair values decoding to Class A, the undefined `01`, Class B and Class C; stray bits 2-7 flagged while the class still decodes; a non-zero first byte reported without error; cards of 0, 5, 79, 80, 81 and 84 bytes; padding added on the right and truncation removing from the right with the dropped bytes reported; a wait exactly at the limit against one second over; the first-rejection-then-accept retry path and the second-rejection exhausted path; and every rejected input listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc105/) is static saved Go output, not a live backend.
