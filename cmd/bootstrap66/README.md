# RFC 66: 3rd Level Ideas and other Noises

Steve Crocker of UCLA wrote this note on 26 August 1970 to report back from a meeting at BBN on 12 August with representatives from BBN and MIT, where third level protocol was discussed. Its first half sets out the dial-up protocol agreed at that meeting, the original Initial Connection Protocol: a using process attaches a receive socket `US` and calls socket 1 in the serving Host, the serving Host either refuses with a `CLS` or accepts by sending exactly an even 32 bit number and closing, and both hosts then tear down the socket 1 connection and open the reserved socket pair in each direction. Its second half agrees an initial network standard console of 7-bit ASCII in 8 bit fields with the eighth bit on, and an `INR` over the control link for break or interrupt on systems that need a separate signal. This is one of the most consequential documents in its range, and it did not stand still: three later labs in this repository descend from it.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc66.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc66.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; updates: none; **updated_by: RFC 80 and RFC 93**; obsoletes: none; **obsoleted_by: RFC 123**. An [errata page](https://www.rfc-editor.org/errata/rfc66) **is** listed: one entry, errata ID 1772, Editorial, Held for Document Update, correcting the typo "third llevel protocol" to "third level protocol". It is a spelling fix and **does not affect anything this lab computes**. These are historical documents, not production protocol recommendations, and **RFC 66 is superseded**: updated by RFC 80 and RFC 93, then obsoleted by RFC 123.

## Applications and exercise

Bank sandbox session metadata; cloud bootstrap validation; distributed endpoint-pair teaching. Selected: Validate an exactly four-byte even receive-socket reply and derive its send partner.

RFC 66 states that a serving Host accepting contact "will send exactly an even 32 bit number over the connection and close the connection. This even 32 bit number is the name of a receive socket in the serving Host. This socket and the next higher numbered socket are reserved for contact with the user." The diagram labels it `SS` and adds "Note that SS must be even." This lab is a validator for that one reply. Each named case supplies the octets the serving Host sent, written as hex; the reply is accepted only if it is exactly four octets wide and the 32-bit number it carries, read most significant octet first, is even. From an accepted reply the lab derives the reserved partner socket `SS+1` and reports the pair.

The successors are covered elsewhere and are not re-checked here. `cmd/icp80` validates RFC 80's restatement and its shorter variant across the full `RTS`/`STR`/`ALL`/`SS`/`CLS` message sequence, including the reserved-pair overlap and the logger special case. `cmd/datatype93` takes up the ambiguity RFC 93 closed, whether the even 32-bit number is preceded by a message data type code of zero. `cmd/allocate79` walks the conflict RFC 79 reported in RFC 66's ordering, an `ALL` sent before the connection is open.

## Boundaries and tradeoffs

An obsolete historical protocol, read as written in 1970. No login service, network, credentials or console implementation: nothing of the `RTS`/`STR`/`CLS`/`ALL` sequencing, link numbers, the refusal path, the Network Control Program, Protocol Document No. 1, the 7-bit ASCII console or the `INR` break signal is modelled. Socket zero is accepted because this validator checks width and parity only, not allocation policy, and RFC 66 states no lower bound on `SS`. Educational exercise, not historical standards compliance.

Modelling choices added in this upgrade. The single reply the command used to hardcode now arrives as data, so a run carries several named cases and one report can compare replies. Replies are written as hex octets, which borrows `cmd/datatype93`'s vocabulary; whitespace between octets is ignored and the string is echoed back exactly as supplied. A malformed scenario envelope (no cases, more than twenty, or a blank, untrimmed, overlong or duplicate case name) fails the run, while a reply the validator refuses is recorded in that case's `error` field instead, so the committed sample can show a rejection on the hosted page. A five-octet reply is therefore rejected on width even though a leading message data type code of zero is exactly the framing RFC 93 later prescribed; disambiguating those two readings is `cmd/datatype93`'s exercise, not this one.

**This is a superseded proposal.** Its successors are covered by `cmd/icp80` (RFC 80's restatement and variant) and `cmd/datatype93` (RFC 93's correction of the message data type code ambiguity), and the ordering conflict RFC 79 reported in it by `cmd/allocate79`. Nothing here should be read as current practice.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/bootstrap66 < cmd/bootstrap66/scenario.json
go test -race ./cmd/bootstrap66
go vet ./cmd/bootstrap66
go build ./cmd/bootstrap66
```

The hosted page is regenerated with `go run ./cmd/bootstrap66 -html < cmd/bootstrap66/scenario.json > docs/rfc66/index.html`, which CI re-runs and diffs.

Actual executed Go output of the first command, in full:

```json
{
  "results": [
    {
      "name": "Server socket two, the formerly hardcoded reply",
      "reply": "00 00 00 02",
      "octets": 4,
      "receive_socket": 2,
      "send_socket": 3,
      "reserved_pair": "2 and 3"
    },
    {
      "name": "Largest even server socket at the top of the 32-bit range",
      "reply": "ff ff ff fe",
      "octets": 4,
      "receive_socket": 4294967294,
      "send_socket": 4294967295,
      "reserved_pair": "4294967294 and 4294967295"
    },
    {
      "name": "Rejected: an odd 32-bit number, which RFC 66 forbids",
      "reply": "00 00 00 01",
      "octets": 4,
      "receive_socket": 0,
      "send_socket": 0,
      "reserved_pair": "",
      "error": "require even receive socket"
    },
    {
      "name": "Rejected on width: five octets, the framing RFC 93 later prescribed",
      "reply": "00 00 00 00 02",
      "octets": 5,
      "receive_socket": 0,
      "send_socket": 0,
      "reserved_pair": "",
      "error": "require four bytes"
    }
  ]
}
```

Tests are in `model_test.go` and `main_test.go`. They keep every case the pre-upgrade test covered — the four-octet even reply, no octets, three and five octets, an odd value, and the largest even value with its successor — and add socket zero, most-significant-octet-first ordering, the property that an even `SS` never wraps when incremented, hex spelling variants, case independence, and the rejections the new input needs: an empty case list, far too many cases, a blank, untrimmed, overlong or duplicate case name, a non-hex digit and an odd number of hex digits. Harness tests pin the committed sample's computed values, scenario-envelope validation, unknown fields, trailing JSON, a wrong reply type, oversized input, HTML escaping and output write errors. CI re-runs the race tests, vet, build and the generated-report diff.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc66/) is static saved Go output, not a live backend.
