# RFC 113: Network Activity Report: UCSB <--> RAND

On 5 April 1971 Harslem, Heafner and White reported two months of real use of the UCSB Remote Job Entry and Remote Job Output Retrieval systems of RFC 105, driven from RAND through the Network Service Program. It is the first measured network performance and failure report in the series: earlier notes proposed and specified, this one timed a real file transfer and listed what broke. Typical jobs were input decks of 800 to 2800 80-character card images returning about 30 pages of printer listings. A timing study over several transmissions of the 2800-record file averaged 250 cards per minute, each card a separate network message, far below the advertised 30 kilobit rate, with at least one intermediate IMP on the path and both end processes at maximum priority under light load. The obvious speed-up the authors name is blocking card images for transmission. About five serious failures occurred over more than 100 jobs: two lost RFNMs on the UCSB to RAND control link, whose loss was not reported by the expected type 9 IMP-to-Host message, and three garbled data messages, in all three cases the second card image, which HASP silently ignored rather than printing.

## Official record

[Official text](https://www.rfc-editor.org/rfc/rfc113.txt); [RFC Editor metadata](https://www.rfc-editor.org/rfc/rfc113.json). Retrieved 15 December 2026. Status UNKNOWN, source Legacy; authors E. Harslem, J.F. Heafner, J.E. White; updates: none; updated_by: RFC 227; obsoletes: none; obsoleted_by: none. No errata page is listed. These are historical documents, not production protocol recommendations.

## Applications and exercise

Throughput budgeting for a link whose advertised rate and achieved rate diverge; batching and message-coalescing analysis, where the question is how many records to put in one request; failure registers that classify incident reports and look for concentration before anyone calls a fault random. Selected: a throughput and blocking-gain calculator with a failure register, run on RFC 113's own measurement.

From a measured card rate, a card size, bits per character and an advertised line rate it computes the achieved card bit rate and its share of the advertised rate. With the RFC's figures that is 250 x 80 x 8 / 60 = 2666.667 bit/s against 30000, or 8.889 per cent, which is the 2667 bit/s and roughly 8.9 per cent the report's numbers imply. It then models the blocking speed-up the report proposes: for each blocking factor, how many cards per minute and bits per second the same message rate would carry, and the factor at which the advertised rate would be reached, or a statement that it is never reached under the given overhead. Two costs bind and the lower wins. The per-message cost is taken from the measurement itself: RFC 113 timed one card per message, so the sustained message rate is treated as fixed and blocking b cards into one message multiplies the card rate by b. The line rate is the second: each message also carries the supplied overhead bits, so only b card images worth of every message's bits are cards. Any positive overhead therefore keeps the card bit rate strictly below the line rate however large the factor grows, which is why the sample reports that the advertised rate is never reached; with a zero overhead it is first reached at a factor of 12.

The failure register classifies each record as a lost RFNM, garbled data or other, counts them, and reports the failure rate per million jobs and per million messages. It highlights the two diagnostic facts the report stresses: how many lost RFNMs arrived with no type 9 IMP-to-Host message, and whether the garbled images concentrate on one card ordinal. Two or more garblings on the same ordinal are reported as a systematic concentration with the ordinal named; a single garbling is a sample, not a pattern, and garblings spread over several ordinals are reported as no concentration.

## Boundaries and tradeoffs

Bits per character and the per-message overhead in bits are inputs supplied here, not figures RFC 113 gives. The report states the symptom and names blocking as the cure; it offers no cost model, so the sample's 8 bits per character and 96 bits of overhead are ours and illustrative. The blocking model itself, including the fixed-message-rate assumption and the two binding costs, is ours. The model is a steady-rate calculation: no protocol simulation, no IMP, no RFNM accounting, no queueing, no retransmission, no propagation delay, no variable message sizes and no second attempt at anything. The failure register records claims, it diagnoses nothing; a concentration on one ordinal is evidence that a fault is systematic rather than random, and nothing more, exactly as the authors found when they could provoke neither failure at will. Every failure record carries a card ordinal because the register requires one; a control-link RFNM loss has no card image, so the sample records ordinal 1 with a note saying so, which is ours. The sample's job count is RFC 113's "over 100 jobs" read as exactly 100, and its 2800 messages per job is the 2800-record file, so the 280000-message denominator is a floor, not a count the authors published. The system measured is the UCSB RJE/RJOR facility of RFC 105, modelled separately in this repository as `cmd/rje105`; nothing here reimplements it.

Arithmetic is integer throughout. Bit rates are carried in milli-bit/s and percentages in milli-per-cent, both rounded half away from zero, so the RFC's own measurement is 2666667 milli-bit/s and 8889 milli-per-cent. Inputs are bounded so the integer arithmetic cannot overflow: card rate 1..1000000 a minute, card size 1..1000 characters, 1..16 bits a character, advertised rate 1..100000000 bit/s, overhead 0..100000 bits, 1..50 blocking factors each 1..1000, 1..1000000 jobs, 1..1000000 messages a job and at most 200 failure records. A scenario also needs a name, and the failure count may not exceed the message count. A rate far below the advertised one and a systematic ordinal concentration are findings, not errors.

## Run from repository root with Go 1.22+

```sh
go run ./cmd/throughput113 < cmd/throughput113/scenario.json
go test -race ./cmd/throughput113
go vet ./cmd/throughput113
go build ./cmd/throughput113
```

Actual executed Go output:

```json
{
  "name": "RAND to UCSB RJE, two months to 5 April 1971",
  "card_rate_per_minute": 250,
  "bits_per_card": 640,
  "advertised_bit_rate": 30000,
  "message_overhead_bits": 96,
  "measured_bit_rate_milli": 2666667,
  "measured_percent_of_advertised_milli": 8889,
  "blocking": [
    {
      "factor": 1,
      "message_bits_including_overhead": 736,
      "achieved_bit_rate_milli": 2666667,
      "percent_of_advertised_milli": 8889,
      "line_bound": false
    },
    {
      "factor": 2,
      "message_bits_including_overhead": 1376,
      "achieved_bit_rate_milli": 5333333,
      "percent_of_advertised_milli": 17778,
      "line_bound": false
    },
    {
      "factor": 4,
      "message_bits_including_overhead": 2656,
      "achieved_bit_rate_milli": 10666667,
      "percent_of_advertised_milli": 35556,
      "line_bound": false
    },
    {
      "factor": 8,
      "message_bits_including_overhead": 5216,
      "achieved_bit_rate_milli": 21333333,
      "percent_of_advertised_milli": 71111,
      "line_bound": false
    },
    {
      "factor": 11,
      "message_bits_including_overhead": 7136,
      "achieved_bit_rate_milli": 29333333,
      "percent_of_advertised_milli": 97778,
      "line_bound": false
    },
    {
      "factor": 12,
      "message_bits_including_overhead": 7776,
      "achieved_bit_rate_milli": 29629630,
      "percent_of_advertised_milli": 98765,
      "line_bound": true
    },
    {
      "factor": 16,
      "message_bits_including_overhead": 10336,
      "achieved_bit_rate_milli": 29721362,
      "percent_of_advertised_milli": 99071,
      "line_bound": true
    },
    {
      "factor": 20,
      "message_bits_including_overhead": 12896,
      "achieved_bit_rate_milli": 29776675,
      "percent_of_advertised_milli": 99256,
      "line_bound": true
    },
    {
      "factor": 40,
      "message_bits_including_overhead": 25696,
      "achieved_bit_rate_milli": 29887920,
      "percent_of_advertised_milli": 99626,
      "line_bound": true
    }
  ],
  "advertised_rate_reached": false,
  "register": {
    "jobs": 100,
    "messages": 280000,
    "failures": 5,
    "lost_rfnm": 2,
    "garbled_data": 3,
    "other": 0,
    "lost_rfnm_without_type9": 2,
    "failures_per_million_jobs": 50000,
    "failures_per_million_messages": 18,
    "garbled_ordinals": [
      2
    ],
    "systematic_ordinal_concentration": true,
    "concentrated_ordinal": 2
  }
}
```

Tests are in model_test.go: the RFC's own figures giving 2666667 milli-bit/s and 8889 milli-per-cent, a blocking factor of 1 reproducing the unblocked rate at three overheads, fifty increasing factors giving non-decreasing rates, the advertised rate first reached at factor 12 with no overhead and never reached at any positive overhead, the failure rates per job and per message, three garblings on one ordinal reported as a concentration and three on different ordinals not, a clean run, a lost RFNM that did come with a type 9 message, and every rejection listed above.

[Hosted report](https://sreenivas-sadhu-prabhakara.github.io/rfc-0024-memo-register/rfc113/) is static saved Go output, not a live backend.
