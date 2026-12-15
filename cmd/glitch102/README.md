# RFC 102: Output of the Host/Host Protocol Glitch Cleaning Committee

At the NWG meeting in Urbana on 17-19 February 1971 a committee of nine, chaired by Steve Crocker, was asked which Host/Host protocol changes were immediately desirable or necessary. RFC 102 is the output of its first meeting, on 22-23 February 1971. It is deliberately two documents in one: specific recommendations on the topics where the committee reached consensus, and a list of explicitly unresolved alternatives on the topics where it did not. The committee said it would canvas the network community, reconvene at UCLA on 8 March 1971 and only then write a second document, in lieu of the change procedure of RFC 53.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc102.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc102.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; **updated_by: RFC 107**; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

**RFC 102 is entirely superseded by RFC 107**, the second document the committee promised. Where the two differ, RFC 107 is the authority; RFC 102 is of interest as the record of how the questions stood before they were settled. A sibling lab in this repository covers RFC 107.

## Applications and exercise

Spec-conformance checking against a published recommendation set; tracking which design questions in a draft are still open so a later reader cannot mistake an alternative for a decision; wire-format field validation for byte-counted messages.

Selected: a **recommendation conformance checker that keeps the settled recommendations and the unresolved alternative apart**. Each named message is checked against the recommendations the committee actually agreed on, and separately given a control-message length verdict under *both* unresolved alternatives, so the open question stays visible instead of hiding behind whichever one the operator picked.

The settled recommendations checked here are RFC 102's own numbering:

1. `ECO` and `ERP` should each be 8 bits long.
2. `ERR` should be 96 bits long.
3. Message Data Types should be eliminated at this level; third-level protocol people may reinstate such a mechanism.
4. The Cease mechanism should be discontinued.
5. A new pair of one-byte commands `RST` (reset) and `RRP` (reset reply) is added. RST is a signal to purge the NCP tables of entries arising from the sending Host; RRP acknowledges receipt. The Host sending the RST may proceed after receiving **either** a RST or a RRP in return, a RST coming back when the second Host comes up after the first.
6. Connections should remain simplex. Although full-duplex connections were suggested at Urbana, the committee recommends against the change.
7. Messages should be an integral number of bytes, with the byte count a 16-bit number following the leader and the byte size in the next 8-bit field; the marking convention is abandoned and padding ignored. For flow control the number of bits in a message is the byte count times the byte size, and the leader and other fixed-format fields are not counted.

The unresolved alternative checked here is the first one RFC 102 lists, the length of control messages: **(a) no special limit, about 1000 bytes**, or **(b) 120 bytes**. The committee reached no consensus, so the input picks one and the report shows both verdicts side by side and counts the messages the two disagree about.

Input is one JSON object: an `alternative` of `"a"` or `"b"`, 1..20 named messages, and up to 20 named RST exchanges. A message gives a `command` name and its stated length in `bits`; a data message also gives a `byte_count` and a `byte_size`; `data_type` names a Message Data Type the message carries, and `full_duplex` marks a message that asks for the full-duplex change. An exchange gives what was `sent` (only RST opens one) and what came back as `reply`.

Breaking a settled recommendation is not an input error: it is a finding recorded against that message, which is why the committed sample shows four flagged messages and still exits zero.

## Boundaries and tradeoffs

There is no NCP here. Nothing opens a connection, allocates, purges a table or moves a byte; this reads stated lengths and fields and reports conformance. **RFC 102 is a superseded intermediate document and RFC 107 is the authority** — a message that conforms here is not thereby conformant to the Host/Host protocol as it was finally written.

The unresolved alternative is reported both ways rather than decided. The limit verdict is deliberately kept out of the findings list, and the findings list never carries a limit verdict, because conflating the two is exactly how an open question becomes a decision nobody made. A message can conform to every settled recommendation and still be legal under (a) and illegal under (b); the sample's 480-byte batch is that case.

RFC 102's other two unresolved alternatives — where the first data byte begins (72 bits of leader, byte count, byte size and spacing, versus the double physical transmission scheme of RFC 67) and the allocation mechanism (no change, versus counting messages and bits in ALL, GVB and RET) — are recorded in the source but not checked here. Recommendation 8, on synchronizing the interrupt signal in a console input stream, is a third-level protocol matter the committee itself deferred to INS plus a network-wide special code, so it is not checked either.

Ours, not the RFC's: the JSON input shape and field names; the 1..20 message and exchange bounds, the 100-byte name and 20-byte command limits, and the 1..`65535 x 255` bit range (the largest length the recommended 16-bit byte count and 8-bit byte size fields can state between them); treating a message as a data message when it states both a byte count and a byte size; rounding a non-integral control message up to the next whole byte before applying the limit; reporting a stated length that disagrees with byte count times byte size as a recommendation 7 finding; and every message name, command and number in the sample scenario. RFC 102 names no commands other than those listed above, so `ALL` and `DATA` in the sample carry no recommended length and are reported as such.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/glitch102 < cmd/glitch102/scenario.json
go test -race ./cmd/glitch102
go vet ./cmd/glitch102
go build ./cmd/glitch102
```

Actual executed Go output:

```json
{
  "alternative": "a",
  "alternative_text": "(a) no special limit, about 1000 bytes",
  "control_limit_bytes": 1000,
  "control_limit_unresolved": true,
  "checks": [
    {
      "name": "Echo probe to a newly reachable Host",
      "command": "ECO",
      "bits": 8,
      "expected_bits": 8,
      "data_message": false,
      "control_bytes": 1,
      "within_alternative_a": true,
      "within_alternative_b": true,
      "findings": [],
      "conforms_to_settled_recommendations": true
    },
    {
      "name": "Echo reply from that Host",
      "command": "ERP",
      "bits": 8,
      "expected_bits": 8,
      "data_message": false,
      "control_bytes": 1,
      "within_alternative_a": true,
      "within_alternative_b": true,
      "findings": [],
      "conforms_to_settled_recommendations": true
    },
    {
      "name": "Error report still using the pre-committee 95-bit length",
      "command": "ERR",
      "bits": 95,
      "expected_bits": 96,
      "data_message": false,
      "control_bytes": 12,
      "within_alternative_a": true,
      "within_alternative_b": true,
      "findings": [
        "recommendation 2: ERR should be 96 bits long, not 95",
        "recommendation 7: a control message should be an integral number of 8-bit bytes, and 95 bits is not"
      ],
      "conforms_to_settled_recommendations": false
    },
    {
      "name": "Cease sent by an NCP that has not read the committee output",
      "command": "CEASE",
      "bits": 8,
      "data_message": false,
      "control_bytes": 1,
      "within_alternative_a": true,
      "within_alternative_b": true,
      "findings": [
        "recommendation 4: the Cease mechanism should be discontinued"
      ],
      "conforms_to_settled_recommendations": false
    },
    {
      "name": "Teletype text block declaring a Message Data Type",
      "command": "DATA",
      "bits": 2048,
      "data_message": true,
      "byte_count": 256,
      "byte_size": 8,
      "flow_control_bits": 2048,
      "findings": [
        "recommendation 3: Message Data Types should be eliminated at this level, so data type \"transparent\" does not belong here; a third-level protocol may reinstate such a mechanism"
      ],
      "conforms_to_settled_recommendations": false
    },
    {
      "name": "Reconnection control batch asking for full-duplex links",
      "command": "ALL",
      "bits": 3840,
      "data_message": false,
      "control_bytes": 480,
      "within_alternative_a": true,
      "within_alternative_b": false,
      "findings": [
        "recommendation 6: connections should remain simplex; the committee recommends against the full-duplex change suggested at Urbana"
      ],
      "conforms_to_settled_recommendations": false
    }
  ],
  "exchanges": [
    {
      "name": "Host 12 resets Host 9 and is acknowledged",
      "sent": "RST",
      "reply": "RRP",
      "may_proceed": true,
      "note": "RRP acknowledges receipt of the RST, so the sending Host may proceed"
    },
    {
      "name": "Host 9 had come up later and answers with its own reset",
      "sent": "RST",
      "reply": "RST",
      "may_proceed": true,
      "note": "a RST may be returned if the second Host comes up after the first, and the sending Host may proceed on either reply"
    }
  ],
  "conforming": 2,
  "flagged": 4,
  "split_verdicts": 1
}
```

Tests are in model_test.go and are table-driven: ECO and ERP accepted at 8 bits and flagged at any other length, ERR accepted at 96 and flagged at 95 and 97, RST and RRP accepted at 8 bits, Cease flagged as discontinued, a declared data type flagged as eliminated, flow-control bits checked against hand figures, the 480-byte case asserted as within (a) and over (b) under either chosen alternative, the full-duplex request reported as recommended against, RST answered by RRP and by RST both letting the sender proceed, and every input rejection.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc102/) is static saved Go output, not a live backend.
